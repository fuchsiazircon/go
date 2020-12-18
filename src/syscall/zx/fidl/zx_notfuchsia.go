// Copyright 2020 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build !fuchsia

package fidl

import "syscall/zx"

// Return nil rather than panicking so that tests can use fake handles on non-fuchsia.
// Tests on non-fuchsia end up calling this because unmarshalers for strict types close
// handles when they receive unknown data with handles.  All handles passed to
// this method are rendered invalid, so future test assertions can check whether
// or not they have been "closed."
func handleClose(handle *zx.Handle) error {
	*handle = 0
	return nil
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
