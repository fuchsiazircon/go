package port

import (
	"syscall/zx"
	"testing"
	"time"
)

func TestPortWaitDeadline(t *testing.T) {
	p := New(None)
	deadline := zx.Sys_deadline_after(100 * time.Millisecond)
	start := time.Now()
	if status, _ := p.Wait(int64(deadline)); status != zx.ErrTimedOut {
		t.Errorf("p.Wait(%d) = %d; want %d", int64(deadline), status, zx.ErrTimedOut)
	}
	dur := time.Since(start)
	if dur < 100*time.Millisecond {
		t.Errorf("expected to wait at least 100ms; waited %d", dur)
	}
}

func TestPortQueue(t *testing.T) {
	p := New(None)
	c := make(chan struct{})
	go func() {
		pkt := UserPacket{Header: PacketHeader{1, PacketTypeUser, zx.ErrOk}}
		for i := 0; i < 32; i++ {
			pkt.Data[i] = i
		}
		pkt.Queue(p)
		c <- struct{}{}
	}()

	status, pkt := p.Wait(zx.TimensecInfinite)
	if status != zx.ErrOk {
		t.Errorf("p.Wait(%d) = %d; want %d", int64(zx.TimensecInfinite), status, zx.ErrOk)
	}
	if pkt.Header.Key != 1 {
		t.Errorf("pkt.Header.Key == %d; want 1", pkt.Header.Key)
	}
	for i := 0; i < 32; i++ {
		if pkt.Data[i] != i {
			t.Errorf("pkt.Data[%d] == %d; want %d", i, pkt.Data[i], i)
		}
	}
	<-c
}
