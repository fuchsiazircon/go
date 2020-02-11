package readdispatcher_test

import (
	"fmt"
	"sync"
	"syscall/zx"
	"syscall/zx/fidl/readdispatcher"
	"testing"
)

func TestWaitRead(t *testing.T) {
	readChan := make(chan uint32)
	rd := readdispatcher.NewReadDispatcher(func(zx.Channel) (uint32, []byte, []zx.HandleInfo, error) {
		txid := <-readChan
		return txid, []byte{byte(txid)}, nil, nil
	})
	inTxid := []uint32{0, 1, 2}
	outTxid := []uint32{2, 0, 1}
	var wg sync.WaitGroup
	for _, txid := range outTxid {
		wg.Add(1)
		go func(txid uint32, wg *sync.WaitGroup) {
			defer wg.Done()
			b, _, _ := rd.WaitRead(0, txid)
			if uint32(b[0]) != txid {
				t.Fatalf("got wrong response: want %d, got %d", txid, b[0])
			}
		}(txid, &wg)
	}
	for _, txid := range inTxid {
		readChan <- txid
	}
	wg.Wait()
}

func TestWaitReadDifferentChannel(t *testing.T) {
	var txid uint32
	rd := readdispatcher.NewReadDispatcher(func(c zx.Channel) (uint32, []byte, []zx.HandleInfo, error) {
		return txid, []byte{byte(c)}, nil, nil
	})
	channels := []zx.Channel{0, 1, 2}
	var wg sync.WaitGroup
	for _, c := range channels {
		wg.Add(1)
		go func(c zx.Channel, wg *sync.WaitGroup) {
			defer wg.Done()
			b, _, _ := rd.WaitRead(c, txid)
			if zx.Channel(b[0]) != c {
				t.Fatalf("got wrong response: want %d, got %d", c, b[0])
			}
		}(c, &wg)
	}
	wg.Wait()
}

func TestWaitReadErrors(t *testing.T) {
	alreadyCalled := false
	expectedErr := fmt.Errorf("error!")
	rd := readdispatcher.NewReadDispatcher(func(c zx.Channel) (uint32, []byte, []zx.HandleInfo, error) {
		if alreadyCalled {
			t.Fatalf("only should be called once")
		}
		alreadyCalled = true
		return 0, nil, nil, expectedErr
	})

	var wg sync.WaitGroup
	for _, txid := range []uint32{1, 2} {
		wg.Add(1)
		go func(txid uint32, wg *sync.WaitGroup) {
			defer wg.Done()
			_, _, err := rd.WaitRead(1, txid)
			if err != expectedErr {
				t.Fatalf("got wrong error: want %d, got %d", expectedErr, err)
			}
		}(txid, &wg)
	}
	wg.Wait()
}
