// Copyright 2019 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// +build fuchsia,arm64

package port

import "unsafe"

/*
#include <zircon/syscalls/port.h>
*/
import "C"

type GuestMemPacket struct {
	Header     PacketHeader
	Addr       uintptr
	AccessSize uint8
	SignExtend bool
	XT         uint8
	Read       bool
	Data       uint64
}

// AsGuestMemPacket copies a Packet to a GuestMemPacket type. If the packet is not of type
// PacketTypeGuestMem, nil is returned.
func (p *Packet) AsGuestMemPacket() *GuestMemPacket {
	if p.Type() != PacketTypeGuestMem {
		return nil
	}

	type guestMemPacket C.zx_packet_guest_mem_t
	mempkt := (*guestMemPacket)(unsafe.Pointer(&p.pkt.anon0[0]))

	return &GuestMemPacket{
		Header: PacketHeader{
			Key:    uint64(p.pkt.key),
			Type:   PacketType(p.pkt._type),
			Status: int32(p.pkt.status),
		},
		Addr:       uintptr(mempkt.Addr),
		AccessSize: uint8(mempkt.access_size),
		SignExtend: bool(mempkt.sign_extend),
		XT:         uint8(mempkt.xt),
		Read:       bool(mempkt.read),
		Data:       uint64(mempkt.data),
	}
}
