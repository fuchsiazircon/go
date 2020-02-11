// Copyright 2020 The Fuchsia Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// +build fuchsia

package readdispatcher_test

import (
	"fmt"
	"sync"
	"syscall/zx"
	"syscall/zx/fidl/readdispatcher"
	"testing"
)

func TestWaitRead(t *testing.T) {
	n := 256 // max supported value (since it is converted to byte)
	readChan := make(chan uint32)
	rd := &readdispatcher.ReadDispatcher{}
	rd.Init(func() (uint32, []byte, []zx.HandleInfo, error) {
		txid := <-readChan
		return txid, []byte{byte(txid)}, nil, nil
	})
	inTxid := make([]uint32, n)
	for i := uint32(0); i < uint32(n); i++ {
		inTxid[i] = i
	}
	var wg sync.WaitGroup
	for _, txid := range inTxid {
		wg.Add(1)
		go func(tx uint32, wg *sync.WaitGroup) {
			defer wg.Done()
			b, _, _ := rd.WaitRead(tx)
			if uint32(b[0]) != tx {
				t.Fatalf("got wrong response: want %d, got %d", tx, b[0])
			}
		}(txid, &wg)
	}
	for _, txid := range inTxid {
		readChan <- txid
	}
	wg.Wait()
}

func TestWaitReadErrors(t *testing.T) {
	expectedErr := fmt.Errorf("error!")
	rd := &readdispatcher.ReadDispatcher{}
	rd.Init(func() (uint32, []byte, []zx.HandleInfo, error) {
		return 0, nil, nil, expectedErr
	})

	var wg sync.WaitGroup
	for _, txid := range []uint32{1, 2} {
		wg.Add(1)
		go func(txid uint32, wg *sync.WaitGroup) {
			defer wg.Done()
			_, _, err := rd.WaitRead(txid)
			if err != expectedErr {
				t.Fatalf("got wrong error: want %d, got %d", expectedErr, err)
			}
		}(txid, &wg)
	}
	wg.Wait()
}
