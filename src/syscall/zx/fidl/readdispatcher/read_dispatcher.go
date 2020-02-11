// Copyright 2020 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package readdispatcher

import (
	"sync"
	"syscall/zx"
)

type result struct {
	b   []byte
	hi  []zx.HandleInfo
	err error
}

type ReadFunc func(zx.Channel) (uint32, []byte, []zx.HandleInfo, error)

type channelReadDispatcher struct {
	c        zx.Channel
	readFunc ReadFunc
	mu       sync.Mutex
	readers  map[uint32]chan result
}

func newChannelReadDispatcher(c zx.Channel, readFunc ReadFunc) *channelReadDispatcher {
	return &channelReadDispatcher{
		c:        c,
		readFunc: readFunc,
		readers:  make(map[uint32]chan result),
	}
}

func (crd *channelReadDispatcher) WaitRead(txid uint32) ([]byte, []zx.HandleInfo, error) {
	crd.mu.Lock()
	if len(crd.readers) == 0 {
		go crd.loop()
	}
	ch, ok := crd.readers[txid]
	if ok {
		delete(crd.readers, txid)
	} else {
		ch = make(chan result)
		crd.readers[txid] = ch
	}
	crd.mu.Unlock()
	res := <-ch
	return res.b, res.hi, res.err
}

func (crd *channelReadDispatcher) loop() {
	for {
		// Exit if no remaining handlers are registered.
		crd.mu.Lock()
		if len(crd.readers) == 0 {
			crd.mu.Unlock()
			return
		}
		crd.mu.Unlock()

		txid, b, hi, err := crd.readFunc(crd.c)
		if err != nil {
			crd.mu.Lock()
			readers := crd.readers
			crd.readers = make(map[uint32]chan result)
			crd.mu.Unlock()

			for _, ch := range readers {
				ch <- result{nil, nil, err}
			}
			return
		}

		crd.mu.Lock()
		ch, ok := crd.readers[txid]
		if ok {
			delete(crd.readers, txid)
		} else {
			ch = make(chan result)
			crd.readers[txid] = ch
		}
		crd.mu.Unlock()

		ch <- result{b, hi, nil}
	}
}

type ReadDispatcher struct {
	readFunc       ReadFunc
	mu             sync.Mutex
	channelReaders map[zx.Channel]*channelReadDispatcher
}

func NewReadDispatcher(readFunc ReadFunc) *ReadDispatcher {
	return &ReadDispatcher{
		readFunc:       readFunc,
		channelReaders: make(map[zx.Channel]*channelReadDispatcher),
	}
}
func (rd *ReadDispatcher) WaitRead(c zx.Channel, txid uint32) ([]byte, []zx.HandleInfo, error) {
	rd.mu.Lock()
	crd, ok := rd.channelReaders[c]
	if !ok {
		crd = newChannelReadDispatcher(c, rd.readFunc)
		rd.channelReaders[c] = crd
	}
	rd.mu.Unlock()

	b, hi, err := crd.WaitRead(txid)

	rd.mu.Lock()
	crd, ok = rd.channelReaders[c]
	if ok {
		crd.mu.Lock()
		if len(crd.readers) == 0 {
			delete(rd.channelReaders, c)
		}
		crd.mu.Unlock()
	}
	rd.mu.Unlock()

	return b, hi, err
}
