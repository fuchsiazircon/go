// Copyright 2016 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package zxsocket

import (
	"sync/atomic"
	"syscall/zx"
	"syscall/zx/fdio"
	"unsafe"
)

// RemoteZXIO is an object which manages file-like operations on a remote object, accessible through a
// handle.
type RemoteZXIO struct {
	h    zx.Socket // Socket handle for the RPC
	txid uint32    // Transaction ID used for synchronous remoteio calls

	flags uint32
}

// RemoteZXIO flags
const (
	SocketFlagsDidListen = 1 << iota // ZXSIO_DID_LISTEN
)

// New returns a new RemoteZXIO object
func NewZXIO(handle zx.Handle) (*RemoteZXIO, error) {
	r := &RemoteZXIO{}
	r.h = zx.Socket(handle)
	return r, nil
}

// txn completes the client-side part of the RIO transaction.
func (r *RemoteZXIO) txn(msg *Msg) (uint32, error) {
	if !msg.IsValid() {
		return 0, zx.Error{Status: zx.ErrInvalidArgs, Text: "RemoteZXIO"}
	}

	msg.Txid = atomic.AddUint32(&r.txid, 1) - 1
	msgBytes := (*[MessageSizeMax]byte)(unsafe.Pointer(msg))
	numBytes, err := WriteControl(r.h, msgBytes[:MessageHeaderSize+msg.Datalen])
	if err != nil {
		return 0, err
	}
	numBytes, err = ReadControl(r.h, msgBytes[:])
	if err != nil {
		return 0, err
	}

	if !msg.IsValidIncoming(uint32(numBytes)) || msg.Op() != OpStatus {
		return 0, zx.Error{Status: zx.ErrIO, Text: "RemoteZXIO"}
	}

	// Check for remote error
	status := zx.Status(msg.Arg)
	if status < 0 {
		return 0, zx.Error{Status: status, Text: "RemoteZXIO"}
	}
	return uint32(status), nil
}

func (r *RemoteZXIO) Read(out []byte) (int, error) {
	return r.read(OpRead, out, -1)
}

func (r *RemoteZXIO) ReadAt(out []byte, off int64) (int, error) {
	return r.read(OpReadAt, out, off)
}

func (r *RemoteZXIO) read(op uint32, out []byte, off int64) (int, error) {
	var status zx.Status
	size := uint32(len(out))
	xferTotal := 0
	for size > 0 {
		xfer := uint32(MessageChunkSize) // Read to out in chunks
		if size < xfer {
			xfer = size
		}

		var msg Msg
		msg.SetOp(op)
		msg.Arg = int32(xfer)
		if op == OpReadAt {
			msg.SetOff(off)
		}

		r, err := r.txn(&msg)
		if err != nil {
			if mxe, ok := err.(zx.Error); ok {
				status = mxe.Status
			} else {
				status = zx.ErrIO
			}
			break
		}
		msg.DiscardHandles()

		if r > msg.Datalen || r > xfer {
			status = zx.ErrIO
			break
		}
		copy(out[xferTotal:], msg.Data[:r])
		xferTotal += int(r)
		size -= r
		if op == OpReadAt {
			off += int64(r)
		}

		// stop at short read
		if r < xfer {
			break
		}
	}

	if status != 0 {
		return xferTotal, zx.Error{Status: status, Text: "RemoteZXIO.read"}
	}
	return xferTotal, nil
}

func (r *RemoteZXIO) Write(p []byte) (int, error) {
	return r.write(OpWrite, p, -1)
}
func (r *RemoteZXIO) WriteAt(p []byte, off int64) (int, error) {
	return r.write(OpWriteAt, p, off)
}
func (r *RemoteZXIO) write(op uint32, p []byte, off int64) (int, error) {
	var status zx.Status
	xferTotal := 0
	for len(p) > 0 {
		xfer := uint32(MessageChunkSize) // Write p in chunks
		if uint32(len(p)) < xfer {
			xfer = uint32(len(p))
		}

		var msg Msg
		msg.SetOp(op)
		msg.Datalen = xfer
		if op == OpWriteAt {
			msg.SetOff(off)
		}
		copy(msg.Data[:xfer], p[:xfer])

		transferred, err := r.txn(&msg)
		if err != nil {
			if mxe, ok := err.(zx.Error); ok {
				status = mxe.Status
			} else {
				status = zx.ErrIO
			}
			break
		}
		msg.DiscardHandles() // We shouldn't be receiving handles
		if transferred > xfer {
			status = zx.ErrIO
			break
		}
		xferTotal += int(transferred)
		p = p[transferred:]
		if op == OpWriteAt {
			off += int64(transferred)
		}
		if transferred < xfer { // Short write
			status = zx.ErrIO
			break
		}
	}

	if len(p) != 0 {
		return xferTotal, zx.Error{Status: status, Text: "RemoteZXIO.write"}
	}
	return xferTotal, nil
}

func (r *RemoteZXIO) Seek(offset int64, whence int) (int64, error) {
	var msg Msg
	msg.SetOp(OpSeek)
	msg.SetOff(offset)
	msg.Arg = int32(whence)

	if _, err := r.txn(&msg); err != nil {
		return 0, err
	}
	msg.DiscardHandles()
	return msg.Off(), nil
}

func (r *RemoteZXIO) Close() error {
	var msg Msg
	msg.SetOp(OpClose)

	ret, err := r.txn(&msg)
	if ret >= 0 {
		msg.DiscardHandles()
	}

	r.h.Close()
	r.h = 0

	if err != nil {
		return err
	}
	return nil
}

// getObject requests an FDIO object remotely
func getObject(rio *zx.Channel, op uint32, name string, flags uint32, mode uint32) (*zx.Channel, *fdio.RioDescription, error) {
	if len(name) > MessageChunkSize {
		return nil, nil, zx.Error{Status: zx.ErrInvalidArgs, Text: "RemoteZXIO"}
	}
	var msg Msg
	msg.SetOp(op)
	msg.Datalen = uint32(len(name))
	msg.Arg = int32(flags)
	msg.SetMode(mode)
	copy(msg.Data[:], name)

	return replyChannelCall(rio, &msg)
}

func replyChannelCall(rio *zx.Channel, msg *Msg) (*zx.Channel, *fdio.RioDescription, error) {
	// Create a new channel to receive the 'callback' on
	h, rh, err := zx.NewChannel(0)
	if err != nil {
		return nil, nil, err
	}
	msg.Arg |= OpenFlagDescribe
	msg.Handle[0] = rh.Handle
	msg.Hcount = 1

	// Write the (one-way) OPEN or CLONE request message
	if err := msg.WriteChannelMsg(rio); err != nil {
		msg.DiscardHandles()
		h.Close()
		return nil, nil, err
	}

	// Wait
	h.Handle.WaitOne(zx.SignalChannelReadable|zx.SignalChannelPeerClosed, zx.TimensecInfinite)

	// Attempt to read the callback response
	var ro fdio.RioDescription
	if status := ro.Read(h.Handle, 0); status < 0 {
		return nil, nil, zx.Error{Status: status, Text: "RemoteZXIO.replyChannelCall"}
	} else {
		return h, &ro, nil
	}
}

func connect(svc zx.Handle, cnxn zx.Handle, op uint32, name string) error {
	if len(name) >= fdio.PathMax {
		return zx.Error{Status: zx.ErrInvalidArgs, Text: "RemoteZXIO.connect"}
	}

	msg := Msg{}
	msg.SetOp(op)
	msg.Datalen = uint32(len(name))
	msg.Arg = fdio.OpOpenFlagRDWR
	msg.SetMode(0755)
	msg.Hcount = 1
	msg.Handle[0] = cnxn
	copy(msg.Data[:], name)

	if err := msg.WriteChannelMsg(&zx.Channel{svc}); err != nil {
		cnxn.Close()
		return err
	}

	return nil
}

func ServiceConnect(svcpath string, h zx.Handle) error {
	// Otherwise attempt to connect through the root namespace.
	ns, err := fdio.NewNSFromMap(zx.RootNSMap)
	if err == nil {
		return ns.Connect(svcpath, h)
	}
	h.Close()
	return zx.Error{Status: zx.ErrNotFound, Text: "RemoteZXIO.ServiceConnect"}
}

func ServiceConnectAt(dir zx.Handle, path string, h zx.Handle) error {
	if !dir.IsValid() || !h.IsValid() {
		return zx.Error{Status: zx.ErrInvalidArgs, Text: "RemoteZXIO.ServiceConnectAt"}
	}
	return connect(dir, h, OpOpen, path)
}

func closeAll(handles []zx.Handle) {
	for i := range handles {
		handles[i].Close()
	}
}

// Consumes handles, wrapping them in fdio object or closing them on error.
func createFromHandles(handle zx.Handle, info fdio.ObjectInfo) (fdio.FDIO, error) {
	handles := append([]zx.Handle{handle}, info.GetHandles()...)
	switch info.Tag {
	case fdio.ProtocolService:
		return fdio.NewRIO(handles)
	case fdio.ProtocolFile:
		return fdio.NewRIO(handles)
	case fdio.ProtocolDirectory:
		return fdio.NewRIO(handles)
	case fdio.ProtocolPipe:
		return fdio.NewPipe(handles)
	case fdio.ProtocolVMOFile:
		handles[0].Close()
		vInfo := info.VMOFile()
		return fdio.NewVMOFile(handles[1], vInfo.Offset, vInfo.Length)
	case fdio.ProtocolDevice:
		return fdio.NewRIO(handles)
	case fdio.ProtocolSocket:
		handles[0].Close()
		return NewSocket(handles[1])
	default:
		println("Unknown fdio protocol, ", info.Tag)
		// In the error case, the server may have given us handles -- close them
		closeAll(handles)
		return nil, zx.Error{Status: zx.ErrNotSupported, Text: "RemoteZXIO"}
	}
}

func OpenHandle(rio *zx.Channel, path string, flags uint32, mode uint32) (fdio.FDIO, error) {
	c, ro, err := getObject(rio, OpOpen, path, flags, mode)
	if err != nil {
		return nil, err
	}
	return createFromHandles(c.Handle, ro.Info)
}

func CloneHandle(rio *zx.Channel) ([]zx.Handle, error) {
	c, _, err := getObject(rio, OpClone, "", 0, 0)
	if err != nil {
		return nil, err
	}
	return []zx.Handle{c.Handle}, nil
}

const handleSize = uint32(unsafe.Sizeof(zx.Handle(0)))

// TODO(smklein): Remove; this function is a subset of "Ioctl".
func (r *RemoteZXIO) IoctlSetHandle(op uint32, in zx.Handle) error {
	if fdio.IoctlKind(op) != fdio.IoctlKindSetHandle {
		return zx.Error{Status: zx.ErrInvalidArgs, Text: "RemoteZXIO"}
	}
	var msg Msg
	msg.SetOp(fdio.OpIoctlOneHandle)
	msg.Handle[0] = in
	msg.Hcount = 1
	msg.Datalen = handleSize
	msg.SetIoctlOp(op)

	if _, err := r.txn(&msg); err != nil {
		return err
	}
	return nil
}

func (r *RemoteZXIO) Ioctl(op uint32, in, out []byte) ([]zx.Handle, error) {
	var msg Msg
	if len(in) > fdio.IoctlMaxInput {
		return nil, zx.Error{Status: zx.ErrInvalidArgs, Text: "RemoteZXIO"}
	}

	if fdio.IoctlKind(op) != fdio.IoctlKindDefault {
		return nil, zx.Error{Status: zx.ErrNotSupported, Text: "RemoteZXIO"}
	}

	msg.SetOp(OpIoctl)
	msg.Datalen = uint32(len(in))
	msg.Arg = int32(len(out))
	msg.SetIoctlOp(op)
	copy(msg.Data[:], in)

	_, err := r.txn(&msg)
	if err != nil {
		return nil, err
	}

	copy(out, msg.Data[:msg.Datalen])
	return nil, nil
}

func (r *RemoteZXIO) Misc(op uint32, off int64, in, out []byte, handles []zx.Handle) (n int, err error) {
	if len(in) > MessageChunkSize || len(out) > MessageChunkSize {
		return 0, zx.Error{Status: zx.ErrInvalidArgs, Text: "RemoteZXIO"}
	}

	var msg Msg
	msg.SetOp(op)
	msg.Arg = int32(len(out))
	msg.Datalen = uint32(len(in))
	msg.SetOff(off)
	copy(msg.Data[:], in)

	if len(handles) > 0 {
		copy(msg.Handle[:], handles)
		msg.Hcount = uint32(len(handles))
	}
	if _, err = r.txn(&msg); err != nil {
		return 0, err
	}
	msg.DiscardHandles()

	if int(msg.Datalen) > len(out) {
		return 0, zx.Error{Status: zx.ErrIO, Text: "RemoteZXIO"}
	}
	n = copy(out, msg.Data[:msg.Datalen])

	if op == OpListen {
		r.flags |= SocketFlagsDidListen
	}

	return n, nil
}

func Stat(f fdio.FDIO) (attr fdio.Vnattr, err error) {
	b := (*[unsafe.Sizeof(attr)]byte)(unsafe.Pointer(&attr))
	if _, err := f.Misc(OpStat, 0, nil, (*b)[:], nil); err != nil {
		return fdio.Vnattr{}, err
	}
	return attr, nil
}

func UnlinkAt(dir fdio.FDIO, name string) error {
	_, err := dir.Misc(OpUnlink, 0, []byte(name), nil, nil)
	if err != nil {
		return err
	}
	return nil
}
