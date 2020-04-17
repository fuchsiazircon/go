package fidl_test

import (
	"syscall/zx/fidl"
	"testing"
)

type DatagramSocketRecvMsgResponse struct {
	_         struct{} `fidl:"s" fidl_size_v1:"56" fidl_alignment_v1:"8"`
	Addr      []uint8  `fidl_offset_v1:"0" fidl_bounds:"128"`
	Data      []uint8  `fidl_offset_v1:"16" fidl_bounds:""`
	Control   []uint8  `fidl_offset_v1:"32" fidl_bounds:""`
	Truncated uint32   `fidl_offset_v1:"48"`
}

func (v *DatagramSocketRecvMsgResponse) Encode(m *fidl.MarshalTarget) {
	b := m.AllocateInlineBlock(56)
	b.WriteVectorHeader(0, len(v.Addr))
	b.WriteVectorHeader(16, len(v.Data))
	b.WriteVectorHeader(32, len(v.Control))
	b.WriteUint32(48, v.Truncated)
	b.WriteUint32(52, 0) // Optimize this?

	vaddr := m.AllocateBlock(len(v.Addr))
	copy(vaddr, v.Addr)

	vdata := m.AllocateBlock(len(v.Data))
	copy(vdata, v.Data)

	vcontrol := m.AllocateBlock(len(v.Control))
	copy(vcontrol, v.Control)
}

func TestMyStructEncode(t *testing.T) {
	m := fidl.NewMarshalTarget()
	s := DatagramSocketRecvMsgResponse{
		Addr:    make([]byte, 128),
		Data:    make([]byte, 1500),
		Control: make([]byte, 64),
	}
	s.Encode(&m)
}

func BenchmarkMyStructEncode(b *testing.B) {
	m := fidl.NewMarshalTarget()
	s := DatagramSocketRecvMsgResponse{
		Addr:    make([]byte, 128),
		Data:    make([]byte, 1500),
		Control: make([]byte, 64),
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.ResetForTest()
		s.Encode(&m)
	}
}
