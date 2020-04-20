// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package fidl

import (
	"sync"
	"syscall/zx"
	"syscall/zx/dispatch"
	"syscall/zx/internal/context"
)

const prefix = "zx/fidl: "

var (
	initDispatcherOnce sync.Once
	// defaultDispatcher is a process-local dispatcher.
	defaultDispatcher *dispatch.Dispatcher
)

// Serve is a blocking call to the process-local dispatcher's serve method.
func Serve() {
	getDefaultDispatcher().Serve()
}

type bindingState int32

const (
	idle bindingState = iota
	handling
	cleanup
	closed
)

// Binding binds the implementation of a Stub to a Channel.
//
// A Binding listens for incoming messages on the Channel, decodes them, and
// asks the Stub to dispatch to the appropriate implementation of the interface.
// If the message expects a reply, the Binding will also encode the reply and
// send it back over the Channel.
type Binding struct {
	// Stub is a wrapper around an implementation of a FIDL interface which
	// knows how to dispatch to a method by ordinal.
	Stub Stub

	// Channel is the Channel primitive to which the Stub is bound.
	Channel zx.Channel

	// id is an identifier for this waiter in the process-local dispatcher.
	id *dispatch.WaitID

	// errHandler is called with connection errors, when encountered.
	errHandler func(error)

	// handling is an atomically-updated signal which represents the state of the
	// binding.
	stateMu sync.Mutex
	state   bindingState

	// ctx holds this binding's binding key and its dispatcher.
	ctx context.Context
}

// Should be called via initDispatcherOnce.
func initDefaultDispatcher() {
	disp, err := dispatch.NewDispatcher()
	if err != nil {
		panic(prefix + "failed to create dispatcher: " + err.Error())
	}
	defaultDispatcher = disp
}

func getDefaultDispatcher() *dispatch.Dispatcher {
	initDispatcherOnce.Do(initDefaultDispatcher)
	return defaultDispatcher
}

func (b *Binding) Init(errHandler func(error)) error {
	return b.InitWithDispatcher(getDefaultDispatcher(), errHandler)
}

func (b *Binding) handler(err error, sigs *zx.PacketSignal) (result dispatch.WaitResult) {
	b.stateMu.Lock()
	if b.state == cleanup {
		b.close()
		b.stateMu.Unlock()
		return dispatch.WaitFinished
	}
	b.state = handling
	b.stateMu.Unlock()
	defer func() {
		b.stateMu.Lock()
		defer b.stateMu.Unlock()
		if b.state == cleanup {
			// close will set b.state to closed.
			b.close()
			result = dispatch.WaitFinished
		} else {
			// otherwise, go to idle (out of handling state)
			b.state = idle
		}
	}()
	if err != nil {
		b.errHandler(err)
		return dispatch.WaitFinished
	}
	if sigs.Observed&zx.SignalChannelReadable != 0 {
		for i := uint64(0); i < sigs.Count; i++ {
			shouldWait, err := b.dispatch()
			if err != nil {
				b.errHandler(err)
				return dispatch.WaitFinished
			}
			if shouldWait {
				return dispatch.WaitAgain
			}
		}
		return dispatch.WaitAgain
	}
	b.errHandler(&zx.Error{Status: zx.ErrPeerClosed})
	return dispatch.WaitFinished
}

// InitWithDispatcher initializes a Binding using the given dispatcher.
func (b *Binding) InitWithDispatcher(d *dispatch.Dispatcher, errHandler func(error)) error {
	b.ctx = dispatch.WithDispatcher(b.ctx, d)
	b.state = idle
	b.errHandler = errHandler

	b.stateMu.Lock()
	// We defer unlocking the state here so that there's no way that the wait
	// actually triggers and tries to cancel the wait before we've stored the id.
	defer b.stateMu.Unlock()

	// Start the wait on the Channel.
	id, err := d.BeginWait(
		zx.Handle(b.Channel),
		zx.SignalChannelReadable|zx.SignalChannelPeerClosed,
		b.handler,
	)
	if err != nil {
		return err
	}
	b.id = &id
	return nil
}

// dispatch reads from the underlying Channel and dispatches into the Stub.
//
// Returns true if the channel should be waited, or false if there is more data to be read.
func (b *Binding) dispatch() (bool, error) {
	respb := messageBytesPool.Get().([]byte)
	resphi := messageHandleInfosPool.Get().([]zx.HandleInfo)
	resphd := messageHandleDispositionsPool.Get().([]zx.HandleDisposition)

	defer messageBytesPool.Put(respb)
	defer messageHandleInfosPool.Put(resphi)
	defer messageHandleDispositionsPool.Put(resphd)

	err := ServeOnce(b.ctx, b.Stub, b.Channel, respb, resphi, resphd, false)
	if err, ok := err.(*zx.Error); ok && err.Status == zx.ErrShouldWait {
		return true, nil
	}
	return false, err
}

func ServeOnce(ctx Context, stub Stub, channel zx.Channel, b []byte, hi []zx.HandleInfo, hd []zx.HandleDisposition, retry bool) error {
	origB := b

	// Arrange for unconsumed handles to close on return.
	defer func() {
		for _, hi := range hi {
			_ = hi.Handle.Close()
		}
		for _, hd := range hd {
			_ = hd.Handle.Close()
		}
	}()
	hi = hi[:0]
	hd = hd[:0]

	var nb, nh uint32
	read := func() error {
		var err error
		nb, nh, err = channel.ReadEtc(b, hi[:cap(hi)], 0)
		return err
	}
	if retry {
		read = func() error {
			return withRetry(read, zx.Handle(channel), zx.SignalChannelReadable, zx.SignalChannelPeerClosed)
		}
	}
	if err := read(); err != nil {
		return err
	}
	b = b[:nb]
	hi = hi[:nh]

	var reqHeader MessageHeader
	hnb, hnh, err := Unmarshal(b, hi, &reqHeader)
	if err != nil {
		return err
	}
	b = b[hnb:]
	hi = hi[hnh:]

	if !reqHeader.IsSupportedVersion() {
		return ErrUnknownMagic
	}

	marshalerCtx := reqHeader.NewCtx()
	ctx = WithMarshalerContext(ctx, marshalerCtx)
	p, shouldRespond, err := stub.Dispatch(DispatchArgs{
		Ctx:         ctx,
		Ordinal:     reqHeader.Ordinal,
		Bytes:       b,
		HandleInfos: hi,
	})
	if err != nil {
		return err
	}
	// All handles used, prevent deferred cleanup.
	hi = nil

	b = origB

	if shouldRespond {
		respHeader := marshalerCtx.NewHeader()
		respHeader.Ordinal = reqHeader.Ordinal
		respHeader.Txid = reqHeader.Txid
		cnb, cnh, err := MarshalHeaderThenMessage(&respHeader, p, b, hd[:cap(hd)])
		if err != nil {
			return err
		}
		b = b[:cnb]
		hd = hd[:cnh]
		write := func() error {
			return channel.WriteEtc(b, hd, 0)
		}
		if retry {
			write = func() error {
				return withRetry(write, zx.Handle(channel), zx.SignalChannelWritable, zx.SignalChannelPeerClosed)
			}
		}
		if err := write(); err != nil {
			return err
		}
		// All handles sent, prevent deferred cleanup.
		hd = nil
	}

	return nil
}

// Close cancels any outstanding waits, resets the Binding's state, and closes
// the bound Channel once any out-standing requests are finished being handled.
func (b *Binding) Close() error {
	b.stateMu.Lock()
	defer b.stateMu.Unlock()
	if zx.Handle(b.Channel) == zx.HandleInvalid || b.state == cleanup || b.state == closed {
		panic(prefix + "double binding close")
	}
	switch b.state {
	case idle:
		return b.close()
	case handling:
		b.state = cleanup
	}
	return nil
}

// close cancels any outstanding waits, resets the Binding's state, and
// closes the bound Channel. This method is not thread-safe, and should be
// called with the binding's mutex set.
func (b *Binding) close() error {
	d, ok := dispatch.GetDispatcher(b.ctx)
	if !ok {
		panic("context expected to contain dispatcher")
	}
	if err := d.CancelWait(*b.id); err != nil {
		if err, ok := err.(*zx.Error); !ok || err.Status != zx.ErrNotFound {
			// Possible errors:
			//
			// ZX_ERR_BAD_HANDLE: indicates that either the port or the channel have
			// been closed. Should never happen because the channel is only closed
			// here.
			//
			// ZX_ERR_WRONG_TYPE: indicates the port handle isn't a port.
			//
			// ZX_ERR_ACCESS_DENIED: indicates missing rights.
			//
			// ZX_ERR_NOT_SUPPORTED: indicates the channel isn't a channel.
			//
			// These errors all indicate bugs in the implementation. Panic.
			//
			// TODO(fxbug.dev/50327): figure out why this sometimes returns
			// ZX_ERR_BAD_HANDLE and restore the panic.
			if !ok || err.Status != zx.ErrBadHandle {
				panic(prefix + err.Error())
			}
		}
	}
	b.id = nil
	b.state = closed
	return b.Channel.Close()
}

// BindingKey is a key which maps to a specific binding.
//
// It is only valid for the BindingSet that produced it.
type BindingKey uint64

// BindingSet is a managed set of Bindings which know how to unbind and
// remove themselves in the event of a connection error.
type BindingSet struct {
	mu       sync.Mutex
	nextKey  BindingKey
	bindings map[BindingKey]*Binding
}

// Add forwards its arguments to AddToDispatcher with the default dispatcher.
func (b *BindingSet) Add(s Stub, c zx.Channel, onError func(error)) (BindingKey, error) {
	return b.AddToDispatcher(s, c, getDefaultDispatcher(), onError)
}

// AddToDispatcher creates a new Binding, initializes it, and adds it to the
// set, using the default process-local singleton dispatcher if none is provided.
//
// onError is an optional handler than may be passed which will be called after
// the binding between the Stub and the Channel is successfully closed.
func (b *BindingSet) AddToDispatcher(s Stub, c zx.Channel, d *dispatch.Dispatcher, onError func(error)) (BindingKey, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	key := b.nextKey
	binding := &Binding{
		Stub:    s,
		Channel: c,
		ctx:     context.Background(),
	}
	if b.bindings == nil {
		b.bindings = make(map[BindingKey]*Binding)
	}
	errHandler := func(err error) {
		if b.Remove(key) && onError != nil {
			onError(err)
		}
	}
	if err := binding.InitWithDispatcher(d, errHandler); err != nil {
		return 0, err
	}

	binding.ctx = WithBindingKey(binding.ctx, key)

	b.bindings[key] = binding
	b.nextKey += 1
	return key, nil
}

// Size returns the number of BindingKeys in the BindingSet.
func (b *BindingSet) Size() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.bindings)
}

// BindingKeys returns a copy slice of all the BindingKeys in the BindingSet.
func (b *BindingSet) BindingKeys() []BindingKey {
	b.mu.Lock()
	defer b.mu.Unlock()
	r := make([]BindingKey, 0, len(b.bindings))
	for key := range b.bindings {
		r = append(r, key)
	}
	return r
}

// ProxyFor returns an event proxy created from the channel of the binding referred
// to by key.
func (b *BindingSet) ProxyFor(key BindingKey) (*ChannelProxy, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if binding, ok := b.bindings[key]; ok {
		return &ChannelProxy{Channel: binding.Channel}, true
	}
	return nil, false
}

// Remove removes a Binding from the set when it is next idle.
//
// Note that this method invalidates the key, and it will never remove a Binding
// while it is actively being handled.
//
// Returns true if a Binding was found and removed.
func (b *BindingSet) Remove(key BindingKey) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if binding, ok := b.bindings[key]; ok {
		delete(b.bindings, key)

		// Close the binding before calling the callback.
		if err := binding.Close(); err != nil {
			// Just panic. The only reason this can fail is if the handle
			// is bad, which it shouldn't be if we're tracking things. If
			// it does fail, better to fail fast.
			panic(prefix + err.Error())
		}
		return true
	}
	return false
}

// Close removes all the bindings from the set.
func (b *BindingSet) Close() {
	// Lock, close all the bindings, and clear the map.
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, binding := range b.bindings {
		if err := binding.Close(); err != nil {
			// Just panic. The only reason this can fail is if the handle
			// is bad, which it shouldn't be if we're tracking things. If
			// it does fail, better to fail fast.
			panic(prefix + err.Error())
		}
	}
	b.bindings = nil
}
