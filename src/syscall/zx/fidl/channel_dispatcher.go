// Copyright 2020 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package fidl

import (
	"atomic"
	"sync"

	_ "unsafe"
)

//go:linkname gopark runtime.gopark
func gopark(unlockf func(g uintptr, waiting *waitingG) bool, waitng *waitingG, reason uint8, traceEv byte, traceskip int)

//go:linkname goready runtime.goready
func goready(g uintptr, traceskip int)

type waiter struct {

	parked uintptr
	g      uintptr
}

func (w *waiter) wake() {
	if running := atomic.CompareAndSwapUintptr(&w.parked, 0, 1); !running {
		goready(atomic.SwapUintptr(&w.g, 0), 0)
	}
}

func (w *waiter) sleep() {
	const waitReasonIOWait = 2
	const traceEvGoBlockSelect = 24
	gopark(unlockf, w, waitReasonIOWait, traceEvGoBlockSelect, 0)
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
func unlockf(g uintptr, w *waiter) bool {
	atomic.StoreUintptr(&w.g, g)
	return atomic.CompareAndSwapUintptr(&w.parked, 0, 1)
}

type dispatcher struct {
	channel zx.Channel
	port zx.Port

	mu struct {
		sync.Mutex
		map[uint32]*waiter
	}
}

func (d *dispatcher) signalDispatchLoop() {
	var err error
	d.port, err = zx.NewPort(0)
	if err != nil {
		panic(err) // misuse of system call, no useful recovery
	}
	if err := d.port.WaitAsync(d.channel, 0, signals, zx.PortWaitAsyncRepeating); err != nil {
		return 0, err
	}

	for {

	}
}

func (d *dispatcher) waitForResponseWithTxid() {

}