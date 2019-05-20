// Copyright 2019 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// +build fuchsia,arm64

package port

type PacketGuestMem struct {
	Key        uint64
	Type       uint32
	Status     Status
	Addr       uintptr
	AccessSize uint8
	SignExtend bool
	XT         uint8
	Read       bool
	Data       uint64
	reserved   uint64
}
