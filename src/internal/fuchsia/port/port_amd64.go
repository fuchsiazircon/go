// Copyright 2019 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// +build fuchsia,amd64

package port

type PacketGuestMem struct {
	Key                uint64
	Type               uint32
	Status             Status
	InsnLen            uint8
	InsnBuf            [15]uint8
	DefaultOperandSize uint8
	reserved           [7]uint8
}
