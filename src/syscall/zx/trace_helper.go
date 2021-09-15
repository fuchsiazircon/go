// Copyright 2021 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build fuchsia
// +build fuchsia

package zx

import (
	_ "unsafe" // go:linkname
)

const KoidInvalid uint64 = 0

//go:linkname getThreadHandle runtime.getThreadHandle
func getThreadHandle() uintptr

//go:linkname getThreadKoid runtime.getThreadKoid
func getThreadKoid() uintptr

//go:linkname setThreadKoid runtime.setThreadKoid
func setThreadKoid(uintptr)

//go:nosplit
func GetCurrentThreadKoid() uint64 {
	koid := uint64(getThreadKoid())
	if koid == KoidInvalid {
		h := Handle(getThreadHandle())
		info, err := h.GetInfoHandleBasic()
		if err != nil {
			return KoidInvalid
		}
		koid = info.Koid
		setThreadKoid(uintptr(koid))
	}
	return koid
}
