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
	var wg sync.WaitGroup
	const parallel = 100
	// We'll spawn 2x `parallel` goroutines and wait for all of them to finish.
	wg.Add(parallel * 2)

	for i := 0; i < parallel; i++ {
		// First goroutine will create an event, create a wait for SignalUser0, trigger that same signal and
		// just close the handle. That will exercise the path where zxwait is supposed to clear its internal port of
		// any queued signals when the handle is closed, so the port keys can be safely reused.
		go func() {
			defer wg.Done()
			var evt zx.Handle
			if status := zx.Sys_event_create(0, &evt); status != zx.ErrOk {
				t.Errorf("failed to create event 1: %v", status)
				return
			}
			defer evt.Close()
			// Don't care whether the wait succeeds or not, only that it eventually happens over the many
			// parallel iterations.
			go zxwait.Wait(evt, zx.SignalUser0, zx.TimensecInfinite)
			runtime.Gosched()
			if err := evt.Signal(0, zx.SignalUser0); err != nil {
				t.Errorf("failed to signal event 1: %v", err)
				return
			}
		}()

		// Second goroutine creates a new event, triggers SignalUser1 and then waits for that signal. If zxwait did
		// its job of cleaning up old waits, we'll always only observe SignalUser1 on this event. Otherwise, the event
		// created here may observe SignalUser0, which is a bug.
		go func() {
			defer wg.Done()
			var evt zx.Handle
			if status := zx.Sys_event_create(0, &evt); status != zx.ErrOk {
				t.Errorf("failed to create event 2: %v", status)
				return
			}
			defer evt.Close()

			if err := evt.Signal(0, zx.SignalUser1); err != nil {
				t.Errorf("failed to signal event 2: %v", err)
				return
			}
			obs, err := zxwait.Wait(evt, zx.SignalUser1, zx.TimensecInfinite)
			if err != nil {
				t.Errorf("failed to zxwait: %v", err)
				return
			}
			// Here's where the race we're testing against happens. A bug caused the signals from the event created on
			// the first goroutine to be returned by the zxwait on this event.
			if obs != zx.SignalUser1 {
				t.Errorf("invalid observed signals, wanted %b got %b", zx.SignalUser1, obs)
			}
		}()
	}
	wg.Wait()
}
