// Copyright 2016 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package rio

import (
	"sync"
	"unsafe"

	"internal/syscall/fuchsia"
	"internal/syscall/fuchsia/mxio"
)

// RemoteIO is an object which manages file-like operations on a remote object, accessible through a
// handle.
type RemoteIO struct {
	sync.Mutex                // TODO(smklein): This might be removed soon? What is it locking?
	h          fuchsia.Handle // Message pipe handle for the RPC
	e          fuchsia.Handle // Event handle for device state signals
	flags      uint32
}

// New returns a new RemoteIO object
func New(handle []fuchsia.Handle) (*RemoteIO, fuchsia.Status) {
	r := &RemoteIO{}
	if len(handle) > 0 {
		r.h = handle[0]
	}
	if len(handle) > 1 {
		r.e = handle[1]
	}
	return r, fuchsia.ErrOk
}

// Txn completes the client-side part of the RIO transaction.
// It creates a message pipe, writes |msg| (+ reply pipe), waits for a response, reads the
// response back into |msg|, and signals an error if anything goes wrong along the way.
func (r *RemoteIO) Txn(msg *Msg) fuchsia.Status {
	msg.Magic = MessageMagic
	if !msg.IsValid() {
		return fuchsia.ErrInvalidArgs
	}
	rpipe, status := fuchsia.MessagePipeCreate(fuchsia.FlagReplyPipe)
	if status < 0 {
		return status
	}

	// Package the reply pipe into the message itself
	msg.SetReplyPipe()
	msg.Handle[msg.Hcount] = rpipe[1]
	msg.Hcount++
	rh := rpipe[0]
	defer fuchsia.HandleClose(rh) // Our end of the reply pipe -- close it before returning.

	// Send the message (containing the reply pipe) over the RIO handle
	if status = msg.WriteMsg(r.h); status < 0 {
		msg.DiscardHandles() // If we can't transmit these handles, drop them.
		return status
	}

	// Wait for a response on the reply pipe
	signals, status := fuchsia.HandleWaitOne(rh, fuchsia.SignalReadable|fuchsia.SignalPeerClosed, fuchsia.TimensecInfinite)
	if status < 0 {
		return status
	} else if (signals.Satisfied&fuchsia.SignalPeerClosed != 0) &&
		(signals.Satisfied&fuchsia.SignalReadable == 0) {
		// Closed, nothing to read
		fuchsia.HandleClose(rh)
		return fuchsia.ErrChannelClosed
	}

	// Set the Handle count to the maximum possible value. This is just a conservative mechanism; if
	// the message is poorly transmitted, this encourages 'DiscardHandles' to throw away as many
	// handles as possible.
	msg.Hcount = MessageMaxHandles + 1

	// Read the response which is ready on the handle.
	numBytes, _, status := msg.ReadMsg(rh)
	if status < 0 {
		return status
	}
	// The kernel ensures that the reply pipe endpoint is the last handle returned
	msg.Hcount--
	fuchsia.HandleClose(msg.Handle[msg.Hcount])

	if !msg.IsValidIncoming(numBytes) || msg.Op() != OpStatus {
		msg.DiscardHandles() // If these handles were transmitted poorly, drop them
		return fuchsia.ErrIO
	}

	// Check for remote error
	if status = fuchsia.Status(msg.Arg); status >= 0 {
		return status
	}

	msg.DiscardHandles() // Throw away any remaining handles; no one else will see them
	return status
}

func (r *RemoteIO) Read(out []byte) (int, fuchsia.Status) {
	var status fuchsia.Status
	size := len(out)
	count := 0
	for size > 0 {
		xfer := MessageChunkSize // Read to |out| in chunks
		if size < xfer {
			xfer = size
		}

		var msg Msg
		msg.SetOp(OpRead)
		msg.Arg = int32(xfer)

		if status = r.Txn(&msg); status < 0 {
			break
		}
		transferred := int(status)
		msg.DiscardHandles()

		if transferred > int(msg.Datalen) || transferred > xfer {
			status = fuchsia.ErrIO
			break
		}
		copy(out[count:count+transferred], msg.Data[:transferred])
		count += transferred
		size -= transferred
	}

	if count == len(out) {
		status = fuchsia.ErrOk
	}
	return count, status
}

func (r *RemoteIO) Write(p []byte) (int, fuchsia.Status) {
	var status fuchsia.Status
	count := 0
	for len(p) > 0 {
		xfer := MessageChunkSize // Write |p| in chunks
		if len(p) < xfer {
			xfer = len(p)
		}

		var msg Msg
		msg.SetOp(OpWrite)
		msg.Datalen = uint32(xfer)

		if status = r.Txn(&msg); status < 0 {
			break
		}
		transferred := int(status) // |status| actually means 'byte transferred'
		msg.DiscardHandles()       // We shouldn't be receiving handles
		if transferred > xfer {
			status = fuchsia.ErrIO
			break
		}
		count += transferred
		p = p[transferred:]
		if transferred < xfer { // Short write
			status = fuchsia.ErrIO
			break
		}
	}

	if len(p) == 0 {
		status = fuchsia.ErrOk
	}
	return count, status
}

func (r *RemoteIO) Seek(offset int64, whence int) (int64, fuchsia.Status) {
	var msg Msg
	msg.SetOp(OpSeek)
	msg.SetOff(int64(offset))
	msg.Arg = int32(whence)

	if status := r.Txn(&msg); status < 0 {
		return 0, status
	}
	msg.DiscardHandles()
	return msg.Off(), fuchsia.ErrOk
}

// Misc implements a few operations, which I am ignoring for the moment
func (r *RemoteIO) Misc() fuchsia.Status {
	panic("RIO Misc Unimplemented")
}

func (r *RemoteIO) Close() fuchsia.Status {
	var msg Msg
	msg.SetOp(OpClose)
	var status fuchsia.Status
	if status = r.Txn(&msg); status >= 0 {
		msg.DiscardHandles()
	}

	rioHandle := r.h
	r.h = 0
	fuchsia.HandleClose(rioHandle)
	if r.e > 0 {
		rioHandle = r.e
		r.e = 0
		fuchsia.HandleClose(rioHandle)
	}

	return status
}

// GetObject requests an MXIO object remotely
func (r *RemoteIO) GetObject(op uint32, name string, flags int32, mode uint32) ([]fuchsia.Handle, fuchsia.MxioProtocol, fuchsia.Status) {
	if name == "" || len(name) > MessageChunkSize {
		return nil, 0, fuchsia.ErrInvalidArgs
	}
	var msg Msg
	msg.SetOp(op)
	msg.Datalen = uint32(len(name))
	msg.Arg = flags
	msg.SetMode(mode)
	copy(msg.Data[:], name)

	if status := r.Txn(&msg); status < 0 {
		return nil, fuchsia.ProtocolUndefined, status
	}

	return msg.Handle[:msg.Hcount], msg.Protocol(), fuchsia.ErrOk
}

// Open opens an MXIO object remotely
func (r *RemoteIO) Open(path string, flags int32, mode uint32) (mxio.Mxio, fuchsia.Status) {
	handles, protocol, status := r.GetObject(OpOpen, path, flags, mode)
	if status <= 0 {
		return nil, status
	}
	switch protocol {
	case fuchsia.ProtocolPipe:
		// TODO(smklein): Call "New" on a PipeIO object
		panic("Unimplemented")
	case fuchsia.ProtocolRemote:
		return New(handles)
	}
	// TODO(smklein): Discard handles?
	return nil, fuchsia.ErrNotSupported
}

func (r *RemoteIO) Clone() ([]fuchsia.Handle, fuchsia.Status) {
	handles, _, status := r.GetObject(OpClone, "", 0, 0)
	if status <= 0 {
		return nil, status
	}
	return handles, fuchsia.ErrOk
}

func (r *RemoteIO) Wait(events uint32, timeout fuchsia.Time) (uint32, fuchsia.Status) {
	panic("RIO Wait unimplemented")
}

func (r *RemoteIO) Ioctl(op uint32, in []byte) ([]byte, fuchsia.Status) {
	var msg Msg
	if len(in) > fuchsia.MxioIoctlMaxInput {
		return nil, fuchsia.ErrInvalidArgs
	}
	msg.SetOp(OpIoctl)
	msg.Datalen = uint32(len(in))
	msg.Arg = MessageChunkSize
	msg.SetIoctlOp(op)
	copy(msg.Data[:], in)

	status := r.Txn(&msg)
	if status < 0 {
		return nil, status
	}

	out := make([]byte, MessageChunkSize)
	copy(out, msg.Data[:msg.Datalen])
	if op == fuchsia.IoctlDeviceGetHandle {
		// TODO(smklein): Avoid using unsafe pointers
		outHandle := *(*[]fuchsia.Handle)(unsafe.Pointer(&out))
		if msg.Hcount > 0 {
			outHandle[0] = msg.Handle[0] // Give the first handle back to the Ioctl caller
			msg.Handle[0] = 0            // Avoid closing this handle; we've put it in out
			msg.DiscardHandles()
		} else {
			outHandle[0] = 0 // We have no handles to give
		}
	} else {
		msg.DiscardHandles()
	}
	return out, status
}
