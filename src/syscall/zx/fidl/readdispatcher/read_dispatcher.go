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
	b   []byte
	hi  []zx.HandleInfo
	err error
}

type ReadFunc func() (uint32, []byte, []zx.HandleInfo, error)

type ReadDispatcher struct {
	v *internalReadDispatcher
}

func (rd *ReadDispatcher) Init(readFunc ReadFunc) {
	if rd.v != nil {
		return
	}
	newRd := &internalReadDispatcher{
		readFunc: readFunc,
		readers:  make(map[uint32]chan result),
	}
	atomic.CompareAndSwapPointer((*unsafe.Pointer)(unsafe.Pointer(&rd.v)), unsafe.Pointer(nil), unsafe.Pointer(newRd))
}

func (rd *ReadDispatcher) WaitRead(txid uint32) ([]byte, []zx.HandleInfo, error) {
	return rd.v.WaitRead(txid)
}

type internalReadDispatcher struct {
	readFunc ReadFunc
	mu       sync.Mutex
	readers  map[uint32]chan result
	started  bool
}

func (rd *internalReadDispatcher) WaitRead(txid uint32) ([]byte, []zx.HandleInfo, error) {
	rd.mu.Lock()
	if len(rd.readers) == 0 {
		rd.started = true
		go rd.loop()
	}
	ch, ok := rd.readers[txid]
	if ok {
		delete(rd.readers, txid)
	} else {
		ch = make(chan result)
		rd.readers[txid] = ch
	}
	rd.mu.Unlock()
	res := <-ch
	return res.b, res.hi, res.err
}

func (rd *internalReadDispatcher) loop() {
	for {
		// Exit if no remaining handlers are registered.
		rd.mu.Lock()
		if len(rd.readers) == 0 {
			rd.mu.Unlock()
			return
		}
		rd.mu.Unlock()

		txid, b, hi, err := rd.readFunc()
		if err != nil {
			rd.mu.Lock()
			readers := rd.readers
			rd.readers = make(map[uint32]chan result)
			rd.mu.Unlock()

			for _, ch := range readers {
				ch <- result{nil, nil, err}
			}
			return
		}

		rd.mu.Lock()
		ch, ok := rd.readers[txid]
		if ok {
			delete(rd.readers, txid)
		} else {
			ch = make(chan result)
			rd.readers[txid] = ch
		}
		rd.mu.Unlock()

		ch <- result{b, hi, nil}
	}
}
