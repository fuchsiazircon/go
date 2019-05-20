// Copyright 2019 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// +build fuchsia

package port_test

import (
	"internal/fuchsia/port"
	"syscall/zx"
	"testing"
	"time"
)

func TestPortWaitDeadline(t *testing.T) {
	status, p := port.New(port.OptionNone)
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
	status, p := port.New(port.OptionNone)
	if status != int32(zx.ErrOk) {
		t.Fatalf("failed to create port: %d", status)
	}
	c := make(chan struct{})
	go func() {
		pkt := port.UserPacket{Header: port.PacketHeader{1, port.PacketTypeUser, int32(zx.ErrOk)}}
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
		t.Fatalf("packet type = %d; want %d", packet.Type(), port.PacketTypeUser)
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

func TestPortWaitObject(t *testing.T) {
	status, p := port.New(port.OptionNone)
	if status != int32(zx.ErrOk) {
		t.Fatalf("failed to create port: %d", status)
	}

	e, err := zx.NewEvent(0)
	if err != nil {
		t.Fatalf("failed to create event handle: %d", err)
	}

	status = p.Add(uint32(e), 1, zx.SignalUser0)
	if status != int32(zx.ErrOk) {
		t.Fatalf("failed to associate event with port: %d", status)
	}

	c := make(chan struct{})
	go func(h *zx.Handle) {
		h.Signal(zx.SignalObjectAll|zx.SignalUserAll, zx.SignalUser0)
		c <- struct{}{}
	}(e.Handle())

	deadline := zx.Sys_deadline_after(zx.Duration(1000000000))
	status, packet := p.Wait(int64(deadline))
	if status != int32(zx.ErrOk) {
		t.Errorf("p.Wait(%d) = %d; want %d", int64(zx.TimensecInfinite), status, zx.ErrOk)
	}
	pkt := packet.AsSignalPacket()
	if pkt == nil {
		t.Fatalf("packet type = %d; want %d", packet.Type(), port.PacketTypeUser)
	}

	if pkt.Header.Key != 1 {
		t.Errorf("pkt.Header.Key == %d; want 1", pkt.Header.Key)
	}
	if pkt.Trigger != uint32(zx.SignalUser0) {
		t.Errorf("pkt.Trigger == %d; want %d", pkt.Trigger, zx.SignalUser0)
	}
	if pkt.Observed != uint32(zx.SignalUser0) {
		t.Errorf("pkt.Observed == %d; want %d", pkt.Observed, zx.SignalUser0)
	}
	if pkt.Count != 1 {
		t.Errorf("pkt.Count == %d; want 1", pkt.Count)
	}

	<-c

	e.Close()
}
