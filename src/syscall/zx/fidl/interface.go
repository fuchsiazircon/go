// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package fidl

import (
	"strconv"
	"sync"
	"syscall/zx"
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
	Recv(ordinal uint64, resp Message, gen_ordinal ...uint64) error
	Call(ordinal uint64, req Message, resp Message) error
	SendNew(ordinal uint32, req Message) error
	RecvNew(ordinal uint32, resp Message, gen_ordinal ...uint32) error
	CallNew(ordinal uint32, req Message, resp Message) error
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
	// method has a response.
	DispatchNew(ordinal uint32, bytes []byte, handles []zx.Handle) (Message, error)
}

// ChannelProxy a Proxy that is backed by a channel.
type ChannelProxy struct {
	// Channel is the underlying channel endpoint for this interface.
	zx.Channel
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

func unmarshalForOrdinal(ordinal uint64, respb []byte, resph []zx.Handle, resp Message, gen_ordinal ...uint64) error {
	var header MessageHeader
	if err := UnmarshalHeaderThenMessage(respb, resph, &header, resp); err != nil {
		return err
	}
	// TODO(FIDL-524): Remove temporary handling of two ordinals.
	expectedOrdinal := header.Ordinal == ordinal
	for _, ordinal := range gen_ordinal {
		expectedOrdinal = expectedOrdinal || header.Ordinal == ordinal
	}
	if !expectedOrdinal {
		return newExpectError(ErrUnexpectedOrdinal, ordinal, header.Ordinal)
	}
	return nil
}

// SendNew sends the request over the channel with the specified ordinal
// without a response.
func (p *ChannelProxy) SendNew(ordinal uint32, req Message) error {
	return p.Send(Ordinal32To64(ordinal), req)
}

// Send sends the request over the channel with the specified ordinal
// without a response.
func (p *ChannelProxy) Send(ordinal uint64, req Message) error {
	respb := messageBytesPool.Get().([]byte)
	resph := messageHandlesPool.Get().([]zx.Handle)

	defer messageBytesPool.Put(respb)
	defer messageHandlesPool.Put(resph)

	// Marshal the message into the buffer.
	header := MessageHeader{
		Txid:    0, // Txid == 0 for messages without a response.
		Ordinal: ordinal,
	}
	nb, nh, err := MarshalHeaderThenMessage(&header, req, respb[:], resph[:])
	if err != nil {
		return err
	}

	// Write the encoded bytes to the channel.
	return withRetry(func() error {
		return p.Channel.Write(respb[:nb], resph[:nh], 0)
	}, *p.Channel.Handle(), zx.SignalChannelWritable, zx.SignalChannelPeerClosed)
}

// RecvNew waits for an event and writes the response into the response.
func (p *ChannelProxy) RecvNew(ordinal uint32, resp Message, gen_ordinal ...uint32) error {
	var gen_ordinal64 []uint64
	for _, o := range gen_ordinal {
		gen_ordinal64 = append(gen_ordinal64, Ordinal32To64(o))
	}
	return p.Recv(Ordinal32To64(ordinal), resp, gen_ordinal64...)
}

// Recv waits for an event and writes the response into the response.
func (p *ChannelProxy) Recv(ordinal uint64, resp Message, gen_ordinal ...uint64) error {
	respb := messageBytesPool.Get().([]byte)
	resph := messageHandlesPool.Get().([]zx.Handle)

	defer messageBytesPool.Put(respb)
	defer messageHandlesPool.Put(resph)

	var nb, nh uint32
	if err := withRetry(func() error {
		var err error
		nb, nh, err = p.Channel.Read(respb[:], resph[:], 0)
		return err
	}, *p.Channel.Handle(), zx.SignalChannelReadable, zx.SignalChannelPeerClosed); err != nil {
		return err
	}

	return unmarshalForOrdinal(ordinal, respb[:nb], resph[:nh], resp, gen_ordinal...)
}

// CallNew sends the request over the channel with the specified ordinal
// and synchronously waits for a response. It then writes the response into the
// response.
func (p *ChannelProxy) CallNew(ordinal uint32, req Message, resp Message) error {
	return p.Call(Ordinal32To64(ordinal), req, resp)
}

// Call sends the request over the channel with the specified ordinal
// and synchronously waits for a response. It then writes the response into the
// response.
func (p *ChannelProxy) Call(ordinal uint64, req Message, resp Message) error {
	respb := messageBytesPool.Get().([]byte)
	resph := messageHandlesPool.Get().([]zx.Handle)

	defer messageBytesPool.Put(respb)
	defer messageHandlesPool.Put(resph)

	// Marshal the message into the buffer
	header := MessageHeader{
		Ordinal: ordinal,
	}
	nb, nh, err := MarshalHeaderThenMessage(&header, req, respb[:], resph[:])
	if err != nil {
		return err
	}

	// Make the IPC call.
	cnb, cnh, err := p.Channel.Call(0, zx.TimensecInfinite, respb[:nb], resph[:nh], respb[:], resph[:])
	if err != nil {
		return err
	}

	return unmarshalForOrdinal(ordinal, respb[:cnb], resph[:cnh], resp)
}

// SocketControlProxy is a Proxy that is backed by the control plane of a socket.
type SocketControlProxy struct {
	// Socket is the underlying socket transport for this interface.
	zx.Socket

	// Mutex is used to implement atomic FIDL calls.
	sync.Mutex
}

// Assert that SocketControlProxy implements the Proxy interface.
var _ Proxy = &SocketControlProxy{}

// IsValid returns true if the underlying socket is a valid handle.
func (p *SocketControlProxy) IsValid() bool {
	return p.Socket.Handle().IsValid()
}

// SendNew sends the request over the socket control plane with the
// specified ordinal without a response.
func (p *SocketControlProxy) SendNew(ordinal uint32, req Message) error {
	return p.Send(Ordinal32To64(ordinal), req)
}

// Send sends the request over the socket control plane with the
// specified ordinal without a response.
func (p *SocketControlProxy) Send(ordinal uint64, req Message) error {
	respb := messageBytesPool.Get().([]byte)

	defer messageBytesPool.Put(respb)

	// Marshal the message into the buffer.
	header := MessageHeader{
		Txid:    0, // Txid == 0 for messages without a response.
		Ordinal: ordinal,
	}
	nb, _, err := MarshalHeaderThenMessage(&header, req, respb[:], nil)
	if err != nil {
		return err
	}

	// Write the encoded bytes to the socket control plane.
	return withRetry(func() error {
		_, err := p.Socket.Write(respb[:nb], zx.SocketControl)
		return err
	}, *p.Socket.Handle(), zx.SignalSocketControlWriteable, zx.SignalSocketPeerClosed)
}

// RecvNew waits for an event and writes the response.
func (p *SocketControlProxy) RecvNew(ordinal uint32, resp Message, gen_ordinal ...uint32) error {
	var gen_ordinal64 []uint64
	for _, o := range gen_ordinal {
		gen_ordinal64 = append(gen_ordinal64, Ordinal32To64(o))
	}
	return p.Recv(Ordinal32To64(ordinal), resp, gen_ordinal64...)
}

// Recv waits for an event and writes the response.
func (p *SocketControlProxy) Recv(ordinal uint64, resp Message, gen_ordinal ...uint64) error {
	respb := messageBytesPool.Get().([]byte)

	defer messageBytesPool.Put(respb)

	// Read the encoded bytes from the socket control plane.
	var nb int
	if err := withRetry(func() error {
		var err error
		nb, err = p.Socket.Read(respb[:], zx.SocketControl)
		return err
	}, *p.Socket.Handle(), zx.SignalSocketControlReadable, zx.SignalSocketPeerClosed); err != nil {
		return err
	}

	return unmarshalForOrdinal(ordinal, respb[:nb], nil, resp, gen_ordinal...)
}

// CallNew sends the request over the socket control plane with the specified
// ordinal and waits for a response. It then writes the response into the response.
func (p *SocketControlProxy) CallNew(ordinal uint32, req Message, resp Message) error {
	return p.Call(Ordinal32To64(ordinal), req, resp)
}

// Call sends the request over the socket control plane with the specified
// ordinal and waits for a response. It then writes the response into the response.
func (p *SocketControlProxy) Call(ordinal uint64, req Message, resp Message) error {
	p.Mutex.Lock()
	defer p.Mutex.Unlock()

	if err := p.Send(ordinal, req); err != nil {
		return err
	}
	if err := p.Recv(ordinal, resp); err != nil {
		return err
	}
	return nil
}
