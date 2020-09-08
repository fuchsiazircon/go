// Copyright 2020 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build !fuchsia

package fidl_test

import "syscall/zx"

const dummyHandle = zx.Handle(1)

func channelClose(*zx.Channel) error {
	return nil
}

func newChannel(uint32) (zx.Channel, zx.Channel, error) {
	return zx.Channel(dummyHandle), zx.Channel(dummyHandle), nil
}

func newEvent(uint32) (zx.Event, error) {
	return zx.Event(dummyHandle), nil
}

func isHandleValid(handle *zx.Handle) bool {
	return false
}
