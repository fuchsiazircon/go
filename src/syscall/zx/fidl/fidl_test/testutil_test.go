// Copyright 2019 The Fuchsia Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// +build fuchsia

package fidl_test

import (
	"bytes"
	"fmt"
	"reflect"
	"testing"

	"syscall/zx"
	"syscall/zx/fidl"
)

func makeDefault(msg fidl.Message) fidl.Message {
	typ := reflect.TypeOf(msg)
	if typ.Kind() != reflect.Ptr && typ.Elem().Kind() != reflect.Struct {
		panic(fmt.Sprintf("expecting *struct, actual %T", msg))
	}
	return reflect.New(typ.Elem()).Interface().(fidl.Message)
}

// successCase represents a golden test for a success case, where encoding
// and decoding should succceed.
type successCase struct {
	name    string
	input   fidl.Message
	bytes   []byte
	handles []zx.Handle
}

func (ex successCase) check(t *testing.T) {
	t.Run(ex.name, func(t *testing.T) {
		defer func() {
			// When running tests on device, this bubbles up the error on the
			// console launching the tests, rather than having to look at the
			// device's kernel logs.
			if r := recover(); r != nil {
				t.Fatalf("panic: %s", r)
				panic(r)
			}
		}()
		var respb [zx.ChannelMaxMessageBytes]byte
		var resph [zx.ChannelMaxMessageHandles]zx.Handle
		nb, nh, err := fidl.MarshalNew(ex.input, respb[:], resph[:])
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(ex.bytes, respb[:nb]) {
			t.Fatalf("expected %x, got %x", ex.bytes, respb[:nb])
		}
		if len(ex.handles) == 0 {
			if nh != 0 {
				t.Fatalf("no handles expected, got %d", nh)
			}
		} else {
			if !reflect.DeepEqual(ex.handles, resph[:nh]) {
				t.Fatalf("expected %v, got %v", ex.handles, resph[:nh])
			}
		}
		output := makeDefault(ex.input)
		nbActual, nhActual, err := fidl.UnmarshalNew(respb[:nb], resph[:nh], output)
		if err != nil {
			t.Fatalf("unmarshal: failed: %s", err)
		}
		if !reflect.DeepEqual(ex.input, output) {
			t.Fatalf("unmarshal: expected: %v, got: %v", ex.input, output)
		}
		if nb != nbActual {
			t.Fatalf("unmarshal: num bytes, expected: %d, got: %d", nb, nbActual)
		}
		if nh != nhActual {
			t.Fatalf("unmarshal: num handles, expected: %d, got: %d", nh, nhActual)
		}
	})
}
