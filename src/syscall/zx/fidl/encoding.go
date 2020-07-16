// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package fidl

import (
	"encoding/binary"
	"math"
	"reflect"
	"syscall/zx"
)

const (
	allocPresent uint64 = math.MaxUint64
	noAlloc             = 0
)

const (
	handlePresent uint32 = math.MaxUint32
	noHandle             = 0
)

var (
	// TODO(mknyszek): Add support here for process, thread, job, resource,
	// interrupt, eventpair, fifo, guest, and time once these are actually
	// supported in the Go runtime.
	handleType           reflect.Type = reflect.TypeOf(zx.Handle(0))
	channelType                       = reflect.TypeOf(zx.Channel(0))
	logType                           = reflect.TypeOf(zx.Log(0))
	portType                          = reflect.TypeOf(zx.Port(0))
	vmoType                           = reflect.TypeOf(zx.VMO(0))
	eventType                         = reflect.TypeOf(zx.Event(0))
	socketType                        = reflect.TypeOf(zx.Socket(0))
	vmarType                          = reflect.TypeOf(zx.VMAR(0))
	interfaceRequestType              = reflect.TypeOf(InterfaceRequest{})
	proxyType                         = reflect.TypeOf(ChannelProxy{})
)

// isHandleType returns true if the reflected type is a Fuchsia handle type.
func isHandleType(t reflect.Type) bool {
	switch t {
	case handleType:
		fallthrough
	case channelType:
		fallthrough
	case logType:
		fallthrough
	case portType:
		fallthrough
	case vmoType:
		fallthrough
	case eventType:
		fallthrough
	case socketType:
		fallthrough
	case vmarType:
		return true
	}
	return false
}

// align increases size such that size is aligned to bytes, and returns the new size.
//
// bytes must be a power of 2.
func align(size, bytes int) int {
	alignmentMask := (bytes - 1)
	return (size + alignmentMask) & ^alignmentMask
}

// encoder represents the encoding context that is necessary to maintain across
// recursive calls within the same FIDL object.
type encoder struct {
	// head is the index into buffer at which new data will be written to for the current
	// object. It must be updated before writing to a new out-of-line object, and then
	// fixed when that object is finished.
	head int

	// buffer represents the output buffer that the encoder writes into.
	buffer []byte

	// handleDispositions are the handle dispositions discovered when traversing
	// the FIDL data structure. They are referenced from within the serialized
	// data structure in buffer.
	handleDispositions []zx.HandleDisposition
}

func (e *encoder) newObject(size int) int {
	size = align(size, 8)
	start := len(e.buffer)
	e.buffer = append(e.buffer, make([]byte, size)...)
	return start
}

// writeUint64 writes a uint64 to the buffer at the next 8-byte aligned position.
func (e *encoder) writeUint64(val uint64) {
	e.head = align(e.head, 8)
	binary.LittleEndian.PutUint64(e.buffer[e.head:], val)
	e.head += 8
}

// writeUint32 writes a uint32 to the buffer at the next 4-byte aligned position.
func (e *encoder) writeUint32(val uint32) {
	e.head = align(e.head, 4)
	binary.LittleEndian.PutUint32(e.buffer[e.head:], val)
	e.head += 4
}

// writeUint16 writes a uint16 to the buffer at the next 2-byte aligned position.
func (e *encoder) writeUint16(val uint16) {
	e.head = align(e.head, 2)
	binary.LittleEndian.PutUint16(e.buffer[e.head:], val)
	e.head += 2
}

// writeUint8 writes a uint8 to the buffer.
func (e *encoder) writeUint8(val uint8) {
	e.buffer[e.head] = val
	e.head += 1
}

// decoder represents the decoding context that is necessary to maintain
// across recursive calls within the same FIDL object.
type decoder struct {
	// head is the index into buffer at which new data will be read from for the current
	// object. It must be updated before reading from a new out-of-line object, and then
	// fixed when that object is finished.
	head int

	// nextObject is the byte index of the next out-of-line object in buffer.
	nextObject int

	// buffer represents the buffer we're decoding from.
	buffer []byte

	// handleInfos represents the input untyped handles we're decoding.
	// These objects contain additional information on rights.
	handleInfos []zx.HandleInfo
}

// readUint64 reads a uint64 from the next 8-byte aligned buffer position.
func (d *decoder) readUint64() (uint64, error) {
	d.head = align(d.head, 8)
	if len(d.buffer) < d.head+8 {
		return 0, ErrPayloadTooSmall
	}
	val := binary.LittleEndian.Uint64(d.buffer[d.head:])
	d.head += 8
	return val, nil
}

// readUint32 reads a uint32 from the next 4-byte aligned buffer position.
func (d *decoder) readUint32() (uint32, error) {
	d.head = align(d.head, 4)
	if len(d.buffer) < d.head+4 {
		return 0, ErrPayloadTooSmall
	}
	val := binary.LittleEndian.Uint32(d.buffer[d.head:])
	d.head += 4
	return val, nil
}

// readUint16 reads a uint16 from the next 2-byte aligned buffer position.
func (d *decoder) readUint16() (uint16, error) {
	d.head = align(d.head, 2)
	if len(d.buffer) < d.head+2 {
		return 0, ErrPayloadTooSmall
	}
	val := binary.LittleEndian.Uint16(d.buffer[d.head:])
	d.head += 2
	return val, nil
}

// readUint8 reads a uint8 from the buffer.
func (d *decoder) readUint8() (uint8, error) {
	if len(d.buffer) < d.head+1 {
		return 0, ErrPayloadTooSmall
	}
	val := d.buffer[d.head]
	d.head += 1
	return val, nil
}
