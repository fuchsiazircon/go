// Copyright 2017 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package zxwait

import (
	"sync"
	"sync/atomic"
	"syscall/zx"

	_ "unsafe" // for go:linkname
)

//go:linkname gopark runtime.gopark
func gopark(unlockf func(g uintptr, waiting *waitingG) bool, waitng *waitingG, reason string, traceEv byte, traceskip int)

//go:linkname goready runtime.goready
func goready(g uintptr, traceskip int)

type waitingG struct {
	key   uint64 // index into all, stable identifier passed to kernel
	g     uintptr
	obs   uint32  // zx.Signals
	ready uintptr // set when g is set by unlockf or obs set by dequeue
}

type waiter struct {
	port *zx.Port

	mu   sync.Mutex
	free []*waitingG
	all  []*waitingG
}

func newWaiter() *waiter {
	port, err := zx.NewPort(0)
	if err != nil {
		panic(err) // misuse of system call, no useful recovery
	}
	w := &waiter{
		port: port,
	}
	go w.dequeue()
	return w
}

var sysWaiterOnce sync.Once
var sysWaiter *waiter

func sysWaiterInit() {
	sysWaiter = newWaiter()
}

func (w *waiter) dequeue() {
	var pkt zx.Packet
	for {
		err := w.port.Wait(&pkt, zx.TimensecInfinite)
		if err != nil {
			panic(err)
		}
		//fmt.Println("port wait returned, key=", pkt.Hdr.Key, "observed=", pkt.Signal(), pkt.Signal().Observed)

		w.mu.Lock()
		waiting := w.all[pkt.Hdr.Key]
		w.mu.Unlock()

		// TODO: check pkt.Signal() is ok
		obs := pkt.Signal().Observed

		atomic.StoreUint32(&waiting.obs, uint32(obs))
		if atomic.CompareAndSwapUintptr(&waiting.ready, 0, 1) {
			// We beat unlockf, goroutine never parked.
			continue
		}
		// We were beaten by unlockf, so waiting.g has a real value.
		g := atomic.LoadUintptr(&waiting.g)
		goready(g, 0)
	}
}

func (w *waiter) Wait(handle zx.Handle, signals zx.Signals) (observed zx.Signals, err error) {
	var waiting *waitingG

	w.mu.Lock()
	if len(w.free) == 0 {
		waiting = &waitingG{
			key: uint64(len(w.all)),
		}
		w.all = append(w.all, waiting)
	} else {
		waiting = w.free[len(w.free)-1]
		w.free = w.free[:len(w.free)-1]
	}
	w.mu.Unlock()

	var pkt zx.Packet
	pkt.Hdr.Key = waiting.key
	pkt.Signal().Trigger = signals

	const ZX_WAIT_ASYNC_ONCE = 0
	if err = w.port.WaitAsync(handle, pkt.Hdr.Key, signals, ZX_WAIT_ASYNC_ONCE); err != nil {
		return 0, err
	}
	//fmt.Println("waiter.Wait, queued")

	// TODO: &pkt.Key means pkt allocates. Keep a pool of *waiting in waiter.
	const traceEv = 24
	gopark(w.unlockf, waiting, "zxwait", traceEv, 0)
	//fmt.Println("waiter.Wait, unparked")

	obs := atomic.LoadUint32(&waiting.obs)

	*waiting = waitingG{key: waiting.key} // clear waitingG for reuse

	w.mu.Lock()
	w.free = append(w.free, waiting)
	w.mu.Unlock()

	return zx.Signals(obs), nil
}

func (w *waiter) unlockf(g uintptr, waiting *waitingG) bool {
	atomic.StoreUintptr(&waiting.g, g)

	if atomic.CompareAndSwapUintptr(&waiting.ready, 0, 1) {
		// We beat dequeue, park the goroutine.
		//println("goroutine parked")
		return true // goroutine parked
	}
	// We were beaten by dequeue, so waiting.obs is set and we don't park.
	//println("goroutine resumes immediately")
	// goroutine resumes immediately
	return false
}

func Wait(handle zx.Handle, signals zx.Signals) (observed zx.Signals, err error) {
	sysWaiterOnce.Do(sysWaiterInit)
	return sysWaiter.Wait(handle, signals)
}
