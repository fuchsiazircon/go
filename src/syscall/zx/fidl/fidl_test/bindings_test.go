// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package fidl_test

import (
	"fmt"
	"strings"
	"sync"
	"syscall/zx"
	"syscall/zx/dispatch"
	"testing"
	"time"

	. "syscall/zx/fidl"
	. "syscall/zx/fidl/bindingstest"
	"syscall/zx/internal/context"
)

var serveOnce sync.Once

type Test1Impl struct{}

func (t *Test1Impl) Echo(_ Context, s *string) (*string, error) {
	return s, nil
}

func (t *Test1Impl) NoResponse(Context) error {
	return nil
}

func (t *Test1Impl) EmptyResponse(Context) error {
	return nil
}

func (t *Test1Impl) EchoHandleRights(_ Context, h zx.Port) (uint32, error) {
	infoHandleBasic, err := h.Handle().GetInfoHandleBasic()
	return uint32(infoHandleBasic.Rights), err
}

func TestBindingSize(t *testing.T) {
	clientEnd, serverEnd, err := zx.NewChannel(0)
	if err != nil {
		t.Fatalf("could not create channel: %v", err)
	}
	defer func() {
		clientEnd.Close()
		serverEnd.Close()
	}()
	var server Test1Service
	if got, want := server.Size(), 0; got != want {
		t.Fatalf("got server.Size() = %d, want %d", got, want)
	}

	d, err := dispatch.NewDispatcher()
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()

	key, err := server.AddToDispatcher(&Test1WithCtxStub{Impl: &Test1Impl{}}, serverEnd, d, nil)
	if err != nil {
		t.Fatalf("could not add to server: %v", err)
	}
	if got, want := server.Size(), 1; got != want {
		t.Fatalf("got server.Size() = %d, want %d", got, want)
	}
	if got := server.Remove(key); !got {
		t.Fatalf("got server.Remove(%v) = %t, want %t", key, got, true)
	}
	if got, want := server.Size(), 0; got != want {
		t.Fatalf("got server.Size() = %d, want %d", got, want)
	}
}

func TestEmptyWriteErrors(t *testing.T) {
	t.Parallel()

	d, err := dispatch.NewDispatcher()
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()

	chErr := make(chan error)
	errFunc := func(err error) { chErr <- err }
	chPanic := make(chan error)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				chPanic <- fmt.Errorf("write panicked: %v", r)
			}
		}()

		d.Serve()
	}()

	ch, sh, err := zx.NewChannel(0)
	if err != nil {
		t.Fatalf("could not create channel: %v", err)
	}
	if err := ch.Write([]byte{}, []zx.Handle{}, 0); err != nil {
		t.Fatalf("could not write to channel: %v", err)
	}

	server := Test1Service{}
	if _, err := server.AddToDispatcher(&Test1WithCtxStub{Impl: &Test1Impl{}}, sh, d, errFunc); err != nil {
		t.Fatalf("could not add to server: %v", err)
	}

	select {
	case <-chErr:
		// Everything went well.
	case err := <-chPanic:
		t.Fatal(err)
	case <-time.After(time.Second * 5):
		t.Fatal("test timed out")
	}

	ch.Close()
	server.Close()
}

func TestEcho(t *testing.T) {
	t.Parallel()

	d, err := dispatch.NewDispatcher()
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()

	ch, sh, err := zx.NewChannel(0)
	if err != nil {
		t.Fatal(err)
	}
	client := Test1WithCtxInterface(ChannelProxy{Channel: ch})
	server := Test1Service{}
	clientKey, err := server.AddToDispatcher(&Test1WithCtxStub{Impl: &Test1Impl{}}, sh, d, nil)
	if err != nil {
		t.Fatal(err)
	}
	go d.Serve()

	t.Run("Basic", func(t *testing.T) {
		str := "Hello World!"
		r, err := client.Echo(context.Background(), &str)
		if err != nil {
			t.Fatal(err)
		}
		if r == nil {
			t.Fatal("unexpected nil result")
		}
		if *r != str {
			t.Fatalf("expected %s, got %s", str, *r)
		}
	})

	t.Run("NoResponse", func(t *testing.T) {
		err := client.NoResponse(context.Background())
		if err != nil {
			t.Fatal(err)
		}
	})

	t.Run("EmptyResponse", func(t *testing.T) {
		err := client.EmptyResponse(context.Background())
		if err != nil {
			t.Fatal(err)
		}
	})

	t.Run("Event", func(t *testing.T) {
		str := "Surprise!"
		done := make(chan struct{})
		// Spin up goroutine with waiting client.
		go func() {
			s, err := client.ExpectSurprise(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			if s != str {
				t.Fatalf("expected %s, got %s", str, s)
			}
			done <- struct{}{}
		}()
		// Spin up server goroutine which makes the call.
		go func() {
			pxy, ok := server.EventProxyFor(clientKey)
			if !ok {
				t.Fatalf("could not create proxy for key %d", clientKey)
			}
			if err := pxy.Surprise(str); err != nil {
				t.Fatal(err)
			}
		}()
		select {
		case <-done:
			return
		case <-time.After(5 * time.Second):
			t.Fatalf("test timed out")
		}
	})

	t.Run("ReducingHandleRights", func(t *testing.T) {
		expectedRights := zx.RightTransfer | zx.RightDuplicate | zx.RightRead
		port, err := zx.NewPort(0)
		if err != nil {
			t.Fatal(err)
		}
		handleInfo, err := port.Handle().GetInfoHandleBasic()
		if err != nil {
			t.Fatal(err)
		}
		if !handleInfo.Rights.StrictSupersetOf(expectedRights) {
			t.Fatalf("expected to initially have strictly more rights than the reduced right set")
		}
		rights, err := client.EchoHandleRights(context.Background(), port)
		if err != nil {
			t.Fatal(err)
		}
		if rights != uint32(expectedRights) {
			t.Fatalf("unexpected rights: got %v, want %v", rights, expectedRights)
		}
	})

	t.Run("MissingExpectedRightsSendingSide", func(t *testing.T) {
		// This test tests the sending side when there are missing expected rights.
		// The receiving side is harder to test because there needs to be a mismatch
		// of rights on the sending and receiving side.
		port, err := zx.NewPort(0)
		if err != nil {
			t.Fatal(err)
		}
		reducedRights := zx.RightTransfer | zx.RightDuplicate
		handle, err := port.Handle().Replace(reducedRights)
		if err != nil {
			t.Fatal(err)
		}
		port = zx.Port(handle)
		handleInfo, err := port.Handle().GetInfoHandleBasic()
		if err != nil {
			t.Fatal(err)
		}
		if handleInfo.Rights != reducedRights {
			t.Fatalf("expected reduced rights. got %v, want %v", handleInfo.Rights, reducedRights)
		}
		_, err = client.EchoHandleRights(context.Background(), port)
		if err == nil || !strings.Contains(err.Error(), "ErrInvalidArgs: zx.Channel.WriteEtc") {
			t.Fatalf("expected InvalidArgs error when calling WriteEtc with too few rights")
		}
	})
}

func TestUnionStructFieldFactory(t *testing.T) {
	b := TestSimple{X: 13}
	union := Union1WithB(b)
	if union.Which() != Union1B {
		t.Error("expected union with tag Union1B")
	}
	if union.B != b {
		t.Error("union has incorrect value")
	}
}

func TestUnionPrimitiveFieldFactory(t *testing.T) {
	union := Union1WithD(3.14)
	if union.Which() != Union1D {
		t.Error("expected union with tag Union1D")
	}
	if union.D != 3.14 {
		t.Error("union has incorrect value")
	}
}

func TestXUnionStructFieldFactory(t *testing.T) {
	b := TestSimple{X: 13}
	xunion := XUnion1WithB(b)
	if xunion.Which() != XUnion1B {
		t.Error("expected xunion with tag XUnion1B")
	}
	if xunion.B != b {
		t.Error("xunion has incorrect value")
	}
}

func TestXUnionPrimitiveFieldFactory(t *testing.T) {
	xunion := XUnion1WithD(3.14)
	if xunion.Which() != XUnion1D {
		t.Error("expected xunion with tag XUnion1D")
	}
	if xunion.D != 3.14 {
		t.Error("xunion has incorrect value")
	}
}

func TestXUnionArrayFieldFactory(t *testing.T) {
	a := [3]int8{1, 2, 3}
	xunion := XUnion1WithA(a)
	if xunion.Which() != XUnion1A {
		t.Error("expected xunion with tag XUnion1A")
	}
	if xunion.A != a {
		t.Error("xunion has incorrect value")
	}
}

// Tests against regression of a race condition possible in Binding.Init (see Issue 37253)
//
// In Binding.Init, a watcher is installed on the dispatcher for signals on the Binding's channel.
// An identifier referencing that watcher is kept in the Binding, so that the watcher can be
// cancelled when Binding.Close is called. The race condition stemmed from the fact that
// Binding.Init did not hold its state mutex for long enough, making it possible that the callback
// stored in Binding.Init could be fired immediately (if the channel has a a PEER_CLOSED signal
// asserted already). It should be valid to call Binding.Close within the callback (it's really the
// expected thing to do, so it disposes the zircon channel), so Binding.Init must hold its state
// mutex for a bit longer, until the watcher identifier is safely stored within it.
func TestInitRace(t *testing.T) {
	d, err := dispatch.NewDispatcher()
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()

	go d.Serve()

	// Create a channel to collect the results of each call to Binding.Init that will result in an
	// immediate Close. The callback of Binding.Init happens on another thread, so we send them all
	// over the `errs` channel.
	errs := make(chan error, 300)
	for i := 0; i < cap(errs); i++ {
		clientEnd, serverEnd, err := zx.NewChannel(0)
		if err != nil {
			t.Fatalf("could not create channel: %s", err)
		}
		if err := clientEnd.Close(); err != nil {
			t.Fatalf("failed to close channel's client end: %s", err)
		}

		binding := Binding{
			Channel: serverEnd,
		}
		if err := binding.InitWithDispatcher(d, func(error) { errs <- binding.Close() }); err != nil {
			t.Fatalf("failed to init binding: %s", err)
		}
	}
	// Wait for all the created bindings to be closed.
	for i := 0; i < cap(errs); i++ {
		if err := <-errs; err != nil {
			t.Fatalf("failed to close binding: %s", err)
		}
	}
}

func TestMagicNumberCheck(t *testing.T) {
	t.Parallel()

	d, err := dispatch.NewDispatcher()
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()

	ch, sh, err := zx.NewChannel(0)
	if err != nil {
		t.Fatal(err)
	}
	server := Test1Service{}
	var serverErr error
	if _, err := server.AddToDispatcher(&Test1WithCtxStub{Impl: &Test1Impl{}}, sh, d, func(e error) { serverErr = e }); err != nil {
		t.Fatal(err)
	}
	go d.Serve()

	// send a event with an unknown magic number. the method ordinal and message
	// body can also be invalid but magic numbers are checked first
	request := []byte{
		0, 0, 0, 0, //txid
		0, 0, 0, // flags
		0,                      // magic number,
		0, 0, 0, 0, 0, 0, 0, 1, // method ordinal
		0, 0, 0, 0, 0, 0, 0, 0, // empty struct data
	}

	// use Call to wait for the server to receive the request - it should error
	// since the server will close the channel
	_, _, err = ch.Call(0, zx.TimensecInfinite, request, []zx.Handle{}, []byte{}, []zx.Handle{})
	t.Logf("error from channel call: %s", err)

	if serverErr != ErrUnknownMagic {
		t.Logf("expected magic number check failure")
		t.Fatal(serverErr)
	}
}
