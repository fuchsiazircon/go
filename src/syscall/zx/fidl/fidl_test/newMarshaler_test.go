package fidl_test

import (
	"syscall/zx"
	"syscall/zx/fidl"
	"testing"
)

type I_union1Tag1 uint64

const (
	Union1A1 = 1 // 0x00000001
	Union1B1 = 2 // 0x00000002
	Union1D1 = 3 // 0x00000003
)

type ExampleUnion struct {
	I_union1Tag1 `fidl:"x!" fidl_size_v1:"24" fidl_alignment_v1:"8"`
	A            [3]int8 `fidl_ordinal:"1"`
	B            float64 `fidl_ordinal:"2"`
}

func (v *ExampleUnion) Write(m *fidl.NMarshaler, mb fidl.MarshalBlock) error {
	startByte, startHandle := m.Checkpoint()
	switch v.I_union1Tag1 {
	case Union1A1:
		vb, err := m.AllocateBlock(3)
		if err != nil {
			return err
		}
		for i := 0; i < 3; i++ {
			vb.WriteInt8(0, v.A[i])
		}
	case Union1B1:
		vb, err := m.AllocateBlock(8)
		if err != nil {
			return err
		}
		vb.WriteFloat64(0, v.B)
	}
	endByte, endHandle := m.Checkpoint()
	mb.WritePresentEnvelope(0, endByte-startByte, endHandle-startHandle)
	return nil
}

type InnerStruct struct {
	A uint32
	B *uint32
}

func (v *InnerStruct) Write(m *fidl.NMarshaler, mb fidl.MarshalBlock) error {
	mb.WriteUint32(0, v.A)
	mb.WriteUint32(4, 0)
	if v.B != nil {
		mb.WritePresentPointer(8)
		vb, err := m.AllocateBlock(4)
		if err != nil {
			return err
		}
		vb.WriteUint32(0, *v.B)
	} else {
		mb.WriteNilPointer(8)
	}
	return nil
}

type SimpleTable22 struct {
	_        struct{} `fidl:"t" fidl_size_v1:"16" fidl_alignment_v1:"8"`
	X        int64    `fidl_ordinal:"1"`
	XPresent bool
	Y        int64 `fidl_ordinal:"5"`
	YPresent bool
}

func (t *SimpleTable22) Write(m *fidl.NMarshaler, mb fidl.MarshalBlock) error {
	tableCount := 0
	if t.YPresent {
		tableCount = 1
	} else if t.XPresent {
		tableCount = 2
	}
	mb.WritePresentVectorHeader(0, tableCount)
	envelopes, err := m.AllocateBlock(tableCount * 24)
	if err != nil {
		return err
	}
	if t.XPresent {
		startByte, startHandle := m.Checkpoint()
		b, err := m.AllocateBlock(8)
		if err != nil {
			return err
		}
		b.WriteInt64(0, t.X)
		endByte, endHandle := m.Checkpoint()
		envelopes.WritePresentEnvelope(0, endByte-startByte, endHandle-startHandle)
	} else {
		envelopes.WriteNilEnvelope(0)
	}

	if t.YPresent {
		startByte, startHandle := m.Checkpoint()
		b, err := m.AllocateBlock(8)
		if err != nil {
			return err
		}
		b.WriteInt64(0, t.Y)
		endByte, endHandle := m.Checkpoint()
		envelopes.WritePresentEnvelope(24, endByte-startByte, endHandle-startHandle)
	} else {
		envelopes.WriteNilEnvelope(24)
	}
	return nil
}

type DatagramSocketRecvMsgResponse struct {
	_           struct{} `fidl:"s" fidl_size_v1:"56" fidl_alignment_v1:"8"`
	Addr        []uint8  `fidl_offset_v1:"0" fidl_bounds:"128"`
	Data        []uint8  `fidl_offset_v1:"16" fidl_bounds:""`
	Control     []uint8  `fidl_offset_v1:"32" fidl_bounds:""`
	Truncated   uint32   `fidl_offset_v1:"48"`
	Handles     []zx.Handle
	InnerStruct [][]InnerStruct
	Table       SimpleTable22
	Union       ExampleUnion
}

func (v *DatagramSocketRecvMsgResponse) Marshal(b []byte, h []zx.HandleDisposition) error {
	m := fidl.NewNMarshaler(b, h)
	mb, err := m.AllocateBlock(96)
	if err != nil {
		return err
	}
	return v.Write(&m, mb)
}

func (v *DatagramSocketRecvMsgResponse) Write(m *fidl.NMarshaler, mb fidl.MarshalBlock) error {
	mb.WritePresentVectorHeader(0, len(v.Addr))
	vaddr, err := m.AllocateBlock(len(v.Addr) * 1)
	if err != nil {
		return err
	}
	vaddr.WriteBytes(0, v.Addr)
	mb.WritePresentVectorHeader(16, len(v.Data))
	vdata, err := m.AllocateBlock(len(v.Data) * 1)
	if err != nil {
		return err
	}
	vdata.WriteBytes(0, v.Data)
	mb.WritePresentVectorHeader(32, len(v.Control))
	vcontrol, err := m.AllocateBlock(len(v.Control) * 1)
	if err != nil {
		return err
	}
	vcontrol.WriteBytes(0, v.Control)
	mb.WriteUint32(48, v.Truncated)
	mb.WriteUint32(52, 0) // Optimize this?
	mb.WritePresentVectorHeader(56, len(v.Handles))
	vhandles, err := m.AllocateBlock(len(v.Handles) * 4)
	if err != nil {
		return err
	}
	for i, handle := range v.Handles {
		m.AppendHandle(handle, zx.RightSameRights, zx.ObjectTypeVmo)
		vhandles.WriteHandlePresent(i * 4)
	}
	mb.WritePresentVectorHeader(72, len(v.InnerStruct))
	vInnerStruct, err := m.AllocateBlock(len(v.InnerStruct) * 16)
	if err != nil {
		return err
	}
	for i, s := range v.InnerStruct {
		vInnerStruct.WritePresentVectorHeader(i*16, len(s))
		v2, err := m.AllocateBlock(len(s) * 16)
		if err != nil {
			return err
		}
		for i, s2 := range s {
			t := v2[i*16 : (i+1)*16]
			if err := s2.Write(m, t); err != nil {
				return err
			}
		}
	}

	if err := v.Table.Write(m, mb); err != nil {
		return err
	}

	return nil
}

func BenchmarkMyStructEncode(b *testing.B) {
	bytes := make([]byte, 65536)
	h := make([]zx.HandleDisposition, 64)
	x := uint32(1)
	s := DatagramSocketRecvMsgResponse{
		Addr:    make([]byte, 128),
		Data:    make([]byte, 1500),
		Control: make([]byte, 64),
		Handles: []zx.Handle{1, 2, 3},
		InnerStruct: [][]InnerStruct{
			{
				{
					A: 1,
					B: &x,
				},
			},
		},
		Table: SimpleTable22{
			X:        4,
			XPresent: true,
		},
		Union: ExampleUnion{
			2,
			[3]int8{},
			3,
		},
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.Marshal(bytes, h)
	}
}
