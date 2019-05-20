// Copyright 2019 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// +build fuchsia,amd64

package port

import "unsafe"

/*
#include <string.h>

#include <zircon/syscalls/port.h>

void
copy_inst_buf(void *dst, zx_packet_guest_mem_t *src) {
	memcpy(dst, src->inst_buf, sizeof src->inst_buf);
}
*/
import "C"

type GuestMemPacket struct {
	Header             PacketHeader
	Addr               uintptr
	InsnLen            uint8
	InsnBuf            [15]uint8
	DefaultOperandSize uint8
}

// AsGuestMemPacket copies a Packet to a GuestMemPacket type. If the packet is not of type
// PacketTypeGuestMem, nil is returned.
func (p *Packet) AsGuestMemPacket() *GuestMemPacket {
	if p.Type() != PacketTypeGuestMem {
		return nil
	}

	type guestMemPacket C.zx_packet_guest_mem_t
	mempkt := (*guestMemPacket)(unsafe.Pointer(&p.pkt.anon0[0]))

	pkt := &GuestMemPacket{
		Header: PacketHeader{
			Key:    uint64(p.pkt.key),
			Type:   PacketType(p.pkt._type),
			Status: int32(p.pkt.status),
		},
		Addr:               uintptr(mempkt.addr),
		InsnLen:            uint8(mempkt.inst_len),
		DefaultOperandSize: uint8(mempkt.default_operand_size),
	}
	C.copy_inst_buf(unsafe.Pointer(&pkt.InsnBuf), (*C.zx_packet_guest_mem_t)(mempkt))
	return pkt
}
