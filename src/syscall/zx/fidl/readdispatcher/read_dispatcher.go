// Copyright 2020 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package readdispatcher

import (
	"sync"
	"sync/atomic"
	"syscall/zx"
	"unsafe"
)

type result struct {
	txid uint32
	b    []byte
	hi   []zx.HandleInfo
}

// ReadFunc should wait for the next available read and return its contents.
// This is made generic rather than directly calling system calls to make
// testing and debugging of concurrency in ReadDispatcher simpler.
type ReadFunc func() (uint32, []byte, []zx.HandleInfo, error)

// ReadDispatcher coordinates reads from a single channel.
type ReadDispatcher struct {
	// ReadDispatcher is copied but mutexes can't be copied.
	// As a result, internalReadDispatcher handles most of the work but
	// is a pointer inside of ReadDispatcher.
	v *internalReadDispatcher
}

func (rd *ReadDispatcher) Init(readFunc ReadFunc) {
	if rd.v != nil {
		return
	}
	newRd := &internalReadDispatcher{
		readFunc: readFunc,
	}
	newRd.cond = sync.NewCond(&newRd.mu)
	atomic.CompareAndSwapPointer((*unsafe.Pointer)(unsafe.Pointer(&rd.v)), unsafe.Pointer(nil), unsafe.Pointer(newRd))
}

func (rd *ReadDispatcher) WaitRead(txid uint32) ([]byte, []zx.HandleInfo, error) {
	return rd.v.WaitRead(txid)
}

type internalReadDispatcher struct {
	readFunc ReadFunc
	mu       sync.Mutex
	cond     *sync.Cond
	results  []result
	err      error
	elected  bool
}

func (rd *internalReadDispatcher) WaitRead(txid uint32) ([]byte, []zx.HandleInfo, error) {
	rd.mu.Lock()
	for {
		if rd.err != nil {
			rd.mu.Unlock()
			return nil, nil, rd.err
		}
		for i, res := range rd.results {
			if res.txid == txid {
				rd.results = append(rd.results[:i], rd.results[i+1:]...)
				rd.mu.Unlock()
				return res.b, res.hi, nil
			}
		}
		if !rd.elected {
			rd.elected = true
			rd.mu.Unlock()
			return rd.readUntilFound(txid)
		}
		rd.cond.Wait()
	}
}

func (rd *internalReadDispatcher) readUntilFound(myTxid uint32) ([]byte, []zx.HandleInfo, error) {
	for {
		txid, b, hi, err := rd.readFunc()
		if err != nil {
			rd.mu.Lock()
			rd.err = err
			rd.mu.Unlock()
			rd.cond.Broadcast()
			return nil, nil, err
		}
		if txid == myTxid {
			rd.mu.Lock()
			rd.elected = false
			rd.mu.Unlock()
			rd.cond.Broadcast()
			return b, hi, err
		}
		rd.mu.Lock()
		rd.results = append(rd.results, result{txid, b, hi})
		rd.mu.Unlock()
		rd.cond.Broadcast()
	}
}
