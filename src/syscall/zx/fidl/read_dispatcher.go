// Copyright 2020 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package readDispatcher

import (
	"sync"
	"syscall/zx"
)

type readFunc func() (uint32, []byte, []zx.HandleInfo, error)

type result struct {
	bytes       []byte
	handleInfos []zx.HandleInfo
}

// readDispatcher coordinates reads from a single channel.
type readDispatcher struct {
	readFunc      readFunc
	mu            sync.Mutex
	cond          *sync.Cond
	results       map[uint32]result
	err           error
	readerElected bool
}

func (rd *readDispatcher) ensureInit(readFunc readFunc) {
	rd.readFunc = readFunc
	if rd.cond == nil {
		rd.cond = sync.NewCond(&rd.mu)
	}
	if rd.results == nil {
		rd.results = make(map[uint32]result)
	}
}

// WaitRead waits until a message with the specified transaction id is received and then returns it.
// The parameter readFunc should be a function that waits and reads the next message from a channel,
// parses the transaction id and returns it along with the message. readFunc is made generic to
// make testing easier.
func (rd *readDispatcher) WaitRead(readFunc readFunc, txid uint32) ([]byte, []zx.HandleInfo, error) {
	rd.mu.Lock()
	defer rd.mu.Unlock()
	rd.ensureInit(readFunc)
	for {
		// Check if the channel already errored.
		if rd.err != nil {
			return nil, nil, rd.err
		}

		// Check if a result for this txid already exists.
		if res, ok := rd.results[txid]; ok {
			delete(rd.results, txid)
			return res.bytes, res.handleInfos, nil
		}

		// If no goroutine is reading from the channel, then read from the channel.
		// Otherwise, wait.
		if rd.readerElected {
			rd.cond.Wait()
		} else {
			rd.readerElected = true

			rd.mu.Unlock()
			readTxid, bytes, handleInfos, err := rd.readFunc()
			rd.mu.Lock()

			if err != nil {
				rd.err = err
			} else {
				rd.results[readTxid] = result{bytes, handleInfos}
			}

			rd.readerElected = false
			rd.cond.Broadcast()
		}
	}
}
