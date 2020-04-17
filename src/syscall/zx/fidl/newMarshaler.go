// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package fidl

/*
import (
	"encoding/binary"
	"math"
	"syscall/zx"
)

type NMarshaler struct {
	bytes      []byte
	nextByte   int
	handles    []zx.HandleDisposition
	nextHandle int
}

func (m *NMarshaler) Bytes() []byte {
	return m.bytes
}

func NewNMarshaler(b []byte, h []zx.HandleDisposition) NMarshaler {
	return NMarshaler{
		bytes:      b,
		nextByte:   0,
		handles:    h,
		nextHandle: 0,
	}
}

/*
func (m *NMarshaler) ResetForTest() {
	m.nextByte = 0
	m.nextHandle = 0
}*/
/*
func (m *NMarshaler) AllocateBlock(size int) (MarshalBlock, error) {
	start := m.nextByte
	end := m.nextByte + size
	if end > len(m.bytes) {
		return nil, newValueError(ErrUnexpectedNumBytes, nil)
	}
	m.nextByte = (end + 7) & -7 // 8-byte aligned
	return MarshalBlock(m.bytes[start:end]), nil
}

func (m *NMarshaler) AppendHandle(handle zx.Handle, rights zx.Rights, subtype zx.ObjectType) error {
	if m.nextHandle == len(m.handles) {
		return newValueError(ErrUnexpectedNumHandles, nil)
	}
	m.handles[m.nextHandle] = zx.HandleDisposition{
		Operation: zx.HandleOpMove,
		Handle:    handle,
		Rights:    rights,
		Type:      subtype,
		Result:    zx.ErrOk,
	}
	m.nextHandle++
	return nil
}

func (m *NMarshaler) Checkpoint() (int, int) {
	return m.nextByte, m.nextHandle
}

type MarshalBlock []byte

func (mb MarshalBlock) WriteBool(offset int, val bool) {
	if val {
		mb[offset] = 1
	} else {
		mb[offset] = 0
	}
}

func (mb MarshalBlock) WriteUint8(offset int, val uint8) {
	mb[offset] = val
}

func (mb MarshalBlock) WriteUint16(offset int, val uint16) {
	binary.LittleEndian.PutUint16(mb[offset:], val)
}

func (mb MarshalBlock) WriteUint32(offset int, val uint32) {
	binary.LittleEndian.PutUint32(mb[offset:], val)
}

func (mb MarshalBlock) WriteUint64(offset int, val uint64) {
	binary.LittleEndian.PutUint64(mb[offset:], val)
}

func (mb MarshalBlock) WriteInt8(offset int, val int8) {
	mb.WriteUint8(offset, uint8(val))
}

func (mb MarshalBlock) WriteInt16(offset int, val int16) {
	mb.WriteUint16(offset, uint16(val))
}

func (mb MarshalBlock) WriteInt32(offset int, val int32) {
	mb.WriteUint32(offset, uint32(val))
}

func (mb MarshalBlock) WriteInt64(offset int, val int64) {
	mb.WriteUint64(offset, uint64(val))
}

func (mb MarshalBlock) WriteFloat32(offset int, val float32) {
	mb.WriteUint32(offset, math.Float32bits(val))
}

func (mb MarshalBlock) WriteFloat64(offset int, val float64) {
	mb.WriteUint64(offset, math.Float64bits(val))
}

func (mb MarshalBlock) WriteHandleNil(offset int) {
	mb.WriteUint32(offset, noHandle)
}

func (mb MarshalBlock) WriteHandlePresent(offset int) {
	mb.WriteUint32(offset, handlePresent)
}

func (mb MarshalBlock) WritePresentPointer(offset int) {
	mb.WriteUint64(offset, allocPresent)
}

func (mb MarshalBlock) WriteNilPointer(offset int) {
	mb.WriteUint64(offset, noAlloc)
}

func (mb MarshalBlock) WriteNilVectorHeader(offset int) {
	mb.WriteUint64(offset, 0)
	mb.WriteNilPointer(offset + 8)
}

func (mb MarshalBlock) WritePresentVectorHeader(offset int, len int) {
	mb.WriteUint64(offset, uint64(len))
	mb.WritePresentPointer(offset + 8)
}

func (mb MarshalBlock) WritePresentEnvelope(offset, numBytes, numHandles int) {
	mb.WriteUint32(offset, uint32(numBytes))
	mb.WriteUint32(offset+4, uint32(numHandles))
	mb.WriteNilPointer(offset + 8)
}

func (mb MarshalBlock) WriteNilEnvelope(offset int) {
	mb.WriteUint32(offset, 0)
	mb.WriteInt32(offset+4, 0)
	mb.WriteNilPointer(offset + 8)
}

func (mb MarshalBlock) WriteBytes(offset int, bytes []uint8) {
	copy(mb[offset:], bytes)
}*/

/*
func (mb MarshalBlock) WriteBytes(offset int, bytes []uint8) {
	copy(mb[offset:], bytes)
}*/
