// Copyright 2020 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build !fuchsia

// This file provides fakes of functionality involving syscalls for host tests.

package fidl

type zxHandle uint32
type zxHandleOp uint32
type zxObjectType uint32
type zxRights uint32
type zxStatus int32
type zxSignals uint32

func zxHandleClose(h *zxHandle) error {
	panic("handle close not implemented")
}
func zxHandleReplace(h zxHandle, rights zxRights) (zxHandle, error) {
	panic("handle replace not implemented")
}

const zxHandleInvalid = zxHandle(0)

type zxHandleInfo struct {
	Handle zxHandle
	Type   zxObjectType
	Rights zxRights
	Unused uint32
}

type zxHandleDisposition struct {
	Operation zxHandleOp
	Handle    zxHandle
	Type      zxObjectType
	Rights    zxRights
	Result    zxStatus
}

const (
	zxHandleOpMove = iota
	zxHandleOpDuplicate
)

const zxErrOk = 0

type zxChannel zxHandle

func newZxChannel(flags uint32) (zxChannel, zxChannel, error) {
	panic("new channel not implemented")
}
func zxChannelClose(c *zxChannel) error {
	panic("channel close not implemented")
}
func zxChannelReadEtc(c *zxChannel, b []byte, hi []zxHandleInfo, flags uint32) (uint32, uint32, error) {
	panic("channel read etc not implemented")
}
func zxChannelWriteEtc(c *zxChannel, b []byte, hd []zxHandleDisposition, flags uint32) error {
	panic("channel write etc not implemented")
}

const zxChannelMaxMessageBytes = 65536
const zxChannelMaxMessageHandles = 64

type zxLog zxHandle
type zxPort zxHandle
type zxVMO zxHandle
type zxEvent zxHandle
type zxSocket zxHandle
type zxVMAR zxHandle

const (
	zxObjectTypeNone = zxObjectType(iota)
	zxObjectTypeChannel
)

const (
	_ =  zxRights(1 << iota)
	zxRightTransfer
	zxRightWait
	zxRightInspect
	zxRightWrite
	zxRightRead
	zxRightSignal
	zxRightSignalPeer
	zxRightSameRights
)

func zxRightsSubtract(a, b zxRights) zxRights {
	if a == zxRightSameRights || b == zxRightSameRights {
		panic("subtraction doesn't make sense for zx.RightSameRights")
	}
	return a &^ b
}
func zxRightsStrictSupersetOf(a, b zxRights) bool {
	return zxRightsSubtract(a, b) != 0 && zxRightsSubtract(b, a) == 0
}
func zxRightsSupersetOf(a, b zxRights) bool {
	return zxRightsStrictSupersetOf(a, b) || a == b
}

const (
	zxSignalChannelWritable = (1 << iota)
	zxSignalChannelReadable
	zxSignalChannelPeerClosed
)

func zxwaitWithRetry(fn func() error, handle zxHandle, ready, closed zxSignals) error {
	panic("zxwait with retry not implemented")
}
