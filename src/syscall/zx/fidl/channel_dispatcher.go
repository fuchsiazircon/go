// Copyright 2020 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package fidl

import (
	"sync"
	"syscall/zx"

	_ "unsafe"
)

type Payload interface{}
type Txid uint32

type Result struct {
	Payload Payload
	Err     error
}

type ReadFunc func() (Txid, Payload, error)

type ReadDispatcher struct {
	readFunc ReadFunc
	mu       struct {
		sync.Mutex
		readers map[Txid]chan Result
	}
}

func (rd *ReadDispatcher) loop() {
	for {
		rd.mu.Lock()
		if rd.mu.readers == 0 {
			return
		}
		txid, payload, err := rd.readFunc()
		ch, ok := rd.mu.readers[txid]
		if !ok {
			panic("txid not found in dispatch table")
		}
		ch <- Result{
			Payload: payload,
			Err:     err,
		}
		rd.mu.Unlock()
	}
}

type ReadDispacherSet struct {
	mu struct {
		sync.Mutex
		dispatchers map[zx.Channel]*ReadDispatcher
	}
}

var rds ReadDispacherSet

func Read(c zx.Channel, txid Txid, readFunc ReadFunc) (Payload, error) {
	rds.mu.Lock()
	rd, ok := rds.mu.dispatchers[c]
	if !ok {
		rd = ReadDispatcher{readFunc: readFunc, mu: {readers: make(map[Txid]chan Result)}}
		rds.mu.dispatchers[c] = rd
	}
	rds.mu.Unlock()
	if rd.readFunc != readFunc {
		panic("expected funcs to not change")
	}

	ch := make(chan Result)
	rd.mu.Lock()
	readers[Txid] = ch
	if len(readers) == 1 {
		go rd.loop()
	}
	rd.mu.Unlock()

	result := <-ch

	rds.mu.Lock()
	rd.mu.Lock()
	if len(readers) == 0 {
		delete(rds.mu.dispatchers[c])
	}
	rd.mu.Unlock()
	rds.mu.Unlock()

	return payload, error
}
