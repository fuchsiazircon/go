// Copyright 2020 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build !fuchsia

// This file provides fakes of functionality involving syscalls for host tests.

package fidl

import "syscall/zx"

func handleClose(handle *zx.Handle) error {
	panic("handle close only supported on fuchsia")
}

func handleReplace(handle zx.Handle, rights zx.Rights) (zx.Handle, error) {
	panic("handle replace only supported on fuchsia")
}

func newChannel(flags uint32) (zx.Channel, zx.Channel, error) {
	panic("channel new only supported on fuchsia")
}

func channelClose(channel *zx.Channel) error {
	panic("channel close only supported on fuchsia")
}

func channelReadEtc(channel *zx.Channel, data []byte, handleInfos []zx.HandleInfo, flags uint32) (numBytes, numHandles uint32, _ error) {
	panic("channel read etc only supported on fuchsia")
}

func channelWriteEtc(channel *zx.Channel, data []byte, handleDispositions []zx.HandleDisposition, flags uint32) error {
	panic("channel write etc only supported on fuchsia")
}

func withRetry(fn func() error, handle zx.Handle, ready, closed zx.Signals) error {
	return fn()
}
