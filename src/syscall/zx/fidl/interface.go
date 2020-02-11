// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package fidl

import (
	"strconv"
	"sync/atomic"
	"syscall/zx"
	"syscall/zx/fidl/readdispatcher"
	"syscall/zx/zxwait"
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
	h0, h1, err := zx.NewChannel(0)
	if err != nil {
		return InterfaceRequest{}, nil, err
	}
	return InterfaceRequest{Channel: h0}, &ChannelProxy{Channel: h1}, nil
}

// Proxy represents the client side of a FIDL interface.
type Proxy interface {
	IsValid() bool
	Send(ordinal uint64, req Message) error
	// TODO(FIDL-524): Remove `gen_ordinal` post-ordinal migration.
	Recv(ordinal uint64, resp Message, gen_ordinal ...uint64) error
	Call(ordinal uint64, req Message, resp Message, gen_ordinal ...uint64) error
	NewCall(ordinal uint64, req Message, resp Message, gen_ordinal ...uint64) error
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

// ChannelProxy a Proxy that is backed by a channel.
type ChannelProxy struct {
	// Channel is the underlying channel endpoint for this interface.
	zx.Channel
	readDispatcher readdispatcher.ReadDispatcher
}

// Assert that ChannelProxy implements the Proxy interface.
var _ Proxy = &ChannelProxy{}

// IsValid returns true if the underlying channel is a valid handle.
func (p *ChannelProxy) IsValid() bool {
	return p.Channel.Handle().IsValid()
}

func withRetry(fn func() error, handle zx.Handle, ready, closed zx.Signals) error {
	signals := ready | closed
	for {
		err := fn()
		if err, ok := err.(*zx.Error); ok && err.Status == zx.ErrShouldWait {
			obs, err := zxwait.Wait(
				handle,
				signals,
				zx.TimensecInfinite,
			)
			if err != nil {
				return err
			}
			if obs&ready != 0 {
				continue
			}
			if obs&closed != 0 {
				return &zx.Error{Status: zx.ErrPeerClosed}
			}
			panic("unexpected signal mask " + strconv.FormatUint(uint64(obs), 2) + " (expected " + strconv.FormatUint(uint64(signals), 2) + ")")
		}
		return err
	}
}

func unmarshalForOrdinal(ordinal uint64, respb []byte, resphi []zx.HandleInfo, resp Message, gen_ordinal ...uint64) error {
	var header MessageHeader
	if err := UnmarshalHeaderThenMessage(respb, resphi, &header, resp); err != nil {
		return err
	}
	if !header.IsSupportedVersion() {
		return ErrUnknownMagic
	}
	// TODO(FIDL-524): Remove temporary handling of two ordinals.
	expectedOrdinal := header.Ordinal == ordinal
	expectedOrdinals := []uint64{ordinal}
	for _, ordinal := range gen_ordinal {
		expectedOrdinal = expectedOrdinal || header.Ordinal == ordinal
		expectedOrdinals = append(expectedOrdinals, ordinal)
	}
	if !expectedOrdinal {
		return newExpectError(ErrUnexpectedOrdinal, expectedOrdinals, header.Ordinal)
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
		return p.Channel.WriteEtc(respb[:nb], resphd[:nh], 0)
	}, *p.Channel.Handle(), zx.SignalChannelWritable, zx.SignalChannelPeerClosed)
}

// Recv waits for an event and writes the response into the response.
func (p *ChannelProxy) Recv(ordinal uint64, resp Message, gen_ordinal ...uint64) error {
	respb := messageBytesPool.Get().([]byte)
	resphi := messageHandleInfosPool.Get().([]zx.HandleInfo)

	defer messageBytesPool.Put(respb)
	defer messageHandleInfosPool.Put(resphi)

	// close channel on error
	hasFailed := true
	defer func() {
		if hasFailed {
			p.Channel.Close()
		}
	}()

	var nb, nh uint32
	if err := withRetry(func() error {
		var err error
		nb, nh, err = p.Channel.ReadEtc(respb[:], resphi[:], 0)
		return err
	}, *p.Channel.Handle(), zx.SignalChannelReadable, zx.SignalChannelPeerClosed); err != nil {
		return err
	}

	err := unmarshalForOrdinal(ordinal, respb[:nb], resphi[:nh], resp, gen_ordinal...)
	if err != nil {
		// TODO(fxb/41920) Add epitaph when channel closes due to handle rights access error.
		p.Channel.Close()
		return err
	}

	hasFailed = false
	return nil
}

func (p *ChannelProxy) waitAndReadNext() (uint32, []byte, []zx.HandleInfo, error) {
	printf("In waitAndReadNext\n")
	respb := messageBytesPool.Get().([]byte)
	resphi := messageHandleInfosPool.Get().([]zx.HandleInfo)

	var nb, nh uint32
	if err := withRetry(func() error {
		var err error
		nb, nh, err = p.Channel.ReadEtc(respb[:], resphi[:], 0)
		return err
	}, *p.Channel.Handle(), zx.SignalChannelReadable, zx.SignalChannelPeerClosed); err != nil {
		messageBytesPool.Put(respb)
		messageHandleInfosPool.Put(resphi)
		printf("Error in read waitAndReadNext\n")
		return 0, nil, nil, err
	}

	printf("Done waitAndReadNext\n")
	txid := uint32(respb[0]) | uint32(respb[1])<<8 | uint32(respb[2])<<16 | uint32(respb[3])<<24
	return txid, respb[:nb], resphi[:nh], nil
}

var lastTxid uint32

func nextTxid() uint32 {
	return atomic.AddUint32(&lastTxid, 1)
}

// Call sends the request over the channel with the specified ordinal
// and synchronously waits for a response. It then writes the response into the
// response.
func (p *ChannelProxy) NewCall(ordinal uint64, req Message, resp Message, gen_ordinal ...uint64) error {
	p.readDispatcher.Init(p.waitAndReadNext)

	txid := nextTxid()

	respb := messageBytesPool.Get().([]byte)
	resphd := messageHandleDispositionsPool.Get().([]zx.HandleDisposition)

	defer messageBytesPool.Put(respb)
	defer messageHandleDispositionsPool.Put(resphd)

	// Marshal the message into the buffer.
	reqHeader := newCtx().NewHeader()
	reqHeader.Txid = txid
	reqHeader.Ordinal = ordinal
	nb, nh, err := MarshalHeaderThenMessage(&reqHeader, req, respb[:], resphd[:])
	if err != nil {
		return err
	}

	// Write the encoded bytes to the channel.
	if err := withRetry(func() error {
		printf("calling WriteEtc\n")
		return p.Channel.WriteEtc(respb[:nb], resphd[:nh], 0)
	}, *p.Channel.Handle(), zx.SignalChannelWritable, zx.SignalChannelPeerClosed); err != nil {
		p.Channel.Close()
	}

	printf("Calling WaitRead\n")
	b, hi, err := p.readDispatcher.WaitRead(txid)
	printf("Done with WaitRead\n")

	defer messageBytesPool.Put(b)
	defer messageHandleInfosPool.Put(hi)

	if err != nil {
		p.Channel.Close()
		return err
	}

	return unmarshalForOrdinal(ordinal, b, hi, resp, gen_ordinal...)
}

// Call sends the request over the channel with the specified ordinal
// and synchronously waits for a response. It then writes the response into the
// response.
func (p *ChannelProxy) Call(ordinal uint64, req Message, resp Message, gen_ordinal ...uint64) error {
	respb := messageBytesPool.Get().([]byte)
	resph := messageHandlesPool.Get().([]zx.Handle)
	resphi := messageHandleInfosPool.Get().([]zx.HandleInfo)
	resphd := messageHandleDispositionsPool.Get().([]zx.HandleDisposition)
	defer messageBytesPool.Put(respb)
	defer messageHandlesPool.Put(resph)
	defer messageHandleInfosPool.Put(resphi)
	defer messageHandleDispositionsPool.Put(resphd)
	// close channel on error
	hasFailed := true
	defer func() {
		if hasFailed {
			p.Channel.Close()
		}
	}()
	reqHeader := newCtx().NewHeader()
	reqHeader.Txid = 0
	reqHeader.Ordinal = ordinal
	nb, nh, err := MarshalHeaderThenMessage(&reqHeader, req, respb[:], resphd[:])
	if err != nil {
		return err
	}
	for i := 0; i < nh; i++ {
		resph[i] = resphd[i].Handle
	}
	// Make the IPC call.
	// TODO(fxb/45009) Replace this with channel.ReadEtc and channel.WriteEtc.
	cnb, cnh, err := p.Channel.Call(0, zx.TimensecInfinite, respb[:nb], resph[:nh], respb[:], resph[:])
	if err != nil {
		return err
	}
	// TODO(fxb/45009) Remove this.
	for i := uint32(0); i < cnh; i++ {
		resphi[i] = zx.HandleInfo{
			Handle: resph[i],
			Type:   zx.ObjectTypeNone,
			Rights: zx.RightSameRights,
		}
	}
	err = unmarshalForOrdinal(ordinal, respb[:cnb], resphi[:cnh], resp, gen_ordinal...)
	if err != nil {
		return err
	}
	hasFailed = false
	return nil
}
