// Copyright 2019 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// +build fuchsia

// The port package provides a Go wrapper around Zircon ports. Zircon ports are
// a construct and set of APIs that allow for event-based / reactive
// programming on kernel objects.
//
// Background information on Zircon ports and packets can be found in several
// documents:
//
//  * zx_port_wait: https://fuchsia.googlesource.com/zircon/+/HEAD/docs/syscalls/port_wait.md
//  * zx_port_queue: https://fuchsia.googlesource.com/zircon/+/HEAD/docs/syscalls/port_queue.md
//  * zx_object_wait_async: https://fuchsia.googlesource.com/zircon/+/HEAD/docs/syscalls/object_wait_async.md
//  * Zircon signals: https://fuchsia.googlesource.com/zircon/+/HEAD/docs/signals.md
//  * zx_task_bind_exception_port: https://fuchsia.googlesource.com/zircon/+/HEAD/docs/syscalls/task_bind_exception_port.md
//  * Zircon exceptions: https://fuchsia.googlesource.com/zircon/+/HEAD/docs/exceptions.md
//  * zx_guest_set_trap: https://fuchsia.googlesource.com/zircon/+/HEAD/docs/syscalls/guest_set_trap.md
//  * zx_interrupt_bind: https://fuchsia.googlesource.com/zircon/+/HEAD/docs/syscalls/interrupt_bind.md
package port

import (
	"unsafe"
)

/*
#include <string.h>

#include <zircon/syscalls/port.h>

uint64_t
guest_vcpu_interrupt_mask(void *pun)
{
	zx_packet_guest_vcpu_t *p = pun;
	return p->interrupt.mask;
}

uint8_t
guest_vcpu_interrupt_vector(void *pun)
{
	zx_packet_guest_vcpu_t *p = pun;
	return p->interrupt.vector;
}

uint64_t
guest_vcpu_startup_id(void *pun)
{
	zx_packet_guest_vcpu_t *p = pun;
	return p->startup.id;
}

uintptr_t
guest_vcpu_startup_entry(void *pun)
{
	zx_packet_guest_vcpu_t *p = pun;
	return p->startup.entry;
}

void
copy_user_packet(zx_port_packet_t *pkt, uint64_t key, uint8_t *data)
{
	pkt->key = key;
	pkt->type = ZX_PKT_TYPE_USER;
	pkt->status = ZX_OK;
	memcpy(pkt->user.c8, data, sizeof(pkt->user.c8));
}
*/
import "C"

//go:linkname portQueue runtime.vdsoCall_zx_port_queue
func portQueue(handle uint32, packet unsafe.Pointer) int32

//go:linkname portWait runtime.vdsoCall_zx_port_wait
func portWait(handle uint32, deadline int64, packet unsafe.Pointer) int32

//go:linkname portCreate runtime.vdsoCall_zx_port_create
func portCreate(options uint32, out unsafe.Pointer) int32

//go:linkname portCancel runtime.vdsoCall_zx_port_cancel
func portCancel(handle uint32, source uint32, key uint64) int32

//go:linkname objectWaitAsync runtime.vdsoCall_zx_object_wait_async
func objectWaitAsync(handle uint32, port uint32, key uint64, signals, options uint32) int32

// Options represents options associated with a port. These options may be
// inclusive, or mutually exclusive, depending on the specific option(s).
type Options uint32

const (
	OptionNone            Options = 0                           // None represents no specific options for the port creation.
	OptionBindToInterrupt         = C.ZX_PORT_BIND_TO_INTERRUPT // BindToInterrupt is an option that allows the port to be bound to an interrupt.
)

// A Port is a Zircon handle over which events can be asynchronously enqueued
// and delivered.
type Port uint32

// New creates a new Port provided the specified options. When successful, it
// returns zx.ErrOk and a handle corresponding to the newly created port. On
// failure, the handle will be zx.HandleInvalid and the status will contain
// more information on the specific error encountered.
func New(options Options) (int32, Port) {
	var p Port
	status := portCreate(uint32(options), unsafe.Pointer(&p))
	return status, p
}

// Wait blocks until either an event is generated on the port, or the supplied
// deadline expires. It returns a packet, or a Zircon status if the call
// resulted in a deadline expiration or an error.
func (p Port) Wait(deadline int64) (int32, *Packet) {
	var pkt Packet
	status := portWait(uint32(p), deadline, unsafe.Pointer(&pkt))
	return status, &pkt
}

// Add associates a handle and key tuple to the port, with interest in the signals
// matching the signal mask. The status of the call is returned.
func (p Port) Add(h uint32, key uint64, signals uint32) int32 {
	options := uint32(0) // TODO(dhobsd): C.ZX_WAIT_ASYNC_ONCE; currently this value is required.
	return objectWaitAsync(h, uint32(p), key, signals, options)
}

// Cancel disassociates a handle and key tuple from the port. Any queued events
// that are not yet delivered are also removed from the port queue. The status
// of the operation is returned.
func (p Port) Cancel(h uint32, key uint64) int32 {
	return portCancel(uint32(p), h, key)
}

// Packet is an opaque type that is guaranteed to be able to store a
// zx_port_packet. It represents an event to be delivered over, or received
// from, a port handle.
type Packet struct {
	pkt C.zx_port_packet_t
}

// PacketType represents the range of underlying C packet types.
type PacketType uint32

const (
	PacketTypeUser        PacketType = C.ZX_PKT_TYPE_USER         // PacketTypeUser represents user-defined packets, for use with the (*Packet).Queue() method.
	PacketTypeSignalOne              = C.ZX_PKT_TYPE_SIGNAL_ONE   // PacketTypeSignalOne represents a signal which is delivered once.
	PacketTypeSignalRep              = C.ZX_PKT_TYPE_SIGNAL_REP   // PacketTypeSignalRep represents a repeating signal.
	PacketTypeGuestBell              = C.ZX_PKT_TYPE_GUEST_BELL   // PacketTypeGuestBell represents a guest bell event.
	PacketTypeGuestMem               = C.ZX_PKT_TYPE_GUEST_MEM    // PacketTypeGuestMem represents a guest memory event.
	PacketTypeGuestIO                = C.ZX_PKT_TYPE_GUEST_IO     // PacketTypeGuestIO represents a guest IO event.
	PacketTypeGuestVCPU              = C.ZX_PKT_TYPE_GUEST_VCPU   // PacketTypeGuestVCPU represents a guest VCPU event.
	PacketTypeInterrupt              = C.ZX_PKT_TYPE_INTERRUPT    // PacketTypeGuestInterrupt represents a guest interrupt event.
	PacketTypeException              = 0x8                        // PacketTypeException represents an exceptional event; cannot be compared directly. Use the (*Packet).Type() and (*Packet).Exception() methods instead.
	PacketTypePageRequest            = C.ZX_PKT_TYPE_PAGE_REQUEST // PacketTypePageRequest represents a page request event.
)

// String implements fmt.Stringer for PacketType.
func (p PacketType) String() string {
	switch p & 0xff {
	case PacketTypeUser:
		return "UserPacket"
	case PacketTypeSignalOne:
		return "SignalOnePacket"
	case PacketTypeSignalRep:
		return "SignalRepPacket"
	case PacketTypeGuestBell:
		return "GuestBellPacket"
	case PacketTypeGuestMem:
		return "GuestMemPacket"
	case PacketTypeGuestIO:
		return "GuestIOPacket"
	case PacketTypeGuestVCPU:
		return "GuestVCPUPacket"
	case PacketTypeInterrupt:
		return "InterruptPacket"
	case PacketTypeException:
		return "ExceptionPacket"
	case PacketTypePageRequest:
		return "PageRequestPacket"
	}
	return "unknown PacketType"
}

// Type returns a PacketType that represents the type of the event. For
// PacketTypeException events, use the (*Packet).Exception() method to
// determine the exception type.
func (p *Packet) Type() PacketType {
	return PacketType(PacketType(p.pkt._type) & 0xff)
}

// Key returns the key associated with the packet.
func (p *Packet) Key() uint64 {
	return uint64(p.pkt.key)
}

// PacketHeader contains information common to all port packets.
type PacketHeader struct {
	Key    uint64     // Key is a 64 bit unsigned integer value that describes the resource on which the event occurred.
	Type   PacketType // Type stores the PacketType for this packet. This field can only meaningfully be set on UserPacket-typed packets.
	Status int32      // Status represents the status of the enqueued event. For kernel-delivered packets, this will always be zx.ErrOk.
}

// UserPacket represents a packet managed by the user. It is the only packet
// type that may be enqueued onto a port outside the kernel.
type UserPacket struct {
	Header PacketHeader // Header stores the key, type, and status for this packet.
	Data   [32]uint8    // Data is a 32-byte field for storing arbitrary data to be delivered with the event.
}

// AsUserPacket copies a packet received from (*Packet).Wait() to a UserPacket
// type. It returns nil when the packet is not a PacketTypeUser packet.
func (p *Packet) AsUserPacket() *UserPacket {
	if p.Type() != PacketTypeUser {
		return nil
	}

	return &UserPacket{
		Header: PacketHeader{
			Key:    uint64(p.pkt.key),
			Type:   PacketType(p.pkt._type),
			Status: int32(p.pkt.status),
		},
		Data: p.pkt.anon0,
	}
}

// Queue enqueues the UserPacket onto the supplied port. This will always use
// PacketTypeUser for the packet header's type and zx.ErrOk for the status. The
// resulting status of the operation is returned.
func (up *UserPacket) Queue(port Port) int32 {
	var pkt C.zx_port_packet_t
	C.copy_user_packet(&pkt, C.ulong(up.Header.Key), (*C.uchar)(&up.Data[0]))
	return portQueue(uint32(port), unsafe.Pointer(&pkt))
}

// SignalPacket represents a packet of type PacketTypeSignalOne or
// PacketTypeSignalRep. Signal packets are delivered as the result of a
// condition on zx_object_wait_async becoming true.
type SignalPacket struct {
	Header   PacketHeader // Header stores the key, type, and status for this packet.
	Trigger  uint32       // Trigger is a bitmap of conditions that would cause the packet to be generated.
	Observed uint32       // Observed is a bitmap of conditions that caused the packet to be generated.
	Count    uint64       // Count represents the number of pending operations for the object the packet is associated with.
}

// AsSignalPacket copies a packet to a SignalPacket type. It returns nil when
// the packet is not either a PacketTypeSignalOne or PacketTypeSignalRep packet.
func (p *Packet) AsSignalPacket() *SignalPacket {
	if p.Type() != PacketTypeSignalOne && p.Type() != PacketTypeSignalRep {
		return nil
	}

	type signalPacket C.zx_packet_signal_t
	sigpkt := (*signalPacket)(unsafe.Pointer(&p.pkt.anon0[0]))

	return &SignalPacket{
		Header: PacketHeader{
			Key:    uint64(p.pkt.key),
			Type:   PacketType(p.pkt._type),
			Status: int32(p.pkt.status),
		},
		Trigger:  uint32(sigpkt.trigger),
		Observed: uint32(sigpkt.observed),
		Count:    uint64(sigpkt.count),
	}
}

// ExceptionPacket represents an exceptional condition that is sent over the
// exception port of a Zircon object. These packets are delivered as a result
// of binding to an object's exception port using the
// zx_task_bind_exception_port syscall.
type ExceptionPacket struct {
	Header PacketHeader // Header stores the key, type, and status for this packet.
	PID    uint64       // PID represents the process ID for which this exception was generated.
	TID    uint64       // TID represents the thread ID for which this exception was generated.
}

// Exception returns the exception value for packets for which (*Packet).Type()
// returns PacketTypeException. This function will return 0 for any packet that
// is not of this type.
func (p *Packet) Exception() uint32 {
	return (uint32(p.pkt._type) & uint32(0xff00)) >> 8
}

// AsExceptionPacket copies a packet to an ExceptionPacket type. It returns nil
// when the packet is not an Exception packet.
func (p *Packet) AsExceptionPacket() *ExceptionPacket {
	if p.Type() != PacketTypeException {
		return nil
	}

	type exceptionPacket C.zx_packet_exception_t
	epkt := (*exceptionPacket)(unsafe.Pointer(&p.pkt.anon0[0]))

	return &ExceptionPacket{
		Header: PacketHeader{
			Key:    uint64(p.pkt.key),
			Type:   PacketType(p.pkt._type),
			Status: int32(p.pkt.status),
		},
		PID: uint64(epkt.pid),
		TID: uint64(epkt.tid),
	}
}

// A GuestBellPacket is delivered due to a memory access trap that occurs
// within a guest. Registration for these events is achieved through calling
// zx_guest_set_trap.
type GuestBellPacket struct {
	Header PacketHeader // Header stores the key, type, and status for this packet.
	Addr   uintptr      // Addr represents the address that was accessed to generate the event.
}

// AsGuestBellPacket copies a packet to a GuestBellPacket type. It returns nil
// when a packet is not of type PacketTypeGuestBell.
func (p *Packet) AsGuestBellPacket() *GuestBellPacket {
	if p.Type() != PacketTypeGuestBell {
		return nil
	}

	type guestBellPacket C.zx_packet_guest_bell_t
	bpkt := (*guestBellPacket)(unsafe.Pointer(&p.pkt.anon0[0]))

	return &GuestBellPacket{
		Header: PacketHeader{
			Key:    uint64(p.pkt.key),
			Type:   PacketType(p.pkt._type),
			Status: int32(p.pkt.status),
		},
		Addr: uintptr(bpkt.addr),
	}
}

// A GuestIOPacket is delivered when an I/O trap occurs within a guest.
// Registration for these events is achieved through calling
// zx_guest_set_trap.
type GuestIOPacket struct {
	Header     PacketHeader // Header stores the key, type, and status for this packet.
	Port       uint16       // Port represents the I/O port associated with the access.
	AccessSize uint8        // AccessSzie represents the size of the access.
	Input      bool         // Input represents whether this was an input or output access.
	Data       [4]uint8     // Data stores 4 bytes of data (which may encode 8-, 16-, or 32-bit unsigned integer values).
}

// AsGuestIOPacket copies a packet into a GuestIOPacket type. It returns nil
// when a packet is not of type PacketTypeGuestIO.
func (p *Packet) AsGuestIOPacket() *GuestIOPacket {
	if p.Type() != PacketTypeGuestIO {
		return nil
	}

	type guestIOPacket C.zx_packet_guest_io_t
	iopkt := (*guestIOPacket)(unsafe.Pointer(&p.pkt.anon0[0]))

	return &GuestIOPacket{
		Header: PacketHeader{
			Key:    uint64(p.pkt.key),
			Type:   PacketType(p.pkt._type),
			Status: int32(p.pkt.status),
		},
		Port:       uint16(iopkt.port),
		AccessSize: uint8(iopkt.access_size),
		Input:      bool(iopkt.input),
		Data:       iopkt.anon0,
	}
}

// GuestVCPUType represents the type of guest VCPU event for PacketTypeGuestVCPU events.
type GuestVCPUType uint8

const (
	GuestVCPUInterrupt GuestVCPUType = C.ZX_PKT_GUEST_VCPU_INTERRUPT // A GuestVCPUInterrupt type represents an interrupt for the guest.
	GuestVCPUStartup                 = C.ZX_PKT_GUEST_VCPU_STARTUP   // A GuestVCPUStartup event represents a request to start a new VCPU for the guest.
)

// String implements fmt.Stringer for GuestVCPUType.
func (t GuestVCPUType) String() string {
	switch t {
	case GuestVCPUInterrupt:
		return "GuestVCPUInterrupt"
	case GuestVCPUStartup:
		return "GuestVCPUStartup"
	}
	return "unknown GuestVCPUType"
}

// GuestVCPUType returns a GuestVCPUType that can be used to differentiate
// between different kinds of PacketTypeGuestVCPU packets. The output of this
// function is not defined for packets that are not of this type.
func (p *Packet) GuestVCPUType() GuestVCPUType {
	type vcpuPacket C.zx_packet_guest_vcpu_t
	pkt := (*vcpuPacket)(unsafe.Pointer(&p.pkt.anon0[0]))
	return GuestVCPUType(pkt._type)
}

// A GuestVCPUInterruptPacket is delivered when an interrupt occurs on a guest
// VCPU. Registration for these events is achieved through calling
// zx_guest_set_trap.
type GuestVCPUInterruptPacket struct {
	Header PacketHeader // Header stores the key, type, and status for this packet.
	Mask   uint64       // Mask represents interrupt mask.
	Vector uint8        // Vector represents the interrupt vector that was raised.
	Type   uint8        // Type will always be GuestVCPUInterrupt.
}

// AsGuestVCPUInterruptPacket copies a packet to a GuestVCPUInterruptPacket
// type. If the packet is not of type PacketTypeGuestVCPU and the
// GuestVCPUInterrupt type, nil is returned.
func (p *Packet) AsGuestVCPUInterruptPacket() *GuestVCPUInterruptPacket {
	if p.Type() != PacketTypeGuestVCPU && p.GuestVCPUType() != GuestVCPUInterrupt {
		return nil
	}

	return &GuestVCPUInterruptPacket{
		Header: PacketHeader{
			Key:    uint64(p.pkt.key),
			Type:   PacketType(p.pkt._type),
			Status: int32(p.pkt.status),
		},
		Mask:   uint64(C.guest_vcpu_interrupt_mask(unsafe.Pointer(&p.pkt.anon0[0]))),
		Vector: uint8(C.guest_vcpu_interrupt_vector(unsafe.Pointer(&p.pkt.anon0[0]))),
	}
}

// A GuestVCPUStartupPacket is delivered when a guest requests to spin up a
// new VCPU. Registration for these events is achieved through calling
// zx_guest_set_trap.
type GuestVCPUStartupPacket struct {
	Header PacketHeader // Header stores the key, type, and status for this packet.
	ID     uint64       // TODO(dhobsd): ID represents the ID of the new VCPU.
	Entry  uintptr      // Entry is the address at which the VCPU should begin execution.
	Type   uint8        // Type will always be GuestVCPUStartup.
}

// AsGuestVCPUStartupPacket copies a packet to a GuestVCPUStartupPacket type.
// If the packet is not of type PacketTypeGuestVCPU and the GuestVCPUStartup
// type, nil is returned.
func (p *Packet) AsGuestVCPUStartupPacket() *GuestVCPUStartupPacket {
	if p.Type() != PacketTypeGuestVCPU && p.GuestVCPUType() != GuestVCPUStartup {
		return nil
	}

	return &GuestVCPUStartupPacket{
		Header: PacketHeader{
			Key:    uint64(p.pkt.key),
			Type:   PacketType(p.pkt._type),
			Status: int32(p.pkt.status),
		},
		ID:    uint64(C.guest_vcpu_startup_id(unsafe.Pointer(&p.pkt.anon0[0]))),
		Entry: uintptr(C.guest_vcpu_startup_entry(unsafe.Pointer(&p.pkt.anon0[0]))),
	}
}

// An InterruptPacket is delivered when an interrupt is delivered to an object.
// Registration for these events is achieved through calling zx_interrupt_bind.
type InterruptPacket struct {
	Header    PacketHeader // Header stores the key, type, and status for this packet.
	Timestamp int64        // Timestamp represents the time at which the interrupt occurred.
}

// AsInterruptPacket copies a packet to an InterruptPacket type. If the packet
// is not of type PacketTypeInterrupt, nil is returned.
func (p *Packet) AsInterruptPacket() *InterruptPacket {
	if p.Type() != PacketTypeInterrupt {
		return nil
	}

	type interruptPacket C.zx_packet_interrupt_t
	ipkt := (*interruptPacket)(unsafe.Pointer(&p.pkt.anon0[0]))

	return &InterruptPacket{
		Header: PacketHeader{
			Key:    uint64(p.pkt.key),
			Type:   PacketType(p.pkt._type),
			Status: int32(p.pkt.status),
		},
		Timestamp: int64(ipkt.timestamp),
	}
}

// TODO(dhobsd): PageRequestPacket is undocumented.
type PageRequestPacket struct {
	Header  PacketHeader // Header stores the key, type, and status for this packet.
	Command uint16       // TODO(dhobsd): Command is undocumented.
	Flags   uint16       // TODO(dhobsd): Flags is undocumented.
	Offset  uint64       // TODO(dhobsd): Offset is undocumented.
	Length  uint64       // TODO(dhobsd): Length is undocumented.
}

// AsPageRequestPacket copies a packet to a PageRequestPacket type. If the
// packet is not of type PacketTypePageRequest, nil is returned.
func (p *Packet) AsPageRequestPacket() *PageRequestPacket {
	if p.Type() != PacketTypePageRequest {
		return nil
	}

	type pagePacket C.zx_packet_page_request_t
	ppkt := (*pagePacket)(unsafe.Pointer(&p.pkt.anon0[0]))

	return &PageRequestPacket{
		Header: PacketHeader{
			Key:    uint64(p.pkt.key),
			Type:   PacketType(p.pkt._type),
			Status: int32(p.pkt.status),
		},
		Command: uint16(ppkt.command),
		Flags:   uint16(ppkt.flags),
		Offset:  uint64(ppkt.offset),
		Length:  uint64(ppkt.length),
	}
}
