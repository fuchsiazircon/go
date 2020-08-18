// Copyright 2020 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This file provides implementations of functionality involving syscalls for
// fuchsia. This is needed because the syscalls don't work in host tests and
// are faked out.

package fidl

import (
	"syscall/zx"
	"syscall/zx/zxwait"
)

type zxObjectType = zx.ObjectType

type zxHandle = zx.Handle

var zxHandleClose = (*zx.Handle).Close
var zxHandleReplace = zx.Handle.Replace

const zxHandleInvalid = zx.HandleInvalid

type zxHandleInfo = zx.HandleInfo
type zxHandleDisposition = zx.zxHandleDisposition

const zxHandleOpMove = zx.HandleOpMove
const zxErrOk = zx.ErrOk

type zxChannel = zx.Channel

var newZxChannel = zx.NewChannel
var zxChannelClose = (*zx.Channel).Close
var zxChannelReadEtc = (*zx.Channel).ReadEtc
var zxChannelWriteEtc = (*zx.Channel).WriteEtc

const zxChannelMaxMessageBytes = zx.ChannelMaxMessageBytes
const zxChannelMaxMessageHandles = zx.ChannelMaxMessageHandles

type zxLog = zx.Log
type zxPort = zx.Port
type zxVMO = zx.VMO
type zxEvent = zx.Event
type zxSocket = zx.Socket
type zxVMAR = zx.VMAR

const zxObjectTypeNone = zx.ObjectTypeNone
const zxObjectTypeChannel = zx.ObjectTypeChannel

type zxRights = zx.Rights

const zxRightTransfer = zx.RightTransfer
const zxRightWait = zx.RightWait
const zxRightInspect = zx.RightInspect
const zxRightWrite = zx.RightWrite
const zxRightRead = zx.RightRead
const zxRightSignal = zx.RightSignal
const zxRightSignalPeer = zx.RightSignalPeer
const zxRightSameRights = zx.RightSameRights

const zxSignalChannelReadable = zx.SignalChannelReadable
const zxSignalChannelWritable = zx.SignalChannelWritable
const zxSignalChannelPeerClosed = zx.zxSignalChannelPeerClosed

var zxwaitWithRetry = zxwait.WithRetry
