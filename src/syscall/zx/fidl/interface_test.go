// Copyright 2019 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package fidl_test

import (
	"fmt"
	"log"
	"math/rand"
	"sync"
	"syscall/zx"
	"syscall/zx/dispatch"
	"syscall/zx/fidl"
	"syscall/zx/fidl/bindingstest"
	"testing"
	"time"
)

var _ fidl.Message = (*message)(nil)

type message struct {
	_ struct{} `fidl:"s" fidl_size_v1:"1" fidl_alignment_v1:"0"`
}

var _mMessage = fidl.MustCreateMarshaler(message{})

func (*message) Marshaler() fidl.Marshaler {
	return _mMessage
}

func TestProxySimple(t *testing.T) {
	c0, c1, err := zx.NewChannel(0)
	if err != nil {
		t.Fatal(err)
	}
	defer c0.Close()
	defer c1.Close()

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		sender := &fidl.ChannelProxy{Channel: c0}
		var resp message
		if err := sender.Call(1, &message{}, &resp); err != nil {
			t.Error(err)
		}
	}()

	receiver := &fidl.ChannelProxy{Channel: c1}
	var respb [zx.ChannelMaxMessageBytes]byte
	var msg []byte
	if err := fidl.WithRetry(func() error {
		nb, _, err := receiver.Channel.Read(respb[:], nil, 0)
		if err == nil {
			msg = respb[:nb]
		}
		return err
	}, *receiver.Channel.Handle(), zx.SignalChannelReadable, zx.SignalChannelPeerClosed); err != nil {
		t.Fatal(err)
	}
	var header fidl.MessageHeader
	if _, _, err := fidl.Unmarshal(msg, nil, &header); err != nil {
		t.Fatal(err)
	}
	cnb, _, err := fidl.MarshalHeaderThenMessage(&header, &message{}, respb[:], nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := receiver.Channel.Write(respb[:cnb], nil, 0); err != nil {
		t.Fatal(err)
	}

	wg.Wait()
}

func TestCallReturnsError(t *testing.T) {
	var c zx.Channel // Invalid channel.
	sender := &fidl.ChannelProxy{Channel: c}
	var resp message
	err := sender.Call(1, &message{}, &resp)
	if err == nil {
		t.Fatalf("expected ErrBadHandle error")
	} else if zerr, ok := err.(*zx.Error); !ok || zerr.Status != zx.ErrBadHandle {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCall(t *testing.T) {
	const concurrency = 10
	const numMessages = 100

	c0, c1, err := zx.NewChannel(0)
	if err != nil {
		t.Fatal(err)
	}
	defer c0.Close()
	defer c1.Close()
	for _, proxies := range [][2]fidl.Proxy{
		{&fidl.ChannelProxy{Channel: c0}, &fidl.ChannelProxy{Channel: c1}},
	} {
		sender, receiver := proxies[0], proxies[1]
		t.Run(fmt.Sprintf("%T", sender), func(t *testing.T) {
			var wg sync.WaitGroup
			// Spin up |concurrency| senders, each sending |numMessages|.
			for i := 0; i < concurrency; i++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					for i := 0; i < numMessages; i++ {
						ordinal := rand.Uint64()

						var resp message
						if err := sender.Call(ordinal, &message{}, &resp); err != nil {
							t.Error(err)
						}
					}
				}()
			}

			//.Echo the |concurrency*numMessages| messages sent by the senders above.
			for i := 0; i < concurrency*numMessages; i++ {
				var respb [zx.ChannelMaxMessageBytes]byte
				var msg []byte

				switch receiver := receiver.(type) {
				case *fidl.ChannelProxy:
					if err := fidl.WithRetry(func() error {
						nb, _, err := receiver.Channel.Read(respb[:], nil, 0)
						if err == nil {
							msg = respb[:nb]
						}
						return err
					}, *receiver.Channel.Handle(), zx.SignalChannelReadable, zx.SignalChannelPeerClosed); err != nil {
						t.Fatal(err)
					}

				default:
					panic(fmt.Sprintf("unknown type %T", receiver))
				}

				var header fidl.MessageHeader
				if _, _, err := fidl.Unmarshal(msg, nil, &header); err != nil {
					t.Fatal(err)
				}
				cnb, _, err := fidl.MarshalHeaderThenMessage(&header, &message{}, respb[:], nil)
				if err != nil {
					t.Fatal(err)
				}

				switch receiver := receiver.(type) {
				case *fidl.ChannelProxy:
					if err := receiver.Channel.Write(respb[:cnb], nil, 0); err != nil {
						t.Fatal(err)
					}

				default:
					panic(fmt.Sprintf("unknown type %T", receiver))
				}
			}

			wg.Wait()
		})
	}
}

func TestRecv(t *testing.T) {
	n := 100
	c0, c1, err := zx.NewChannel(0)
	if err != nil {
		t.Fatal(err)
	}
	defer c0.Close()
	defer c1.Close()
	var ordinal uint64 = 1

	errors := make(chan error, 1)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			receiver := &fidl.ChannelProxy{Channel: c1}
			if err := fidl.WithRetry(func() error {
				return receiver.Recv(ordinal, &message{})
			}, *receiver.Channel.Handle(), zx.SignalChannelReadable, zx.SignalChannelPeerClosed); err != nil {
				errors <- err
			}
		}()
	}

	for i := 0; i < n; i++ {
		sender := &fidl.ChannelProxy{Channel: c0}
		if err := sender.Send(ordinal, &message{}); err != nil {
			t.Fatal(err)
		}
	}

	wg.Wait()
	close(errors)
	for err := range errors {
		t.Fatal(err)
	}
}

func TestRecvReturnsError(t *testing.T) {
	var c zx.Channel // Invalid channel.
	sender := &fidl.ChannelProxy{Channel: c}
	err := sender.Recv(1, &message{})
	if err == nil {
		t.Fatalf("expected ErrBadHandle error")
	} else if zerr, ok := err.(*zx.Error); !ok || zerr.Status != zx.ErrBadHandle {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestMagicNumberSend(t *testing.T) {
	ch, sh, err := zx.NewChannel(0)
	if err != nil {
		t.Fatal(err)
	}
	defer ch.Close()
	defer sh.Close()

	msg := bindingstest.TestSimple{X: 3}
	client := fidl.ChannelProxy{Channel: ch}
	if err := client.Send(0, &msg); err != nil {
		t.Fatal(err)
	}

	respb := make([]byte, zx.ChannelMaxMessageBytes)
	resphi := make([]zx.HandleInfo, zx.ChannelMaxMessageHandles)
	nb, nh, err := sh.ReadEtc(respb[:], resphi[:], 0)
	if err != nil {
		t.Fatal(err)
	}

	var header fidl.MessageHeader
	if err = fidl.UnmarshalHeaderThenMessage(respb[:nb], resphi[:nh], &header, &msg); err != nil {
		t.Fatal(err)
	}

	if header.Magic != fidl.FidlWireFormatMagicNumberInitial {
		t.Logf("expected client to send initial magic number")
		t.Fatal(err)
	}
}

func TestMagicNumberCheck(t *testing.T) {
	ch, sh, err := zx.NewChannel(0)
	if err != nil {
		t.Fatal(err)
	}
	defer ch.Close()
	defer sh.Close()
	client := fidl.ChannelProxy{Channel: ch}

	// send an event with an unknown magic number
	event := []byte{
		0, 0, 0, 0, //txid
		0, 0, 0, // flags
		0,                      // magic number,
		0, 0, 0, 0, 0, 0, 0, 0, // method ordinal
		0, 0, 0, 0, 0, 0, 0, 0, // empty struct data
	}
	if err := sh.Write(event, []zx.Handle{}, 0); err != nil {
		t.Fatal(err)
	}

	var eventMsg bindingstest.EmptyStruct
	if err := client.Recv(0, &eventMsg); err != fidl.ErrUnknownMagic {
		t.Fatal("expected unknown magic error")
	}

	// read directly from channel to ensure it is closed.
	_, _, err = sh.Read([]byte{}, []zx.Handle{}, 0)
	zerr, ok := err.(*zx.Error)
	if err == nil || (ok && zerr.Status != zx.ErrPeerClosed) {
		t.Logf("expected client side to be closed")
		t.Fatal(err)
	}
}

func TestConcurrentUseOfChannelProxy(t *testing.T) {
	nEvents := 1000
	nMessages := 1000

	clientChan, serverChan, err := zx.NewChannel(0)
	if err != nil {
		t.Fatal(err)
	}
	defer clientChan.Close()
	defer serverChan.Close()

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < nMessages; i++ {
			var respb [zx.ChannelMaxMessageBytes]byte
			var msg []byte
			if err := fidl.WithRetry(func() error {
				nb, _, err := serverChan.Read(respb[:], nil, 0)
				if err == nil {
					msg = respb[:nb]
				}
				return err
			}, *serverChan.Handle(), zx.SignalChannelReadable, zx.SignalChannelPeerClosed); err != nil {
				t.Fatal(err)
			}

			var header fidl.MessageHeader
			if _, _, err := fidl.Unmarshal(msg, nil, &header); err != nil {
				t.Fatal(err)
			}
			cnb, _, err := fidl.MarshalHeaderThenMessage(&header, &message{}, respb[:], nil)
			if err != nil {
				t.Fatal(err)
			}

			if err := serverChan.Write(respb[:cnb], nil, 0); err != nil {
				t.Fatal(err)
			}
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		sender := &fidl.ChannelProxy{Channel: serverChan}
		for i := 0; i < nEvents; i++ {
			if err := sender.Send(1, &message{}); err != nil {
				t.Fatal(err)
			}
		}
	}()

	client := &fidl.ChannelProxy{Channel: clientChan}

	for i := 0; i < nMessages; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := client.Call(1, &message{}, &message{}); err != nil {
				t.Fatal(err)
			}
		}()
	}

	for i := 0; i < nEvents; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := client.Recv(1, &message{}); err != nil {
				t.Fatal(err)
			}
		}()
	}

	wg.Wait()
}

var _ bindingstest.Test1WithCtx = (*test1ServiceImpl)(nil)

type test1ServiceImpl struct {
	echoStub func(fidl.Context, *string) (*string, error)
}

func (impl *test1ServiceImpl) Echo(ctx fidl.Context, in *string) (*string, error) {
	return impl.echoStub(ctx, in)
}

func (impl *test1ServiceImpl) NoResponse(ctx fidl.Context) error {
	panic("not implemented")
}

func (impl *test1ServiceImpl) EmptyResponse(ctx fidl.Context) error {
	panic("not implemented")
}

func (impl *test1ServiceImpl) EchoHandleRights(ctx fidl.Context, h zx.Port) (uint32, error) {
	panic("not implemented")
}

func TestConcurrentDispatch(t *testing.T) {
	var mu sync.Mutex
	d1, ti1 := newEchoImpl(t, func(ctx fidl.Context, s *string) (*string, error) {
		mu.Lock()
		defer mu.Unlock()
		return s, nil
	})
	d2, ti2 := newEchoImpl(t, func(ctx fidl.Context, s *string) (*string, error) {
		return s, nil
	})
	ds := []*dispatch.Dispatcher{d1, d2}
	var wg sync.WaitGroup
	for _, d := range ds {
		d := d
		go func() {
			wg.Add(1)
			d.Serve()
			wg.Done()
			log.Printf("got here!")
		}()
	}

	want := "hello"

	results := make(chan string)
	mu.Lock()
	go func() {
		wg.Add(1)
		defer wg.Done()
		// This will block until mu is unlocked above.
		got, err := ti1.Echo(nil, &want)
		if err != nil {
			t.Fatalf("failed to call ti1.Echo: %s", err)
		}
		results <- *got
		log.Printf("got here too!")
	}()
	// While mu is locked, observe that ti2.Echo returns.
	got, err := ti2.Echo(nil, &want)
	if err != nil {
		t.Fatal(err)
	}
	if *got != want {
		t.Fatalf("got = %s, want = %s", *got, want)
	}
	mu.Unlock()

	// Observe that ti1.Echo returns.
	select {
	case got := <-results:
		if got != want {
			t.Fatalf("got = %s, want = %s", got, want)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for ti1.Echo")
	}
	for _, d := range ds {
		log.Printf("calling close")
		d.Close()
	}
	go func() {
		wg.Wait()
		close(results)
	}()
	select {
	case <-results:
	case <-time.After(time.Second):
		t.Fatal("wg.Wait(): timed out")
	}
}

func newEchoImpl(t *testing.T, echoStub func(ctx fidl.Context, s *string) (*string, error)) (*dispatch.Dispatcher, *bindingstest.Test1WithCtxInterface) {
	t.Helper()
	d, err := dispatch.NewDispatcher()
	if err != nil {
		t.Fatal(err)
	}
	var service bindingstest.Test1Service
	req, ti, err := bindingstest.NewTest1WithCtxInterfaceRequest()
	if err != nil {
		t.Fatal(err)
	}
	stub := &bindingstest.Test1WithCtxStub{Impl: &test1ServiceImpl{
		echoStub: echoStub,
	}}
	service.AddToDispatcher(stub, req.Channel, d, func(err error) {
		t.Fatal(err)
	})
	return d, ti
}
