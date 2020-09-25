// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package fidl

import (
	"sync"
	"syscall/zx"
)

// ServiceRequest is an abstraction over a FIDL interface request which is
// intended to be used as part of service discovery.
type ServiceRequest interface {
	// Name returns the name of the service being requested.
	Name() string

	// ToChannel returns the underlying channel of the ServiceRequest.
	ToChannel() zx.Channel
}

// InterfaceRequest is a wrapper type around a channel and represents the server side
// of a FIDL interface, to be sent to a server as a request.
type InterfaceRequest struct {
	zx.Channel
}

// NewInterfaceRequest generates two sides of a channel with one layer of
// type casts out of the way to minimize the amount of generated code. Semantically,
// the two sides of the channel represent the interface request and the client
// side of the interface (the proxy). It returns an error on failure.
func NewInterfaceRequest() (InterfaceRequest, *ChannelProxy, error) {
	h0, h1, err := newChannel(0)
	if err != nil {
		return InterfaceRequest{}, nil, err
	}
	return InterfaceRequest{Channel: h0}, &ChannelProxy{Channel: h1}, nil
}

// Proxy represents the client side of a FIDL interface.
type Proxy interface {
	IsValid() bool
	Send(ordinal uint64, req Message) error
	Recv(ordinal uint64, resp Message) error
	Call(ordinal uint64, req Message, resp Message) error
}

type DispatchArgs struct {
	Ctx         Context
	Ordinal     uint64
	Bytes       []byte
	HandleInfos []zx.HandleInfo
}

// Stub represents a generated type which wraps the server-side implementation of a
// FIDL interface.
//
// It contains logic which is able to dispatch into the correct implementation given
// the incoming message ordinal and its data.
type Stub interface {
	// Dispatch dispatches into the appropriate method implementation for a FIDL
	// interface by using the ordinal.
	//
	// It also takes the data as bytes and transforms it into arguments usable by
	// the method implementation. It then optionally returns a response if the
	// method has a response, in which case, the boolean return value is true.
	Dispatch(args DispatchArgs) (Message, bool, error)
}

type readResult struct {
	header      MessageHeader
	objBytes    []byte          // decoded bytes (excluding header)
	handleInfos []zx.HandleInfo // decoded handles
	// full objects retreived from the byte and handles pool to be returned to the pool.
	poolBytes       []byte
	poolHandleInfos []zx.HandleInfo
}

// ChannelProxy a Proxy that is backed by a channel.
type ChannelProxy struct {
	// Channel is the underlying channel endpoint for this interface.
	zx.Channel

	mu struct {
		sync.Mutex
		lastTxid uint32
		results  map[uint32]readResult
		// 0-txid corresponds to event messages that lack request/response pair.
		// Multiple of these can be read before they are processed and there needs
		// to be a place to store them.
		zeroTxidResults    []readResult
		err                error
		readerElected      bool
		callsAwaitingReply map[uint32]struct{}
	}
	cond     sync.Cond
	initOnce sync.Once
}

func (p *ChannelProxy) init() {
	p.cond.L = &p.mu.Mutex
	p.mu.results = make(map[uint32]readResult)
	p.mu.callsAwaitingReply = make(map[uint32]struct{})
}

// Assert that ChannelProxy implements the Proxy interface.
var _ Proxy = &ChannelProxy{}

// IsValid returns true if the underlying channel is a valid handle.
func (p *ChannelProxy) IsValid() bool {
	return p.Channel.Handle().IsValid()
}

func unmarshalForOrdinal(ordinal uint64, respb []byte, resph []zx.HandleInfo, resp Message) error {
	var header MessageHeader
	if err := UnmarshalHeaderThenMessage(respb, resph, &header, resp); err != nil {
		return err
	}
	if !header.IsSupportedVersion() {
		return ErrUnknownMagic
	}
	if header.Ordinal != ordinal {
		return newExpectError(ErrUnexpectedOrdinal, ordinal, header.Ordinal)
	}
	return nil
}

// Send sends the request over the channel with the specified ordinal
// without a response.
func (p *ChannelProxy) Send(ordinal uint64, req Message) error {
	respb := messageBytesPool.Get().([]byte)
	resphd := messageHandleDispositionsPool.Get().([]zx.HandleDisposition)
	defer messageBytesPool.Put(respb)
	defer messageHandleDispositionsPool.Put(resphd)
	// Marshal the message into the buffer.
	reqHeader := newCtx().NewHeader()
	reqHeader.Txid = 0
	reqHeader.Ordinal = ordinal
	nb, nh, err := MarshalHeaderThenMessage(&reqHeader, req, respb[:], resphd[:])
	if err != nil {
		return err
	}
	// Write the encoded bytes to the channel.
	return withRetry(func() error {
		return channelWriteEtc(&p.Channel, respb[:nb], resphd[:nh], 0)
	}, *p.Channel.Handle(), zx.SignalChannelWritable, zx.SignalChannelPeerClosed)
}

// Recv waits for an event and writes the response into the response.
func (p *ChannelProxy) Recv(ordinal uint64, resp Message) error {
	respb := messageBytesPool.Get().([]byte)
	resphi := messageHandleInfosPool.Get().([]zx.HandleInfo)
	defer messageBytesPool.Put(respb)
	defer messageHandleInfosPool.Put(resphi)
	// close channel on error
	hasFailed := true
	defer func() {
		if hasFailed {
			channelClose(&p.Channel)
		}
	}()
	var nb, nh uint32
	if err := withRetry(func() error {
		var err error
		nb, nh, err = channelReadEtc(&p.Channel, respb[:], resphi[:], 0)
		return err
	}, *p.Channel.Handle(), zx.SignalChannelReadable, zx.SignalChannelPeerClosed); err != nil {
		return err
	}
	err := unmarshalForOrdinal(ordinal, respb[:nb], resphi[:nh], resp)
	if err != nil {
		return err
	}
	hasFailed = false
	return nil
}

// Call sends the request over the channel with the specified ordinal
// and synchronously waits for a response. It then writes the response into the
// response.
func (p *ChannelProxy) Call(ordinal uint64, req Message, resp Message) error {
	respb := messageBytesPool.Get().([]byte)
	resphd := messageHandleDispositionsPool.Get().([]zx.HandleDisposition)
	resphi := messageHandleInfosPool.Get().([]zx.HandleInfo)
	defer messageBytesPool.Put(respb)
	defer messageHandleDispositionsPool.Put(resphd)
	defer messageHandleInfosPool.Put(resphi)
	// close channel on error
	hasFailed := true
	defer func() {
		if hasFailed {
			channelClose(&p.Channel)
		}
	}()
	reqHeader := newCtx().NewHeader()
	reqHeader.Txid = 0
	reqHeader.Ordinal = ordinal
	nb, nh, err := MarshalHeaderThenMessage(&reqHeader, req, respb[:], resphd[:])
	if err != nil {
		return err
	}
	// Make the IPC call.
	cnb, cnh, err := channelCallEtc(&p.Channel, 0, zx.TimensecInfinite, respb[:nb], resphd[:nh], respb[:], resphi[:])
	if err != nil {
		return err
	}
	err = unmarshalForOrdinal(ordinal, respb[:cnb], resphi[:cnh], resp)
	if err != nil {
		return err
	}
	hasFailed = false
	return nil
}
