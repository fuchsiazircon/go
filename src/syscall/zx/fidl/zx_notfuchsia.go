// Copyright 2020 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build !fuchsia

package fidl

import "syscall/zx"

func handleClose(*zx.Handle) error {
	panic("handle close only supported on fuchsia")
}

func handleReplace(zx.Handle, zx.Rights) (zx.Handle, error) {
	panic("handle replace only supported on fuchsia")
}

func newChannel(uint32) (zx.Channel, zx.Channel, error) {
	panic("channel new only supported on fuchsia")
}

func channelClose(*zx.Channel) error {
	panic("channel close only supported on fuchsia")
}

func channelReadEtc(*zx.Channel, []byte, []zx.HandleInfo, uint32) (uint32, uint32, error) {
	panic("channel read etc only supported on fuchsia")
}

func channelWriteEtc(*zx.Channel, []byte, []zx.HandleDisposition, uint32) error {
	panic("channel write etc only supported on fuchsia")
}

func withRetry(fn func() error, _ zx.Handle, _, _ zx.Signals) error {
	return fn()
}
