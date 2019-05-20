package port

import (
	"syscall/zx"
	"testing"
	"time"
)

func TestPortWaitDeadline(t *testing.T) {
	status, p := New(OptionNone)
	if status != int32(zx.ErrOk) {
		t.Fatalf("failed to create port: %d", status)
	}
	deadline := zx.Sys_deadline_after(zx.Duration(100000000))
	start := time.Now()
	if status, _ := p.Wait(int64(deadline)); status != int32(zx.ErrTimedOut) {
		t.Errorf("p.Wait(%d) = %d; want %d", int64(deadline), status, zx.ErrTimedOut)
	}
	dur := time.Since(start)
	if dur < 100*time.Millisecond {
		t.Errorf("expected to wait at least 100ms; waited %d", dur)
	}
}

func TestPortQueue(t *testing.T) {
	status, p := New(OptionNone)
	if status != int32(zx.ErrOk) {
		t.Fatalf("failed to create port: %d", status)
	}
	c := make(chan struct{})
	go func() {
		pkt := UserPacket{Header: PacketHeader{1, PacketTypeUser, int32(zx.ErrOk)}}
		for i := 0; i < 32; i++ {
			pkt.Data[i] = uint8(i)
		}
		pkt.Queue(p)
		c <- struct{}{}
	}()

	status, packet := p.Wait(int64(zx.TimensecInfinite))
	if status != int32(zx.ErrOk) {
		t.Errorf("p.Wait(%d) = %d; want %d", int64(zx.TimensecInfinite), status, zx.ErrOk)
	}
	pkt := packet.AsUserPacket()
	if pkt == nil {
		t.Fatalf("packet type = %d; want %d", packet.Type(), PacketTypeUser)
	}

	if pkt.Header.Key != 1 {
		t.Errorf("pkt.Header.Key == %d; want 1", pkt.Header.Key)
	}
	for i := 0; i < 32; i++ {
		if pkt.Data[i] != uint8(i) {
			t.Errorf("pkt.Data[%d] == %d; want %d", i, pkt.Data[i], i)
		}
	}
	<-c
}
