// Copyright 2021 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package zx_test

import (
	"syscall/zx"
	"testing"
	_ "unsafe"
)

//go:linkname getThreadHandle runtime.getThreadHandle
func getThreadHandle() uint64

func getCurrentThreadKoid() uint64 {
	h := zx.Handle(getThreadHandle())
	info, err := h.GetInfoHandleBasic()
	if err != nil {
		return 0
	}
	return info.Koid
}

func TestGetCurrentThreadKoid(t *testing.T) {
	if got, want := zx.GetCurrentThreadKoid(), getCurrentThreadKoid(); got != want {
		t.Errorf("zx.GetCurrentThreadKoid: got %d, want %d", got, want)
	}
}
