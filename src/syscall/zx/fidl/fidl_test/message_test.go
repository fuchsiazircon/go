package fidl_test

import (
	"syscall/zx"
	"syscall/zx/fidl"
	"testing"
)

var _ fidl.Message = (*message)(nil)

type message struct {
	_ struct{} `fidl:"s" fidl_size_v1:"1" fidl_alignment_v1:"0"`
}

var _mMessage = fidl.MustCreateMarshaler(message{})

func (*message) Marshaler() fidl.Marshaler {
	return _mMessage
}

func TestIgnoreFlowid(t *testing.T) {
	data := []byte{
		0x12, 0x34, 0x56, 0x78, // txid
		0x02, 0x00, 0x00, // flags
		0x01,                                           // magic number
		0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, // method ordinal
		0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, // payload
		0x11, 0x22, 0x33, 0x44, 0x55, 0x66, 0x77, 0x88, // flow id
	}
	var header fidl.MessageHeader
	var msg message
	if err := fidl.UnmarshalHeaderThenMessage(data, []zx.HandleInfo{}, &header, &msg); err != nil {
		t.Fatalf("Failed unmarshaling header then message: %v", err)
	}
	if !header.NewCtx().HasFlowId {
		t.Fatalf("expected header with the flow id bit set")
	}
}
