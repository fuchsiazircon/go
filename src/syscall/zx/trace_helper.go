// Copyright 2021 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build fuchsia
// +build fuchsia

package zx

import (
	_ "unsafe" // go:linkname
)

//go:linkname getThreadHandle runtime.getThreadHandle
func getThreadHandle() uintptr

//go:nosplit
func GetThreadHandle() Handle {
	return Handle(getThreadHandle())
}
