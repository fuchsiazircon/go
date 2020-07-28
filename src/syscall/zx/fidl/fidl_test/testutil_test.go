// Copyright 2019 The Fuchsia Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package fidl_test

import (
	"bytes"
	"fmt"
	"reflect"
	"testing"

	"syscall/zx"
	"syscall/zx/fidl/fidl"
	"syscall/zx/fidl/fidl_encoding"
	"syscall/zx/fidl/fidl_error"
)

func init() {
	fidl_encoding.SetInterfaceRequestType(reflect.TypeOf(fidl.InterfaceRequest{}))
	fidl_encoding.SetProxyType(reflect.TypeOf(fidl.ChannelProxy{}))
}

func makeDefault(typ reflect.Type) fidl_encoding.Message {
	if typ.Kind() != reflect.Ptr || typ.Elem().Kind() != reflect.Struct {
		panic(fmt.Sprintf("expecting *struct, actual %v", typ))
	}
	return reflect.New(typ.Elem()).Interface().(fidl_encoding.Message)
}

// Note: fidl_encoding.Marshal uses the provided buffers to encode and works positionally to allow
// repeated encoding in the same buffer. This function doesn't do that and always starts
// with an empty buffer so tests do not cover the repeated encoding cases.
func encode(context fidl_encoding.MarshalerContext, input fidl_encoding.Message) ([]byte, []zx.HandleInfo, error) {
	var respb [zx.ChannelMaxMessageBytes]byte
	for i := range respb {
		respb[i] = 0xaa
	}
	var resphd [zx.ChannelMaxMessageHandles]zx.HandleDisposition
	nb, nh, err := fidl_encoding.MarshalWithContext(context, input, respb[:], resphd[:])
	if err != nil {
		return nil, nil, err
	}
	var resphi [zx.ChannelMaxMessageHandles]zx.HandleInfo
	for i := 0; i < nh; i++ {
		resphi[i] = zx.HandleInfo{
			Handle: resphd[i].Handle,
			Rights: resphd[i].Rights,
			Type:   resphd[i].Type,
		}
	}
	return respb[:nb], resphi[:nh], nil
}

func decode(context fidl_encoding.MarshalerContext, typ reflect.Type, b []byte, hi []zx.HandleInfo) (nb int, nh int, msg fidl_encoding.Message, err error) {
	msg = makeDefault(typ)
	nb, nh, err = fidl_encoding.UnmarshalWithContext(context, b, hi, msg)
	return nb, nh, msg, err
}

type encodeSuccessCase struct {
	name        string
	context     fidl_encoding.MarshalerContext
	input       fidl_encoding.Message
	bytes       []byte
	handleInfos []zx.HandleInfo
}

func (ex encodeSuccessCase) check(t *testing.T) {
	t.Run(ex.name+" encode", func(t *testing.T) {
		defer handlePanic(t)
		b, hi, err := encode(ex.context, ex.input)
		if err != nil {
			t.Fatalf("failed: %s", err)
		}
		if !bytes.Equal(ex.bytes, b) {
			t.Fatalf("expected %x, got %x", ex.bytes, b)
		}
		if len(ex.handleInfos) == 0 {
			if len(hi) != 0 {
				t.Fatalf("no handles expected, got %d", len(hi))
			}
		} else {
			if !reflect.DeepEqual(ex.handleInfos, hi) {
				t.Fatalf("expected %v, got %v", ex.handleInfos, hi)
			}
		}
	})
}

type decodeSuccessCase struct {
	name        string
	context     fidl_encoding.MarshalerContext
	input       fidl_encoding.Message
	bytes       []byte
	handleInfos []zx.HandleInfo
}

func (ex decodeSuccessCase) check(t *testing.T) {
	t.Run(ex.name+" decode", func(t *testing.T) {
		defer handlePanic(t)
		nbActual, nhActual, output, err := decode(ex.context, reflect.TypeOf(ex.input), ex.bytes, ex.handleInfos)
		if err != nil {
			t.Fatalf("failed: %s", err)
		}
		if !reflect.DeepEqual(ex.input, output) {
			t.Fatalf("expected: %v, got: %v", ex.input, output)
		}
		if len(ex.bytes) != nbActual {
			t.Fatalf("num bytes, expected: %d, got: %d", len(ex.bytes), nbActual)
		}
		if len(ex.handleInfos) != nhActual {
			t.Fatalf("num handles, expected: %d, got: %d", len(ex.handleInfos), nhActual)
		}
	})
}

// Represents a success case where both encode and decode should succeed.
type successCase struct {
	name        string
	context     fidl_encoding.MarshalerContext
	input       fidl_encoding.Message
	bytes       []byte
	handleInfos []zx.HandleInfo
}

func (ex successCase) check(t *testing.T) {
	encodeSuccessCase{
		name:        ex.name,
		context:     ex.context,
		input:       ex.input,
		bytes:       ex.bytes,
		handleInfos: ex.handleInfos,
	}.check(t)
	decodeSuccessCase{
		name:        ex.name,
		context:     ex.context,
		input:       ex.input,
		bytes:       ex.bytes,
		handleInfos: ex.handleInfos,
	}.check(t)
}

// TODO(FIDL-625) Support handles.
type encodeFailureCase struct {
	name    string
	context fidl_encoding.MarshalerContext
	input   fidl_encoding.Message
	code    fidl_error.ErrorCode
}

func (ex encodeFailureCase) check(t *testing.T) {
	t.Run(ex.name, func(t *testing.T) {
		defer handlePanic(t)
		_, _, err := encode(ex.context, ex.input)
		if err == nil {
			t.Fatalf("encoding failure %s expected, but no errors were found", ex.code.String())
		}
		fidlError, ok := err.(fidl_error.ValidationError)
		if !ok {
			t.Fatalf("wrong error type: got %T, want fidl_error.ValidationError", err)
		}
		if fidlError.Code() != ex.code {
			t.Fatalf("wrong error code: got %s, want %s", fidlError.Code().String(), ex.code.String())
		}
	})
}

// TODO(FIDL-625) Support handles.
type decodeFailureCase struct {
	name    string
	context fidl_encoding.MarshalerContext
	valTyp  reflect.Type
	bytes   []byte
	code    fidl_error.ErrorCode
}

func (ex decodeFailureCase) check(t *testing.T) {
	t.Run(ex.name, func(t *testing.T) {
		defer handlePanic(t)
		_, _, _, err := decode(ex.context, ex.valTyp, ex.bytes, nil)
		if err == nil {
			t.Fatalf("decoding failure %s expected, but no errors were found", ex.code.String())
		}
		fidlError, ok := err.(fidl_error.ValidationError)
		if !ok {
			t.Fatalf("wrong error type: got %T, want fidl_error.ValidationError", err)
		}
		if fidlError.Code() != ex.code {
			t.Fatalf("wrong error code: got %s, want %s", fidlError.Code().String(), ex.code.String())
		}
	})
}

func handlePanic(t *testing.T) {
	// When running tests on device, this bubbles up the error on the
	// console launching the tests, rather than having to look at the
	// device's kernel logs.
	if r := recover(); r != nil {
		t.Fatalf("panic: %s", r)
		panic(r)
	}
}
