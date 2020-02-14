// Copyright 2017 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package zxwait_test

import (
	"runtime"
	"sync"
	"syscall/zx"
	"syscall/zx/zxwait"
	"testing"
)

func TestWaitPreexisting(t *testing.T) {
	c0, c1, err := zx.NewChannel(0)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = c0.Close()
		_ = c1.Close()
	}()

	for _, ch := range [...]zx.Channel{c0, c1} {
		obs, err := zxwait.Wait(*ch.Handle(), zx.SignalChannelWritable, zx.TimensecInfinite)
		if err != nil {
			t.Fatal(err)
		}
		if want := zx.Signals(zx.SignalChannelWritable); obs != want {
			t.Errorf("got obs = %x, want = %x", obs, want)
		}
	}
}

type waitResult struct {
	obs zx.Signals
	err error
}

func TestWait(t *testing.T) {
	var pairs [][2]zx.Channel
	defer func() {
		for _, pair := range pairs {
			for _, ch := range pair {
				_ = ch.Close()
			}
		}
	}()

	ch := make(chan waitResult, 100)
	for i := 0; i < cap(ch); i++ {
		ch1, ch2, err := zx.NewChannel(0)
		if err != nil {
			t.Fatal(err)
		}
		pair := [...]zx.Channel{ch1, ch2}
		pairs = append(pairs, pair)
		go func() {
			obs, err := zxwait.Wait(*pair[0].Handle(), zx.SignalChannelReadable, zx.TimensecInfinite)
			ch <- waitResult{obs: obs, err: err}
		}()
	}

	b := []byte("hello")
	for i, pair := range pairs {
		if err := pair[1].Write(b, nil, 0); err != nil {
			t.Fatalf("%d: %s", i, err)
		}
	}

	for i := 0; i < cap(ch); i++ {
		waitResult := <-ch
		if err := waitResult.err; err != nil {
			t.Fatal(err)
		}
		if obs, want := waitResult.obs, zx.Signals(zx.SignalChannelReadable|zx.SignalChannelWritable); obs != want {
			t.Errorf("%d: got obs = %b, want = %b", i, obs, want)
		}
	}
}

func TestWait_LocalClose(t *testing.T) {
	event, err := zx.NewEvent(0)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = event.Close()
	}()
	ch := make(chan waitResult, 100)
	var wg sync.WaitGroup
	for i := 0; i < cap(ch)-1; i++ {
		wg.Add(1)
		go func() {
			wg.Done()
			obs, err := zxwait.Wait(*event.Handle(), 0, zx.TimensecInfinite)
			ch <- waitResult{obs: obs, err: err}
		}()
	}
	// Wait for all goroutines to be scheduled.
	wg.Wait()
	if err := event.Close(); err != nil {
		t.Fatal(err)
	}
	// Guarantee at least one result happens after local close.
	{
		obs, err := zxwait.Wait(*event.Handle(), 0, zx.TimensecInfinite)
		ch <- waitResult{obs: obs, err: err}
	}
	var badHandle, cancelled int
	for i := 0; i < cap(ch); i++ {
		waitResult := <-ch
		err := waitResult.err
		switch err := err.(type) {
		case *zx.Error:
			obs := waitResult.obs
			switch err.Status {
			case zx.ErrBadHandle:
				// This goroutine didn't get scheduled in time.
				if want := zx.Signals(0); obs != want {
					t.Errorf("%d: got obs = %b, want = %b", i, obs, want)
				}
				badHandle++
				continue
			case zx.ErrCanceled:
				if want := zx.Signals(zx.SignalHandleClosed); obs != want {
					t.Errorf("%d: got obs = %b, want = %b", i, obs, want)
				}
				cancelled++
				continue
			}
		}
		t.Errorf("%d: got zxwait.Wait(<closed handle>) = (_, %s), want = (_, %s or %s)", i, err, zx.ErrBadHandle, zx.ErrCanceled)
	}
	if badHandle == 0 {
		t.Errorf("failed to observe post-close condition")
	}
	if cancelled == 0 {
		t.Error("failed to observe pre-close condition")
	}
}

func TestWait_LocalCloseRace(t *testing.T) {
	for i := 0; i < 100; i++ {
		func() {
			var left, right zx.Handle
			if status := zx.Sys_eventpair_create(0, &left, &right); status != zx.ErrOk {
				t.Fatalf("zx_eventpair_create: %s", status)
			}
			defer func() {
				_ = left.Close()
				_ = right.Close()
			}()

			var wg sync.WaitGroup

			wg.Add(1)
			go func() {
				defer wg.Done()

				func() {
					obs, err := zxwait.Wait(left, zx.SignalUser0, zx.TimensecInfinite)
					if err != nil {
						if err, ok := err.(*zx.Error); ok {
							switch err.Status {
							case zx.ErrCanceled:
								if obs != zx.SignalHandleClosed {
									t.Errorf("got zxwait.Wait(..., %b, ...) = %b", zx.SignalUser0, obs)
								}
								fallthrough
							case zx.ErrBadHandle:
								// We lost the race against closure, it's fine.
								return
							}
						}
						t.Error(err)
					}
					if obs&zx.SignalUser0 == 0 {
						t.Errorf("got zxwait.Wait(..., %b, ...) = %b", zx.SignalUser0, obs)
					}
				}()

				obs, err := zxwait.Wait(right, zx.SignalEpairPeerClosed, zx.TimensecInfinite)
				if err != nil {
					t.Error(err)
				}
				if obs&zx.SignalEpairPeerClosed == 0 {
					t.Errorf("got zxwait.Wait(..., %b, ...) = %b", zx.SignalEpairPeerClosed, obs)
				}
			}()

			// Give the goroutine above a chance to enter the zxwait.
			runtime.Gosched()

			// Start the race; signaling here will race with the local close below in an attempt to cause
			// the close to preempt the wakeup intended for this signal, which might cause the next wait
			// to receive the wrong wakeup.
			if err := left.Signal(zx.SignalUser0, 0); err != nil {
				t.Fatal(err)
			}

			if err := left.Close(); err != nil {
				t.Fatal(err)
			}

			wg.Wait()
		}()
	}
}
