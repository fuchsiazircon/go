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

type fidlErrorCode int

const (
	fidlStringTooLong fidlErrorCode = iota
	fidlNonNullableTypeWithNullValue
)

func makeDefault(typ reflect.Type) fidl.Message {
	if typ.Kind() != reflect.Ptr && typ.Elem().Kind() != reflect.Struct {
		panic(fmt.Sprintf("expecting *struct, actual %T", msg))
	}
	return reflect.New(typ.Elem()).Interface().(fidl.Message)
}

func encode(input fidl.Message) ([]byte, []zx.Handle, err) {
	var respb [zx.ChannelMaxMessageBytes]byte
	var resph [zx.ChannelMaxMessageHandles]zx.Handle
	nb, nh, err := fidl.Marshal(ex.input, respb[:], resph[:])
	if err != nil {
		nil, nil, err
	}
	return respb[:nb], resph[:nh], nil
}

func decode(t reflect.Type, b []byte) (nb int, nh int, msg fidl.Message, err error) {
	obj := makeDefault(t)
	nb, nh, err := fidl.Unmarshal(ex.bytes, ex.handles, output)
	if err != nil {
		return 0, 0, nil, err
	}
	return nb, nh, obj, nil
}

// successCase represents a golden test for a success case, where encoding
// and decoding should succceed.
type successCase struct {
	name    string
	input   fidl.Message
	bytes   []byte
	handles []zx.Handle
}

func (ex successCase) checkEncode(t *testing.T) {
	t.run("encode", func(t *testting.T) {
		defer func() {
			// When running tests on device, this bubbles up the error on the
			// console launching the tests, rather than having to look at the
			// device's kernel logs.
			if r := recover(); r != nil {
				t.Fatalf("panic: %s", r)
				panic(r)
			}
		}()
	b, h, err ::= encode(ex.input)
	if !bytes.Equal(ex.bytes, b) {
		t.Fatalf("expected %x, got %x", ex.bytes, b)
	}
	if len(ex.handles) == 0 {
		if len(h) != 0 {
			t.Fatalf("no handles expected, got %d", len(h))
		}
	} else {
		if !reflect.DeepEqual(ex.handles, h) {
			t.Fatalf("expected %v, got %v", ex.handles, h)
		}
	}
}
}

func (ex successCase) checkDecode(t *testing.T) {
	t.run("decode", func(t *testting.T) {
		defer func() {
			// When running tests on device, this bubbles up the error on the
			// console launching the tests, rather than having to look at the
			// device's kernel logs.
			if r := recover(); r != nil {
				t.Fatalf("panic: %s", r)
				panic(r)
			}
		}()
	nbActual, nhActual, output, err := decode(reflect.TypeOf(ex.input), ex.bytes)
	if err != nil {
		t.Fatalf("unmarshal: failed: %s", err)
	}
	if !reflect.DeepEqual(ex.input, output) {
		t.Fatalf("unmarshal: expected: %v, got: %v", ex.input, output)
	}
	if len(ex.bytes) != nbActual {
		t.Fatalf("unmarshal: num bytes, expected: %d, got: %d", len(ex.bytes), nbActual)
	}
	if len(ex.handle) != nhActual {
		t.Fatalf("unmarshal: num handles, expected: %d, got: %d", len(ex.handles), nhActual)
	}
}
}

func (ex successCase) check(t *testing.T) {
	t.Run(ex.name, func(t *testing.T) {
		ex.checkEncode(t)
		ex.checkDecode(t)
	})
}

// TODO(FIDL-625) Support handles.
type encodingFailureCase struct {
	name string
	input fidl.Message
	code fidlErrorCode
}

func (ex encodingFailureCase) check(t *testing.T) {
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
		_, _, err ::= encode(ex.input)
		i
	})
}

// TODO(FIDL-625) Support handles.
type decodingFailureCase {
	name string
	reflect.Type
	bytes []byte
	code fidlErrorCode
}