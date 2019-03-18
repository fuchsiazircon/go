// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package fidl_test

import (
	"flag"
	"fmt"
	"syscall/zx"
	"testing"
	"time"

	. "syscall/zx/fidl"
	. "syscall/zx/fidl/bindingstest"
)

func init() { flag.CommandLine.Set("test.v", "true") }

type Test1Impl struct{}

func (t *Test1Impl) Echo(s *string) (*string, error) {
	return s, nil
}

func TestEmptyWriteErrors(t *testing.T) {
	t.Parallel()
	chErr := make(chan error)
	errFunc := func(err error) { chErr <- err }
	chPanic := make(chan error)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				chPanic <- fmt.Errorf("write panicked: %v", r)
			}
		}()

		Serve()
	}()

	ch, sh, err := zx.NewChannel(0)
	if err != nil {
		t.Fatalf("could not create channel: %v", err)
	}
	if err := ch.Write([]byte{}, []zx.Handle{}, 0); err != nil {
		t.Fatalf("could not write to channel: %v", err)
	}

	server := Test1Service{}
	if _, err := server.Add(&Test1Impl{}, sh, errFunc); err != nil {
		t.Fatalf("coudl not add to server: %v", err)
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

	ch, sh, err := zx.NewChannel(0)
	if err != nil {
		t.Fatal(err)
	}
	client := Test1Interface(ChannelProxy{Channel: ch})
	server := Test1Service{}
	clientKey, err := server.Add(&Test1Impl{}, sh, nil)
	if err != nil {
		t.Fatal(err)
	}
	go Serve()

	t.Run("Basic", func(t *testing.T) {
		str := "Hello World!"
		r, err := client.Echo(&str)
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

	t.Run("Event", func(t *testing.T) {
		str := "Surprise!"
		ready := make(chan struct{})
		done := make(chan error)
		// Spin up goroutine with waiting client.
		go func() {
			ready <- struct{}{}
			if s, err := client.ExpectSurprise(); err != nil {
				done <- fmt.Errorf("failed while expecting surprise: %s", err)
			} else if s != str {
				done <- fmt.Errorf("expected %s, got %s", str, s)
			} else {
				done <- nil
			}
		}()
		// Spin up server goroutine which makes the call.
		go func() {
			<-ready
			pxy, ok := server.EventProxyFor(clientKey)
			if !ok {
				t.Fatalf("could not create proxy for key %d", clientKey)
			}
			if err := pxy.Surprise(str); err != nil {
				t.Fatal(err)
			}
		}()
		select {
		case err := <-done:
			if err != nil {
				t.Fatal(err)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("test timed out")
		}
	})
}
