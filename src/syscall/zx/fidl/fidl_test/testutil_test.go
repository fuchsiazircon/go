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
	"syscall/zx/fidl"
)

func makeDefault(typ reflect.Type) fidl.Message {
	if typ.Kind() != reflect.Ptr || typ.Elem().Kind() != reflect.Struct {
		panic(fmt.Sprintf("expecting *struct, actual %s", typ))
	}
	return reflect.New(typ.Elem()).Interface().(fidl.Message)
}

// Note: fidl.Marshal uses the provided buffers to encode and works positionally to allow
// repeated encoding in the same buffer. This function doesn't do that and always starts
// with an empty buffer so tests do not cover the repeated encoding cases.
func encode(context fidl.MarshalerContext, input fidl.Message) ([]byte, []zx.HandleDisposition, error) {
	var respb [zx.ChannelMaxMessageBytes]byte
	for i := range respb {
		respb[i] = 0xaa
	}
	var resphd [zx.ChannelMaxMessageHandles]zx.HandleDisposition
	nb, nh, err := fidl.MarshalWithContext(context, input, respb[:], resphd[:])
	if err != nil {
		return nil, nil, err
	}
	return respb[:nb], resphd[:nh], nil
}

func decode(context fidl.MarshalerContext, typ reflect.Type, b []byte, hi []zx.HandleInfo) (nb int, nh int, msg fidl.Message, err error) {
	msg = makeDefault(typ)
	nb, nh, err = fidl.UnmarshalWithContext2(context, b, hi, msg)
	return nb, nh, msg, err
}

type encodeSuccessCase struct {
	name               string
	context            fidl.MarshalerContext
	input              fidl.Message
	bytes              []byte
	handleDispositions []zx.HandleDisposition
	// This parameter is used so that encodeSuccessCases generated from GIDL
	// ignore handle rights, but manual test cases can still opt to check them.
	// Setting it to true also enables stricter checking of the subtype (see
	// comment below)
	checkRights bool
}

func (ex encodeSuccessCase) check(t *testing.T) {
	t.Run(ex.name+" encode", func(t *testing.T) {
		t.Cleanup(func() {
			for _, hd := range ex.handleDispositions {
				err := handleClose(&hd.Handle)
				switch err := err.(type) {
				case *zx.Error:
					if err.Status == zx.ErrBadHandle {
						continue
					}
				}
				t.Errorf("got handleClose(_) = %v, want %s", err, zx.ErrBadHandle)
			}
		})
		b, hd, err := encode(ex.context, ex.input)
		if err != nil {
			t.Fatalf("failed: %s", err)
		}
		if !bytes.Equal(ex.bytes, b) {
			t.Fatalf("expected %x, got %x", ex.bytes, b)
		}
		if len(ex.handleDispositions) == 0 {
			if len(hd) != 0 {
				t.Fatalf("no handles expected, got %d", len(hd))
			}
		} else if len(ex.handleDispositions) != len(hd) {
			t.Fatalf("expected %d handles, but encode outputed %d handles", len(ex.handleDispositions), len(hd))
		} else {
			if ex.checkRights {
				if !reflect.DeepEqual(ex.handleDispositions, hd) {
					t.Errorf("expected %#v, got %#v", ex.handleDispositions, hd)
				}
			}
		}
	})
}

type decodeSuccessCase struct {
	name        string
	context     fidl.MarshalerContext
	input       fidl.Message
	bytes       []byte
	handleInfos []zx.HandleInfo
}

func (ex decodeSuccessCase) check(t *testing.T) {
	t.Run(ex.name+" decode", func(t *testing.T) {
		t.Cleanup(func() {
			for _, handleInfo := range ex.handleInfos {
				err := handleClose(&handleInfo.Handle)
				switch err := err.(type) {
				case *zx.Error:
					if err.Status == zx.ErrBadHandle {
						continue
					}
				}
				t.Errorf("got handleClose(_) = %v, want %s", err, zx.ErrBadHandle)
			}
		})
		nbActual, nhActual, output, err := decode(ex.context, reflect.TypeOf(ex.input), ex.bytes, ex.handleInfos)
		if err != nil {
			t.Fatalf("failed: %s", err)
		}
		if err := decodedValueDeepEquals(ex.input, output); err != nil {
			t.Fatalf("expected: %#v, got: %#v, reason: %s", ex.input, output, err)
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
	context     fidl.MarshalerContext
	input       fidl.Message
	bytes       []byte
	handleInfos []zx.HandleInfo
	checkRights bool
}

func (ex successCase) check(t *testing.T) {
	var handleDispositions []zx.HandleDisposition
	for _, handleInfo := range ex.handleInfos {
		handleDispositions = append(handleDispositions, zx.HandleDisposition{
			Operation: zx.HandleOpMove,
			Handle:    handleInfo.Handle,
			Type:      handleInfo.Type,
			Rights:    handleInfo.Rights,
			Result:    zx.ErrOk,
		})
	}
	encodeSuccessCase{
		name:               ex.name,
		context:            ex.context,
		input:              ex.input,
		bytes:              ex.bytes,
		handleDispositions: handleDispositions,
		checkRights:        ex.checkRights,
	}.check(t)
	decodeSuccessCase{
		name:        ex.name,
		context:     ex.context,
		input:       ex.input,
		bytes:       ex.bytes,
		handleInfos: ex.handleInfos,
	}.check(t)
}
