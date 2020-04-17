package fidl

import (
	"encoding/binary"
	"math"
)

type MarshalTarget struct {
	buf             []byte
	nextBlockOffset int
}

func (m *MarshalTarget) Bytes() []byte {
	return m.buf
}

func NewMarshalTarget() MarshalTarget {
	return MarshalTarget{
		buf:             make([]byte, 10000),
		nextBlockOffset: 0,
	}
}

func (m *MarshalTarget) ResetForTest() {
	m.nextBlockOffset = 0
}

func (m *MarshalTarget) AllocateBlock(size int) []byte {
	start := m.nextBlockOffset
	end := m.nextBlockOffset + size
	m.nextBlockOffset = end
	return m.buf[start:end]
}

func (m *MarshalTarget) AllocateInlineBlock(size int) InlineBlock {
	return InlineBlock(m.AllocateBlock(size))
}

func (m *MarshalTarget) AllocateVectorBodyBlock(size int) VectorBody {
	return VectorBody(m.AllocateBlock(size))
}

type VectorBody []byte

func (v VectorBody) AllocateInlineBlock(size int) InlineBlock {
	return nil // implement
}

type InlineBlock []byte

func (b InlineBlock) WriteBool(offset int, val bool) {
	if val {
		b[offset] = 1
	} else {
		b[offset] = 0
	}
}

func (b InlineBlock) WriteUint8(offset int, val uint8) {
	b[offset] = val
}

func (b InlineBlock) WriteUint16(offset int, val uint16) {
	binary.LittleEndian.PutUint16(b[offset:], val)
}

func (b InlineBlock) WriteUint32(offset int, val uint32) {
	binary.LittleEndian.PutUint32(b[offset:], val)
}

func (b InlineBlock) WriteUint64(offset int, val uint64) {
	binary.LittleEndian.PutUint64(b[offset:], val)
}

func (b InlineBlock) WriteInt8(offset int, val int8) {
	b.WriteUint8(offset, uint8(val))
}

func (b InlineBlock) WriteInt16(offset int, val int16) {
	b.WriteUint16(offset, uint16(val))
}

func (b InlineBlock) WriteInt32(offset int, val int32) {
	b.WriteUint32(offset, uint32(val))
}

func (b InlineBlock) WriteInt64(offset int, val int64) {
	b.WriteUint64(offset, uint64(val))
}

func (b InlineBlock) WritePresentPointer(offset int) {
	b.WriteUint64(0, math.MaxUint64)
}

func (b InlineBlock) WriteNilPointer(offset int) {
	b.WriteUint64(0, 0)
}

func (b InlineBlock) WriteVectorHeader(offset int, len int) {
	b.WriteUint64(0, uint64(len))
	b.WritePresentPointer(8)
}
