// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

// Package zxwait implements a Zircon port waiter compatible with goroutines.
//
// The function Wait can be used to wait on a handle without consuming
// an OS thread or resorting to event-driven programming.
package zxwait

import (
	"strconv"
	"sync"
	"sync/atomic"
	"syscall/zx"
	_ "unsafe" // for go:linkname
)

// Wait waits for signals on handle.
//
// The goroutine that calls Wait is parked until a signal is observed or the
// handle is closed. No OS thread is tied up while Wait is blocked.
//
// Semantically it is equivalent to calling the WaitOne method on a zx.Handle.
// However it is not implemented with zx_object_wait_one, instead it uses
// zx_object_wait_async and a port to wait for signals.
func Wait(handle zx.Handle, signals zx.Signals, timeout zx.Time) (zx.Signals, error) {
	// TODO: support finite timeouts.
	if timeout != zx.TimensecInfinite {
		var observed zx.Signals
		if status := zx.Sys_object_wait_one(handle, signals, timeout, &observed); status != zx.ErrOk {
			return observed, &zx.Error{Status: status, Text: "zxwait.Wait"}
		}
		return observed, nil
	}
	sysWaiterOnce.Do(sysWaiterInit)
	return sysWaiter.Wait(handle, signals)
}

func WithRetry(fn func() error, handle zx.Handle, ready, closed zx.Signals) error {
	signals := ready | closed
	for {
		err := fn()
		if err, ok := err.(*zx.Error); ok && err.Status == zx.ErrShouldWait {
			obs, err := Wait(
				handle,
				signals,
				zx.TimensecInfinite,
			)
			if err != nil {
				return err
			}
			if obs&ready != 0 {
				continue
			}
			if obs&closed != 0 {
				return &zx.Error{Status: zx.ErrPeerClosed}
			}
			panic("unexpected signal mask " + strconv.FormatUint(uint64(obs), 2) + " (expected " + strconv.FormatUint(uint64(signals), 2) + ")")
		}
		return err
	}
}

//go:linkname gopark runtime.gopark
func gopark(unlockf func(g uintptr, waiting *waitingG) bool, waitng *waitingG, reason uint8, traceEv byte, traceskip int)

//go:linkname goready runtime.goready
func goready(g uintptr, traceskip int)

const preparingG = 1

// waitingG is used to track a parked g waiting for a signal.
//
// A waitingG is represented by a unique key, which is also its positional
// index in the waiter's all slice. This key is not a GCed pointer, so it can
// be safely passed to the kernel and returned at a later time.
type waitingG struct {
	// key is an index into the waiter's all slice. It is never modified.
	key uint64

	g uintptr

	// handle is the handle on which the g is waiting for a signal. It is
	// always manipulated under the waiter's lock; before unparking the g,
	// it is set to the sentinel value zx.HandleInvalid to protect against
	// double unparking (can happen when local handles are closed).
	handle zx.Handle

	obs zx.Signals
}

// A waiter is a zircon port that parks goroutines waiting on signals.
//
// Currently there is only one instance of waiter per process, stored
// in sysWaiter. It is however a self-contained object and multiple
// of them can safely exist concurrently.
type waiter struct {
	port zx.Port

	mu struct {
		sync.Mutex
		free []*waitingG
		all  []*waitingG
	}
}

func init() {
	port, err := zx.NewPort(0)
	if err != nil {
		panic(err) // misuse of system call, no useful recovery
	}
	sysWaiter = &waiter{port: port}
	zx.SetZXWaitCloseFn(sysWaiter.close)
}

var sysWaiterOnce sync.Once
var sysWaiter *waiter

func sysWaiterInit() {
	go sysWaiter.dequeue()
}

// dequeue is a dedicated goroutine to waiting on the waiter's port.
func (w *waiter) dequeue() {
	var pkt zx.Packet
	for {
		if err := w.port.Wait(&pkt, zx.TimensecInfinite); err != nil {
			panic(err)
		}

		w.mu.Lock()
		waiting := w.mu.all[pkt.Hdr.Key]
		w.mu.Unlock()

		switch pkt.Hdr.Type {
		case zx.PortPacketTypeUser:
			waiting.obs = zx.SignalHandleClosed
		default:
			waiting.obs = pkt.Signal().Observed
		}

		switch g := atomic.SwapUintptr(&waiting.g, 0); g {
		case 0, preparingG:
		default:
			goready(g, 0)
		}
	}
}

func (w *waiter) close(handle zx.Handle) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	for _, waiting := range w.mu.all {
		if waiting.handle == handle {
			switch status := zx.Sys_port_cancel(zx.Handle(w.port), waiting.handle, waiting.key); status {
			case zx.ErrOk:
				if err := w.port.Queue(&zx.Packet{Hdr: zx.PacketHeader{
					Key:  waiting.key,
					Type: zx.PortPacketTypeUser,
				}}); err != nil {
					return err
				}
			case zx.ErrNotFound:
				// Nobody is waiting, no need to notify.
			default:
				return &zx.Error{Status: status, Text: "zx.Port.Cancel"}
			}
		}
	}
	return nil
}

// Wait waits for signals on handle.
//
// See the package function Wait for more commentary.
func (w *waiter) Wait(handle zx.Handle, signals zx.Signals) (zx.Signals, error) {
	var waiting *waitingG

	w.mu.Lock()
	if len(w.mu.free) == 0 {
		waiting = &waitingG{
			key: uint64(len(w.mu.all)),
		}
		w.mu.all = append(w.mu.all, waiting)
	} else {
		waiting = w.mu.free[len(w.mu.free)-1]
		w.mu.free = w.mu.free[:len(w.mu.free)-1]
	}
	waiting.handle = handle
	w.mu.Unlock()

	atomic.StoreUintptr(&waiting.g, preparingG)

	defer func() {
		w.mu.Lock()
		w.mu.free = append(w.mu.free, waiting)
		w.mu.Unlock()
	}()

	if err := w.port.WaitAsync(handle, waiting.key, signals, zx.PortWaitAsyncOnce); err != nil {
		return 0, err
	}

	const waitReasonIOWait = 2
	const traceEvGoBlockSelect = 24
	gopark(w.unlockf, waiting, waitReasonIOWait, traceEvGoBlockSelect, 0)

	obs := waiting.obs

	var err error
	if obs == zx.SignalHandleClosed {
		err = &zx.Error{Status: zx.ErrCanceled, Text: "zxwait.Wait"}
	}

	return obs, err
}

// unlockf is passed as a callback to gopark.
//
// Reporting true will park the goroutine until goready is called.
//
// Reporting false will immediately start running the goroutine
// again, and nothing else should call goready.
//
// This method is called without a 'g', so it can do very little.
// Avoid the stack. Don't use anything with 'g'-based runtime
// support (like sync.Mutex). Do as little as possible.
func (w *waiter) unlockf(g uintptr, waiting *waitingG) bool {
	// If we can set ready, then this executed before dequeue
	// and the goroutine will be parked.
	//
	// If we cannot set it, then dequeue has already run and
	// waiting.obs is set, so do not park the goroutine.
	return atomic.CompareAndSwapUintptr(&waiting.g, preparingG, g)
}
