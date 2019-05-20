// Copyright 2019 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// +build fuchsia,arm64

package port

import "unsafe"

type PacketGuestMem struct {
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
	mempkt := (*guestMemPacket)(unsafe.Pointer(p.Data))

	return &GuestMemPacket{
		Header: PacketHeader{
			Key:    p.pkt.Key,
			Type:   p.pkt.Type,
			Status: p.pkt.Status,
		},
		Addr:       uintptr(mempkt.Addr),
		AccessSize: mempkt.Access_size,
		SignExtend: mempkt.Sign_extend,
		XT:         mempkt.Xt,
		Read:       mempkt.Read,
		Data:       mempkt.Data,
	}
}
