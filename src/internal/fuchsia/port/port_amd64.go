// Copyright 2019 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// +build fuchsia,amd64

package port

import "unsafe"

// #include <zircon/syscalls/port.h>
import "C"

type GuestMemPacket struct {
	Header             PacketHeader
	Addr               uintptr
	InsnLen            uint8
	InsnBuf            [15]uint8
	DefaultOperandSize uint8
	reserved           [7]uint8
}

// AsGuestMemPacket copies a Packet to a GuestMemPacket type. If the packet is not of type
// PacketTypeGuestMem, nil is returned.
func (p *Packet) AsGuestMemPacket() *GuestMemPacket {
	if p.Type() != PacketTypeGuestMem {
		return nil
	}

	type guestMemPacket C.zx_packet_guest_mem_t
	mempkt := (*guestMemPacket)(unsafe.Pointer(p.Data))

	return &GuestMemPacket{
		Header: PacketHeader{
			Key:    p.pkt.Key,
			Type:   p.pkt.Type,
			Status: p.pkt.Status,
		},
		Addr:               uintptr(mempkt.Addr),
		InsnLen:            mempkt.Inst_len,
		InsnBuf:            mempkt.Inst_buf,
		DefaultOperandSize: mempkt.Default_operand_size,
	}
}
