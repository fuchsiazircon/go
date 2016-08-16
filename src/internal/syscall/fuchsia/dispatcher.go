// Copyright 2016 The Fuchsia Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// +build fuchsia

package fuchsia

import (
	"unsafe"
)

type dispatcherCallback func(h Handle, callback interface{}, cookie int64) Status

type handleWrapper struct {
	h        Handle
	flags    uint32
	callback interface{}
	cookie   int64
}

// handleWrapper flag options
const (
	// flagDisconnected identifies that a handleWrapper is no longer usable.
	flagDisconnected = 1
)

// MxioDispatcher can read messages from a handle and assign them to a callback.
type MxioDispatcher struct {
	ioport Handle
	// This callback is called when the handle is readable or closed.
	// Passing '0' to this callback as a handle indicates that the handle has been closed.
	// A negative return value indicates an error.
	callback dispatcherCallback
}

// Custom dispatcher errors
const (
	// If returned from dispatcher callback, indicates that there are no more messages to read.
	ErrDispatcherNoWork = -9999
	// If returned from dispatcher callback, indicates that the message was handed to another
	// server.
	ErrDispatcherIndirect = -9998
)

// New creates a new dispatcher
func New(callback dispatcherCallback) (*MxioDispatcher, Status) {
	ioport, status := IoPortCreate(0)
	if status != ErrOk {
		return nil, status
	}
	return &MxioDispatcher{
		callback: callback,
		ioport:   ioport,
	}, ErrOk
}

// Closes a dispatcher, shutting down all handles added to the dispatcher and preventing additional
// handles from being added.
func (d *MxioDispatcher) close() {
	HandleClose(d.ioport)
}

// Unbind a handler from the dispatcher to prevent further messages
func (d *MxioDispatcher) disconnectHandler(hw *handleWrapper) {
	println("					   <<< d.DISCONNECT HANDLER")
	key := (uint64)(uintptr(unsafe.Pointer(hw)))
	IoPortBind(d.ioport, key, hw.h, 0)

	var packet MxioPacket
	packet.Hdr.Key = key
	packet.Signals = SignalSignaled
	IoPortQueue(d.ioport, &packet, MxioPacketSize)
	hw.flags |= flagDisconnected
}

// drainAllMessages calls the dispatcher callback on each readable message on the specific handle.
func (d *MxioDispatcher) drainAllMessages(hw *handleWrapper) (disconnected bool) {
	println("					   <<< DRAIN ALL MESSAGES")
	for {
		println("					   <<< CALLING INTO DISPATCHER")
		if r := d.callback(hw.h, hw.callback, hw.cookie); r != 0 {
			println("					   <<< CALLING INTO DISPATCHER -- DONE")
			if r == ErrDispatcherNoWork {
				println("					   <<< CALLING INTO DISPATCHER -- NO MORE WORK")
				// No more messages to read
				return false
			}
			if r < 0 {
				// Synthesize a close
				println("					   <<< CALLING INTO DISPATCHER -- CLOSE")
				d.callback(0, hw.callback, hw.cookie)
			}
			d.disconnectHandler(hw)
			return true
		}
	}
}

// Serve launches a dispatcher, which will continue serving 'forever'.
// The dispatcher waits on all handlers bound to it, and calls the callback of these handles as soon
// as any of them become readable or closed.
//
// It is recommended to call serve by launching a new goroutine.
func (d *MxioDispatcher) Serve() {
	println("					   <<< d.SERVE")
	for {
		// Wait for any handler to be ready
		packet, status := IoPortWait(d.ioport, MxioPacketSize)
		println("					   <<< d.SERVE PACKET SEEN")
		if status != ErrOk {
			println("					   <<< d.SERVE PACKET SEEN, NOT OKAY")
			// Destroy dispatcher
			HandleClose(d.ioport)
			return
		}
		println(" ... packet.Hdr.Key")
		println(packet.Hdr.Key)
		hw := (*handleWrapper)(unsafe.Pointer(uintptr(packet.Hdr.Key)))
		println(" ... cookie")
		println(hw.cookie)
		if (hw.flags & flagDisconnected) != 0 {
			if (packet.Signals & SignalSignaled) != 0 {
				// Destroy the single handler attempting to communicate with the dispatcher
				HandleClose(hw.h)
			}
			continue
		}
		// Read everything we can from this single handler
		if (packet.Signals & SignalReadable) != 0 {
			if d.drainAllMessages(hw) {
				// We disconnected from the handle -- don't bother considering a close
				continue
			}
		}
		// We haven't yet disconnected from the handler. Should we?
		if (packet.Signals & SignalPeerClosed) != 0 {
			d.callback(0, hw.callback, hw.cookie)
			d.disconnectHandler(hw)
		}
	}
}

// AddHandle adds a handle to the dispatcher, with an associated callback.  The callback will be
// called by the dispatcher server, as soon as |h| becomes readable or closed.
func (d *MxioDispatcher) AddHandle(h Handle, callback interface{}, cookie int64) Status {
	hw := &handleWrapper{
		h:        h,
		flags:    0,
		callback: callback,
		cookie:   cookie,
	}
	key := (uint64)(uintptr(unsafe.Pointer(hw)))
	println(" ... key")
	println(key)
	hw2 := (*handleWrapper)(unsafe.Pointer(uintptr(key)))
	println(" ... converted back to hw2, cookie:")
	println(hw2.cookie)
	return IoPortBind(d.ioport, key, h, SignalReadable|SignalPeerClosed)
}
