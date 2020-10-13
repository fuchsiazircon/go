// Copyright 2020 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package types

import "syscall/zx"

// UnknownData represents the raw bytes and handles of an unknown payload
type UnknownData struct {
	Bytes   []byte
	Handles []zx.HandleInfo
}
