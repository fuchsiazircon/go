// Copyright 2016 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package fdio

import (
	"unsafe"

	"syscall/zx"
)

const (
	// MessageChunkSize is the largest size of 'data' in an RIO message
	MessageChunkSize = 8192

	// MessageSizeMax is the largest size of an FDIO message
	MessageSizeMax = uint32(unsafe.Sizeof(Msg{}))

	// MessageHeaderSize is the size of a RIO message without 'data'
	MessageHeaderSize = uint32(unsafe.Sizeof(MsgHeader{}))

	// MessageMaxHandles is the maximum number of handles used by open/clone/create
	MessageMaxHandles = 3
)

const (
	OpFlagOneHandle = uint32(0x100 + iota)
	OpFlagTwoHandles
	OpFlagThreeHandles
)

// Values for op. Each one will signify a request for a different operation.
const (
	OpStatus = uint32(iota)
	OpClose
	OpClone = uint32(iota) | OpFlagOneHandle
	OpOpen  = uint32(iota) | OpFlagOneHandle
	OpMisc  = uint32(iota)
	OpRead
	OpWrite
	OpSeek
	OpStat
	OpReaddir
	OpIoctl
	OpUnlink
	OpReadAt
	OpWriteAt
	OpTruncate
	OpRename  = uint32(iota) | OpFlagOneHandle
	OpConnect = uint32(iota)
	OpBind
	OpListen
	OpGetSockname
	OpGetPeerName
	OpGetSockOpt
	OpSetSockOpt
	OpGetAddrInfo
	OpSetAttr
	OpSync
	OpLink = uint32(iota) | OpFlagOneHandle
	OpMmap = uint32(iota)
	OpFcntl
	OpQuery
	OpNumOps  = uint32(iota) // The total number of operations
	OpEpitaph = uint32(0x80000001)
)

// Top 4 bits of open flags are reserved for the protocol
const (
	OpOpenFlagProtocolMask = uint32(0xf0000000)
	OpOpenFlagPipeline     = uint32(0x80000000)
)

const (
	OpOpenFlagReadable = 1
	OpOpenFlagWritable = 2
	OpOpenFlagRDWR     = OpOpenFlagReadable | OpOpenFlagWritable
)

// Ops which correspond to a previously listed operation, but have a different number of handles
const (
	OpIoctlOneHandle = OpIoctl | OpFlagOneHandle
)

const (
	OpFcntlCmdGetFL = uint32(iota + 3)
	OpFcntlCmdSetFL
)

const (
	RioEpitaphSize = uint32(unsafe.Sizeof(RioEpitaph{}))
)

type FidlMsgHeader struct {
	Txid      uint32 // FIDL2 message header
	reserved0 uint32
	flags     uint32
	op        uint32
}

type RioEpitaph struct {
	FidlMsgHeader
	status zx.Status
}

// Helper to write back a RIO object. Consumes h.
func (e *RioEpitaph) Write(c *zx.Channel, status zx.Status) {
	e.op = OpEpitaph
	e.status = status
	// Prepare the raw data
	data := (*[RioEpitaphSize]byte)(unsafe.Pointer(e))
	c.Write(data[:], nil, 0)
	c.Close()
}

// Consumes h.
func (e *RioEpitaph) Read(c *zx.Channel) error {
	defer c.Close()
	data := (*[RioEpitaphSize]byte)(unsafe.Pointer(e))
	bytes, _, err := c.Read(data[:], nil, 0)
	if err != nil {
		return err
	} else if bytes < RioEpitaphSize || e.op != OpEpitaph {
		return zx.Error{zx.ErrIO, "RioEpitaph.read"}
	}
	return zx.Error{e.status, "Epitaph Status"}
}

type MsgHeader struct {
	FidlMsgHeader
	Datalen   uint32
	Arg       int32
	arg2      int64
	reserved1 int32
	Hcount    uint32
	Handle    [MessageMaxHandles + 1]zx.Handle // 3 handles + reply pipe
}

// Msg is the message sent in the Remote IO protocol
type Msg struct {
	MsgHeader
	Data [MessageChunkSize]uint8
}

func (m *Msg) CallMsg(c *zx.Channel) (numBytes, numHandles uint32, callStatus zx.Status, err error) {
	wData := (*[MessageSizeMax]byte)(unsafe.Pointer(m))[:MessageHeaderSize+m.Datalen]
	var wHandles []zx.Handle
	if m.Hcount > 0 {
		wHandles = m.Handle[:m.Hcount]
	}
	rData := (*[MessageSizeMax]byte)(unsafe.Pointer(m))[:]
	rHandles := m.Handle[:]
	numBytes, numHandles, callStatus, err = c.Call(0, zx.TimensecInfinite, wData, wHandles, rData, rHandles)
	m.Hcount = numHandles
	return
}

// ReadMsg reads a message from a handle
func (m *Msg) ReadMsg(c *zx.Channel) (numBytes, numHandles uint32, err error) {
	msgBytes := (*[MessageSizeMax]byte)(unsafe.Pointer(m))
	numBytes, numHandles, err = c.Read(msgBytes[:], m.Handle[:], 0)
	m.Hcount = numHandles
	return
}

// WriteMsg writes a message to a handle
func (m *Msg) WriteMsg(c *zx.Channel) error {
	msgBytes := (*[MessageSizeMax]byte)(unsafe.Pointer(m))
	data := msgBytes[:MessageHeaderSize+m.Datalen]
	var handles []zx.Handle
	if m.Hcount > 0 {
		handles = m.Handle[:m.Hcount]
	}
	return c.Write(data, handles, 0)
}

func (m *Msg) Op() uint32 {
	return m.op & 0x3FFF
}
func (m *Msg) SetOp(v uint32) {
	m.op = (v & 0x3FFF)
}
func (m *Msg) OpHandleCount() uint32 {
	return (m.op >> 8) & 3
}
func (m *Msg) Off() int64 {
	return m.arg2
}
func (m *Msg) SetOff(v int64) {
	m.arg2 = v
}
func (m *Msg) Mode() uint32 {
	return uint32(m.arg2)
}
func (m *Msg) SetMode(v uint32) {
	m.arg2 = int64(v)
}
func (m *Msg) Protocol() Protocol {
	return Protocol(m.arg2)
}
func (m *Msg) SetProtocol(p Protocol) {
	m.arg2 = int64(p)
}
func (m *Msg) IoctlOp() uint32 {
	return uint32(m.arg2)
}
func (m *Msg) SetIoctlOp(v uint32) {
	m.arg2 = int64(v)
}

func (m *Msg) FcntlFlags() uint32 {
	return uint32(m.arg2)
}

func (m *Msg) SetFcntlFlags(v uint32) {
	m.arg2 = int64(v)
}

func (m *Msg) IsValid() bool {
	if m.Datalen > MessageChunkSize || m.Hcount > MessageMaxHandles {
		return false
	}
	return true
}

func (m *Msg) IsValidIncoming(size uint32) bool {
	if (size < MessageHeaderSize) || m.Datalen != (size-MessageHeaderSize) {
		return false
	}
	return m.IsValid()
}

// DiscardHandles throws away any handles that might exist within the message
func (m *Msg) DiscardHandles() {
	for i := uint32(0); i < m.Hcount; i++ {
		m.Handle[i].Close()
	}
	m.Hcount = 0
}
