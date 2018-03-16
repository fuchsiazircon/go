// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package dispatch

import (
	"sync"
	"syscall/zx"
)

// Result represents a wait result that is returned by the callback.
// Result determines whether the wait should be re-queued.
type Result int

const (
	WaitFinished Result = iota
	WaitAgain
)

// WaitID is a monotonically increasing ID which corresponds to a particular
// call to BeginWait. Note that it may become invalidated if a wait is dequeued.
type WaitID uint64

// WaitFlags represents the collection of certain options for waiting.
type WaitFlags uint32

const (
	WaitFlagHandleShutdown WaitFlags = 1 << 0 // Calls the callback on shutdown.
)

// Handler is the callback that will be called when the wait is complete.
type Handler func(*Dispatcher, WaitID, zx.Status, *zx.PacketSignal) Result

// waitContext is a bookkeeping structure for in-progress waits.
type waitContext struct {
	object   zx.Handle
	callback Handler
	trigger  Signals
	flags    WaitFlags
}

// Dispatcher can read messages from a handle and assign them to a callback.
type Dispatcher struct {
	// port is the underlying port used to wait on signals and dispatch.
	port zx.Port

	// objects is a map that manages wait contexts.
	mu         sync.RWMutex
	objects    map[WaitID]*waitContext
	nextWaitID WaitID
}

// New creates a new dispatcher.
func NewDispatcher() (*Dispatcher, error) {
	port, err := zx.NewPort(0)
	if err != nil {
		return nil, err
	}
	return &Dispatcher{
		port:    port,
		objects: make(map[WaitID]*waitContext),
	}, nil
}

// Closes a dispatcher, shutting down all handles added to the dispatcher.
func (d *Dispatcher) Close() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.port.Close()
	for _, obj := range d.objects {
		if obj != nil && (obj.flags&WaitFlagHandleShutdown) != 0 {
			// Ignore the result; we won't be waiting again.
			wc.callback(d, id, zx.ErrCanceled, nil)
		}
	}
	d.objects = make(map[WaitID]*waitContext)
}

func (d *Dispatcher) register(wc *waitContext) WaitID {
	d.mu.Lock()
	defer d.mu.Unlock()
	_, ok := d.objects[d.nextWaitID]
	for ok {
		d.nextWaitID++
		_, ok = objects[d.nextWaitID]
	}
	id := d.nextWaitID
	d.objects[id] = wc
	return id
}

func (d *Dispatcher) deregister(id WaitID) {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.objects, id)
}

func (d *Dispatcher) get(id WaitID) *waitContext {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.objects[id]
}

// BeginWait creates a new wait on the handle h for signals t. The new wait
// will respect the flags f, and call the handler c on wait completion.
func (d *Dispatcher) BeginWait(h zx.Handle, t Signals, f WaitFlags, c Handler) (WaitID, error) {
	id := d.register(&waitContext{
		object:   h,
		callback: c,
		trigger:  t,
		flags:    f,
	})
	err := d.port.WaitAsync(h, id, t, zx.PortWaitAsyncOnce)
	if err != nil {
		d.deregister(id)
	}
	return w, err
}

// CancelWait cancels the wait with the given WaitID.
func (d *Dispatcher) CancelWait(id WaitID) error {
	wc := d.get(id)
	if wc == nil {
		return &zx.Error{Status: zx.ErrNotFound}
	}
	if err := d.Port.Cancel(wc.object, id); err != nil {
		return err
	}
	d.deregister(id)
	return nil
}

func (d *Dispatcher) dispatch(id WaitID, wc *waitContext, signals *zx.PacketSignals) {
	result := wc.callback(d, id, zx.ErrOk, signals)
	switch result {
	case WaitAgain:
		// Re-arm the handler.
		err := d.port.WaitAsync(wc.object, id, wc.Signals, zx.PortWaitAsyncOnce)
		if err != nil {
			zxErr := err.(zx.Error)
			wc.callback(d, id, zxErr.Status, nil)
			d.deregister(id)
			return
		}
	case WaitFinished:
		d.deregister(id)
	}
}

// Serve runs indefinitely, waiting for the port to return a packet and dispatches
// the relevant handlers.
func (d *Dispatcher) Serve() {
	for {
		// Wait for any handler to be ready
		var packet zx.Packet
		err := d.port.Wait(&packet, zx.TimensecInfinite)
		zxErr := err.(zx.Error)
		if err != nil {
			d.Close()
			return
		}
		id := packet.Hdr.Key
		wc := d.get(id)
		if wc == nil {
			// The handler was removed while this packet was in the queue.
			continue
		}
		// Dispatch to the appropriate handler.
		if (packet.Hdr.Type == PortPacketTypeSignalOne) != 0 {
			go d.dispatch(id, wc, packet.Signal())
		}
	}
}
