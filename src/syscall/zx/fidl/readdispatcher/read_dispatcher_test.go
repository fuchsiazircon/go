// Copyright 2020 The Fuchsia Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// +build fuchsia

package readdispatcher_test

import (
	"fmt"
	"math"
	"sync"
	"syscall/zx"
	"syscall/zx/fidl/readdispatcher"
	"testing"
)

func TestWaitRead(t *testing.T) {
	n := uint8(math.MaxUint8)
	errors := make(chan error, n*3)
	readChan := make(chan uint32)
	rd := &readdispatcher.ReadDispatcher{}
	readFunc := func() (uint32, []byte, []zx.HandleInfo, error) {
		txid := <-readChan
		return txid, []byte{byte(txid)}, nil, nil
	}
	inTxid := make([]uint32, n)
	for i := uint32(0); i < uint32(n); i++ {
		inTxid[i] = i
	}
	var wg sync.WaitGroup
	for _, txid := range inTxid {
		wg.Add(1)
		go func(tx uint32, wg *sync.WaitGroup) {
			defer wg.Done()
			bytes, handleInfos, err := rd.WaitRead(readFunc, tx)
			if err != nil {
				errors <- fmt.Errorf("unexpectedly received error: %v", err)
			}
			if len(handleInfos) != 0 {
				errors <- fmt.Errorf("unexpectedly received HandleInfos: %v", handleInfos)
			}
			if uint32(bytes[0]) != tx {
				errors <- fmt.Errorf("got wrong txid in bytes: want %d, got %d", tx, bytes[0])
			}
		}(txid, &wg)
	}
	for _, txid := range inTxid {
		readChan <- txid
	}
	wg.Wait()
	close(errors)
	for err := range errors {
		t.Error(err)
	}
}

func TestWaitReadErrors(t *testing.T) {
	expectedErr := fmt.Errorf("error!")
	errors := make(chan error, 6)
	rd := &readdispatcher.ReadDispatcher{}
	readFunc := func() (uint32, []byte, []zx.HandleInfo, error) {
		return 0, nil, nil, expectedErr
	}

	var wg sync.WaitGroup
	for _, txid := range []uint32{1, 2} {
		wg.Add(1)
		go func(txid uint32, wg *sync.WaitGroup) {
			defer wg.Done()
			bytes, handleInfos, err := rd.WaitRead(readFunc, txid)
			if err != expectedErr {
				errors <- fmt.Errorf("got wrong error: want %d, got %d", expectedErr, err)
			}
			if len(handleInfos) != 0 {
				errors <- fmt.Errorf("unexpectedly received HandleInfos: %v", handleInfos)
			}
			if len(bytes) != 0 {
				errors <- fmt.Errorf("unexpectedly received bytes:%v", bytes)
			}
		}(txid, &wg)
	}
	wg.Wait()
	close(errors)
	for err := range errors {
		t.Error(err)
	}
}
