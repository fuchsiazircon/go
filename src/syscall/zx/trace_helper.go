// Copyright 2021 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build fuchsia
// +build fuchsia

package zx

import (
	"runtime"
	_ "unsafe" // go:linkname
)

const KoidInvalid uint64 = 0

//go:linkname getThreadHandle runtime.getThreadHandle
func getThreadHandle() uintptr

//go:linkname getThreadKoid runtime.getThreadKoid
func getThreadKoid() uint64

//go:linkname setThreadKoid runtime.setThreadKoid
func setThreadKoid(uint64)

//go:nosplit
func GetCurrentThreadKoid() uint64 {
	koid := getThreadKoid()
	if koid == KoidInvalid {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		h := Handle(getThreadHandle())
		info, err := h.GetInfoHandleBasic()
		if err != nil {
			return KoidInvalid
		}
		koid = info.Koid
		setThreadKoid(koid)
	}
	return koid
}
