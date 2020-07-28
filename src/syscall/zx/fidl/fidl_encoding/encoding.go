// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package fidl_encoding

import (
	"encoding/binary"
	"math"
	"reflect"
	"syscall/zx"
	"syscall/zx/fidl/fidl_error"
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
	handleType  reflect.Type = reflect.TypeOf(zx.Handle(0))
	channelType              = reflect.TypeOf(zx.Channel(0))
	logType                  = reflect.TypeOf(zx.Log(0))
	portType                 = reflect.TypeOf(zx.Port(0))
	vmoType                  = reflect.TypeOf(zx.VMO(0))
	eventType                = reflect.TypeOf(zx.Event(0))
	socketType               = reflect.TypeOf(zx.Socket(0))
	vmarType                 = reflect.TypeOf(zx.VMAR(0))
)

var interfaceRequestType reflect.Type
var proxyType reflect.Type

func SetInterfaceRequestType(rt reflect.Type) {
	interfaceRequestType = rt
}
func SetProxyType(rt reflect.Type) {
	proxyType = rt
}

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
	// buffer represents the output buffer that the encoder writes into.
	buffer []byte

	// handleDispositions are the handle dispositions discovered when traversing
	// the FIDL data structure. They are referenced from within the serialized
	// data structure in buffer.
	handleDispositions []zx.HandleDisposition
}

// Allocate a new out of line object of the specified size for encoding.
// Returns the starting offset for the new object in the buffer.
func (e *encoder) newObject(size int) int {
	size = align(size, 8)
	start := len(e.buffer)
	e.buffer = append(e.buffer, make([]byte, size)...)
	return start
}

// writeUint writes an unsigned integer of byte-width size to the buffer.
//
// Before writing, it pads the buffer such that the integer is aligned to
// its own byte-width.
//
// size must be a power of 2 <= 8.
func (e *encoder) writeUint(offset int, val uint64, size int) {
	buf := e.buffer[offset : offset+size]
	for i := range buf {
		buf[i] = byte(val & 0xFF)
		val >>= 8
	}
}

// writeUint64 writes a uint64 to the buffer at the next 8-byte aligned position.
func (e *encoder) writeUint64(offset int, val uint64) {
	binary.LittleEndian.PutUint64(e.buffer[offset:], val)
}

// writeUint32 writes a uint32 to the buffer at the next 4-byte aligned position.
func (e *encoder) writeUint32(offset int, val uint32) {
	binary.LittleEndian.PutUint32(e.buffer[offset:], val)
}

// writeUint8 writes a uint8 to the buffer.
func (e *encoder) writeUint8(offset int, val uint8) {
	e.buffer[offset] = val
}

// decoder represents the decoding context that is necessary to maintain
// across recursive calls within the same FIDL object.
type decoder struct {
	// nextObject is the byte index of the next out-of-line object in buffer.
	nextObject int

	// buffer represents the buffer we're decoding from.
	buffer []byte

	// handleInfos represents the input untyped handles we're decoding.
	// These objects contain additional information on rights.
	handleInfos []zx.HandleInfo
}

// Allocate a new out of line object of the specified size for decoding.
// Returns the starting offset for the new object in the buffer.
func (d *decoder) newObject(size int) (int, error) {
	start := d.nextObject
	d.nextObject += align(size, 8)
	if d.nextObject > len(d.buffer) {
		return 0, fidl_error.ErrPayloadTooSmall
	}
	return start, nil
}

// readUint reads an unsigned integer value of byte-width size from the
// buffer, and protects against reading past the end of the buffer.
//
// Since this is a low-level read, directly off a byte buffer, the only exposed
// shape is `uint64` with the expectation that callers will do the appropriate
// conversion.
//
// size must be a power of 2 <= 8.
func (d *decoder) readUint(offset, size int) uint64 {
	var val uint64
	buf := d.buffer[offset : offset+size]
	for i := size - 1; i >= 0; i-- {
		val <<= 8
		val |= uint64(buf[i])
	}
	return val
}

// readUint64 reads a uint64 from the buffer.
func (d *decoder) readUint64(offset int) uint64 {
	return binary.LittleEndian.Uint64(d.buffer[offset:])
}

// readUint32 reads a uint32 from the buffer.
func (d *decoder) readUint32(offset int) uint32 {
	return binary.LittleEndian.Uint32(d.buffer[offset:])
}

// readUint8 reads a uint8 from the buffer.
func (d *decoder) readUint8(offset int) uint8 {
	return d.buffer[offset]
}
