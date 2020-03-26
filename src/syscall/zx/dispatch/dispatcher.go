// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package dispatch

import (
	"strconv"
	"sync"
	"syscall/zx"
)

// WaitResult represents a wait result that is returned by the callback.
// WaitResult determines whether the wait should be re-queued.
type WaitResult int

const (
	WaitFinished WaitResult = iota
	WaitAgain
)

// WaitID is a monotonically increasing ID which corresponds to a particular
// call to BeginWait. Note that it may become invalidated if a wait is dequeued.
type WaitID uint64

// WaitFlags represents the collection of certain options for waiting.
type WaitFlags uint32

const (
	HandleShutdown WaitFlags = 1 << 0 // Calls the callback on shutdown.
)

const (
	shutdownKey uint64 = 1
)

// Handler is the callback that will be called when the wait is complete.
type Handler func(*Dispatcher, zx.Status, *zx.PacketSignal) WaitResult

// waitContext is a bookkeeping structure for in-progress waits.
type waitContext struct {
	object   zx.Handle
	callback Handler
	trigger  zx.Signals
	flags    WaitFlags
}

// Dispatcher can read messages from a handle and assign them to a callback.
type Dispatcher struct {
	// port is the underlying port used to wait on signals and dispatch.
	port zx.Port

	mu struct {
		sync.RWMutex
		// objects is a map that manages wait contexts.
		objects    map[WaitID]*waitContext
		nextWaitID WaitID
		// handling is a map that manages the wait IDs currently being handled.
		handling map[WaitID]struct{}
		// serveLoops is the count of calls to dispatcher.Serve outstanding.
		serveLoops int
		// closed is whether Close has already been called.
		closed bool
	}
}

// NewDispatcher creates a new dispatcher.
func NewDispatcher() (*Dispatcher, error) {
	port, err := zx.NewPort(0)
	if err != nil {
		return nil, err
	}
	d := Dispatcher{
		port: port,
	}
	d.mu.objects = make(map[WaitID]*waitContext)
	d.mu.handling = make(map[WaitID]struct{})
	return &d, nil
}

func assertWaitResult(result WaitResult, status zx.Status) {
	if !(result == WaitFinished || (result == WaitAgain && status == zx.ErrOk)) {
		panic("expected " + strconv.Itoa(int(result)) + " for status " + strconv.Itoa(int(status)))
	}
}

// Close closes a dispatcher, shutting down all handles added to the dispatcher
// and all Serve loops.
func (d *Dispatcher) Close() {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.mu.closed {
		return
	}

	for i := 0; i < d.mu.serveLoops; i++ {
		if err := d.ShutdownOne(); err != nil {
			if err, ok := err.(*zx.Error); ok {
				switch err.Status {
				case zx.ErrShouldWait:
					// //docs/reference/syscalls/port_queue.md@e2c644: The port has too
					// many pending packets. This may be because Serve loops are stuck in
					// a dispatch callback and can't dequeue packets. Such a loop can't
					// be shut down otherwise - panic so that these Serve loops can be
					// killed and the system can restart the offending process.
					panic("dispatcher.Close(): zx_port_queue: too many pending packets to send shutdown packet")
				case zx.ErrBadHandle:
					// Port was closed out from under us; this shouldn't be possible
					// since we checked shutdown above.
					panic("dispatcher.Close(): attempted to zx_port_queue on closed port")
				default:
					panic("dispatcher.Close(): zx_port_queue unexpected error: " + err.Error())
				}
			}
		}
	}

	for _, obj := range d.mu.objects {
		if obj != nil && (obj.flags&HandleShutdown) != 0 {
			// Ignore the result; we won't be waiting again.
			result := obj.callback(d, zx.ErrCanceled, nil)
			assertWaitResult(result, zx.ErrCanceled)
		}
	}
	d.mu.objects = make(map[WaitID]*waitContext)
	d.mu.closed = true
}

// Busy-waits until d.mu.serveLoops >= n.
//
// Should only be used by tests.
func (d *Dispatcher) WaitForNServeLoopsForTesting(n int) {
	for {
		d.mu.RLock()
		loops := d.mu.serveLoops
		d.mu.RUnlock()
		if loops >= n {
			return
		}
	}
}

func (d *Dispatcher) getWaitID() WaitID {
	_, ok := d.mu.objects[d.mu.nextWaitID]
	for ok {
		d.mu.nextWaitID++
		_, ok = d.mu.objects[d.mu.nextWaitID]
	}
	return d.mu.nextWaitID
}

// BeginWait creates a new wait on the handle h for signals t. The new wait
// will respect the flags f, and call the handler c on wait completion.
func (d *Dispatcher) BeginWait(h zx.Handle, t zx.Signals, f WaitFlags, c Handler) (WaitID, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	// If this dispatcher has already been closed, notify the caller.
	if d.mu.closed {
		return 0, &zx.Error{Status: zx.ErrBadState}
	}

	// Register the wait.
	id := d.getWaitID()
	d.mu.objects[id] = &waitContext{
		object:   h,
		callback: c,
		trigger:  t,
		flags:    f,
	}

	// Schedule the wait on the port.
	err := d.port.WaitAsync(h, uint64(id), t, zx.PortWaitAsyncOnce)

	// If we fail, make sure to de-register the wait.
	if err != nil {
		delete(d.mu.objects, id)
	}
	return id, err
}

// CancelWait cancels the wait with the given WaitID.
func (d *Dispatcher) CancelWait(id WaitID) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	// Look up the wait context.
	wc, ok := d.mu.objects[id]
	if !ok {
		return &zx.Error{Status: zx.ErrNotFound}
	}

	// If we're currently handling it, it's not being waited on, so there's nothing
	// to cancel.
	if _, ok := d.mu.handling[id]; ok {
		return &zx.Error{Status: zx.ErrNotFound}
	}

	// Cancel the actual wait.
	err := d.port.Cancel(wc.object, uint64(id))
	// Deregister regardless of any error.
	delete(d.mu.objects, id)
	return err
}

func (d *Dispatcher) dispatch(id WaitID, wc *waitContext, signals *zx.PacketSignal) {
	// Deregister the handler before invoking it.
	d.mu.Lock()
	d.mu.handling[id] = struct{}{}
	d.mu.Unlock()

	// Call the handler.
	result := wc.callback(d, zx.ErrOk, signals)
	assertWaitResult(result, zx.ErrOk)
	switch result {
	case WaitAgain:
		// Re-arm the handler, as the handler requested. Use a fresh ID since there's a
		// chance the old ID has already been re-used.
		d.mu.Lock()
		delete(d.mu.handling, id)
		err := d.port.WaitAsync(wc.object, uint64(id), wc.trigger, zx.PortWaitAsyncOnce)
		d.mu.Unlock()

		// If we fail to re-arm, notify the handler of what happened.
		if err != nil {
			status := err.(*zx.Error).Status
			result = wc.callback(d, status, nil)
			assertWaitResult(result, status)
		}
	case WaitFinished:
		d.mu.Lock()
		delete(d.mu.handling, id)
		delete(d.mu.objects, id)
		d.mu.Unlock()
	}
}

// ShutdownOne signals that one Serve loop should exit.
//
// error reflects failure to queue the shutdown signal.
func (d *Dispatcher) ShutdownOne() error {
	return d.port.Queue(&zx.Packet{
		Hdr: zx.PacketHeader{
			Key:    shutdownKey,
			Type:   zx.PortPacketTypeUser,
			Status: zx.ErrOk,
		},
	})
}

// Serve runs until the dispatcher is closed, waiting for the port to return a
// packet and dispatches the relevant handlers.
//
// Serve exits when the Dispatcher is closed.
func (d *Dispatcher) Serve() {
	d.mu.Lock()
	closed := d.mu.closed
	if !closed {
		d.mu.serveLoops++
	}
	d.mu.Unlock()
	if closed {
		return
	}
	defer func() {
		d.mu.Lock()
		d.mu.serveLoops--
		if d.mu.serveLoops == 0 {
			d.port.Close()
		}
		d.mu.Unlock()
	}()
	for {
		// Wait for any handler to be ready
		var packet zx.Packet
		err := d.port.Wait(&packet, zx.TimensecInfinite)
		if err != nil {
			d.Close()
			return
		}
		id := WaitID(packet.Hdr.Key)

		if packet.Hdr.Type == zx.PortPacketTypeUser && packet.Hdr.Key == shutdownKey {
			return
		}
		// Get the object for dispatching.
		d.mu.RLock()
		wc, ok := d.mu.objects[id]
		d.mu.RUnlock()

		// If handler was removed while this packet was in the queue,
		// just go back to waiting.
		if !ok {
			continue
		}

		// Dispatch to the appropriate handler.
		if packet.Hdr.Type == zx.PortPacketTypeSignalOne {
			d.dispatch(id, wc, packet.Signal())
		}
		d.mu.RLock()
		closed := d.mu.closed
		d.mu.RUnlock()
		if closed {
			return
		}
	}
}
