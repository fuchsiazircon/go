// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package fidl

import (
	"strconv"
	"sync"
	"sync/atomic"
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
	// TODO(FIDL-524): Remove `gen_ordinal` post-ordinal migration.
	Recv(ordinal uint64, resp Message, gen_ordinal ...uint64) error
	Call(ordinal uint64, req Message, resp Message, gen_ordinal ...uint64) error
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
		results map[uint32]readResult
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

	lastTxid uint32
}

func (p *ChannelProxy) init() {
	p.cond.L = &p.mu.Mutex
	p.mu.results = make(map[uint32]readResult)
	p.mu.callsAwaitingReply = make(map[uint32]struct{})
}

func (p *ChannelProxy) nextTxid() uint32 {
	// Transaction id 1 through 0x7fffffff are reserved for userspace.
	// (See https://fuchsia.dev/fuchsia-src/development/languages/fidl/reference/wire-format).
	txid := atomic.AddUint32(&p.lastTxid, 1) & 0x7fffffff
	if txid == 0 {
		return p.nextTxid()
	}
	return txid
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

// Send sends the request over the channel with the specified ordinal
// without a response.
func (p *ChannelProxy) Send(ordinal uint64, req Message) error {
	// Messages that do not require a response should be written with transaction id 0.
	// (See https://fuchsia.dev/fuchsia-src/development/languages/fidl/reference/wire-format).
	err := p.send(0, ordinal, req)
	if err != nil {
		// TODO: do something with this error?
		_ = p.Close()
	}
	return err
}

func (p *ChannelProxy) send(txid uint32, ordinal uint64, req Message) error {
	reqHeader := newCtx().NewHeader()

	reqHeader.Txid = txid
	reqHeader.Ordinal = ordinal

	respb := messageBytesPool.Get().([]byte)
	resphd := messageHandleDispositionsPool.Get().([]zx.HandleDisposition)

	defer messageBytesPool.Put(respb)
	defer messageHandleDispositionsPool.Put(resphd)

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
	// Messages that do not require a response should be written with transaction id 0.
	// (See https://fuchsia.dev/fuchsia-src/development/languages/fidl/reference/wire-format).
	err := p.recv(0, ordinal, resp, gen_ordinal...)
	if err != nil {
		// TODO: do something with this error?
		p.Close()
	}
	return err
}

func (p *ChannelProxy) handleReadResult(res readResult, ordinal uint64, resp Message, gen_ordinal ...uint64) error {
	defer messageBytesPool.Put(res.poolBytes)
	defer messageHandleInfosPool.Put(res.poolHandleInfos)

	// TODO(FIDL-524): Remove temporary handling of two ordinals.
	expectedOrdinal := res.header.Ordinal == ordinal
	expectedOrdinals := []uint64{ordinal}
	for _, ordinal := range gen_ordinal {
		expectedOrdinal = expectedOrdinal || res.header.Ordinal == ordinal
		expectedOrdinals = append(expectedOrdinals, ordinal)
	}
	if !expectedOrdinal {
		return newExpectError(ErrUnexpectedOrdinal, expectedOrdinals, res.header.Ordinal)
	}

	var err error
	if resp != nil {
		_, _, err = UnmarshalWithContext2(res.header.NewCtx(), res.objBytes, res.handleInfos, resp)
	}

	return err
}

func (p *ChannelProxy) read(header *MessageHeader, poolBytes []byte, poolHandleInfos []zx.HandleInfo) ([]byte, []zx.HandleInfo, error) {
	var nb, nh uint32
	if err := withRetry(func() error {
		var err error
		nb, nh, err = p.Channel.ReadEtc(poolBytes[:], poolHandleInfos[:], 0)
		return err
	}, *p.Channel.Handle(), zx.SignalChannelReadable, zx.SignalChannelPeerClosed); err != nil {
		return nil, nil, err
	}
	objBytes := poolBytes[:nb]
	handleInfos := poolHandleInfos[:nh]

	hnb, _, err := Unmarshal(objBytes, nil, header)
	if err != nil {
		return nil, nil, err
	}
	objBytes = objBytes[hnb:]
	if !header.IsSupportedVersion() {
		return nil, nil, ErrUnknownMagic
	}
	return objBytes, handleInfos, nil
}

func (p *ChannelProxy) recv(txid uint32, ordinal uint64, resp Message, gen_ordinal ...uint64) error {
	p.initOnce.Do(p.init)

	p.mu.Lock()
	defer p.mu.Unlock()

	for {
		// Check if the channel already errored.
		if p.mu.err != nil {
			return p.mu.err
		}

		// Check if a result for this txid already exists and handle it.
		if txid == 0 && len(p.mu.zeroTxidResults) > 0 {
			res := p.mu.zeroTxidResults[0]
			p.mu.zeroTxidResults = p.mu.zeroTxidResults[1:]
			return p.handleReadResult(res, ordinal, resp, gen_ordinal...)
		}
		if res, ok := p.mu.results[txid]; ok {
			delete(p.mu.results, txid)
			return p.handleReadResult(res, ordinal, resp, gen_ordinal...)
		}

		// If another goroutine is reading from the channel, wait for it to finish.
		if p.mu.readerElected {
			p.cond.Wait()
			continue
		}

		// This goroutine is the reader, so read from the channel.
		p.mu.readerElected = true

		poolBytes := messageBytesPool.Get().([]byte)
		poolHandleInfos := messageHandleInfosPool.Get().([]zx.HandleInfo)
		var header MessageHeader
		p.mu.Unlock()
		objBytes, handleInfos, err := p.read(&header, poolBytes, poolHandleInfos)
		p.mu.Lock()

		if err != nil {
			p.mu.err = err

			messageBytesPool.Put(poolBytes)
			messageHandleInfosPool.Put(poolHandleInfos)
			continue
		}

		result := readResult{
			header:          header,
			objBytes:        objBytes,
			handleInfos:     handleInfos,
			poolBytes:       poolBytes,
			poolHandleInfos: poolHandleInfos,
		}
		if header.Txid == 0 {
			p.mu.zeroTxidResults = append(p.mu.zeroTxidResults, result)
		} else {
			if _, ok := p.mu.results[header.Txid]; ok {
				err = newValueError(ErrDuplicateTxidReceived, header.Txid)
			}
			if _, ok := p.mu.callsAwaitingReply[header.Txid]; !ok {
				err = newValueError(ErrResponseWithoutRequest, header.Txid)
			}
			if err != nil {
				p.mu.err = err

				messageBytesPool.Put(poolBytes)
				messageHandleInfosPool.Put(poolHandleInfos)
				continue
			}
			p.mu.results[header.Txid] = result
		}

		p.mu.readerElected = false
		p.cond.Broadcast()
	}
}

// Call sends the request over the channel with the specified ordinal
// and synchronously waits for a response. It then writes the response into the
// response.
func (p *ChannelProxy) Call(ordinal uint64, req Message, resp Message, gen_ordinal ...uint64) error {
	p.initOnce.Do(p.init)

	err := func() error {
		txid := p.nextTxid()

		p.mu.Lock()
		_, ok := p.mu.callsAwaitingReply[txid]
		if !ok {
			p.mu.callsAwaitingReply[txid] = struct{}{}
		}
		p.mu.Unlock()
		if ok {
			return newValueError(ErrDuplicateTxidWaiting, txid)
		}

		if err := p.send(txid, ordinal, req); err != nil {
			return err
		}
		return p.recv(txid, ordinal, resp, gen_ordinal...)
	}()
	if err != nil {
		// TODO: do something with this error?
		_ = p.Close()
	}
	return err
}
