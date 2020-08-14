// Copyright 2020 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build !fuchsia

// This file provides implementations of functionality involving syscalls for
// fuchsia. This is needed because the syscalls don't work in host tests and
// are faked out.

package fidl

import (
	"syscall/zx"
	"syscall/zx/zxwait"
)

func handleClose(handle zx.Handle) error {
	return handle.Close()
}

func handleReplace(handle zx.Handle, rights zx.Rights) (zx.Handle, error) {
	return handle.Replace(rights)
}

func channelNew(flags uint32) (zx.Channel, zx.Channel, error) {
	return zx.NewChannel(flags)
}

func channelClose(channel zx.Channel) error {
	return channel.Close()
}

func channelReadEtc(channel zx.Channel, data []byte, handleInfos []zx.HandleInfo, flags uint32) (numBytes, numHandles uint32, _ error) {
	return channel.ReadEtc(data, handleInfos, flags)
}

func channelWriteEtc(channel zx.Channel, data []byte, handleDispositions []zx.HandleDisposition, flags uint32) error {
	return channel.WriteEtc(data, handleDispositions, flags)
}

var withRetry = zxwait.WithRetry
