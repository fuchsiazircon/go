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
		panic(fmt.Sprintf("expecting *struct, actual %v", typ))
	}
	return reflect.New(typ.Elem()).Interface().(fidl.Message)
}

// Note: fidl.Marshal uses the provided buffers to encode and works positionally to allow
// repeated encoding in the same buffer. This function doesn't do that and always starts
// with an empty buffer so tests do not cover the repeated encoding cases.
func encode(context fidl.MarshalerContext, input fidl.Message) ([]byte, []zx.HandleInfo, error) {
	var respb [zx.ChannelMaxMessageBytes]byte
	for i := range respb {
		respb[i] = 0xaa
	}
	var resphd [zx.ChannelMaxMessageHandles]zx.HandleDisposition
	nb, nh, err := fidl.MarshalWithContext(context, input, respb[:], resphd[:])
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

func decode(context fidl.MarshalerContext, typ reflect.Type, b []byte, hi []zx.HandleInfo) (nb int, nh int, msg fidl.Message, err error) {
	msg = makeDefault(typ)
	nb, nh, err = fidl.UnmarshalWithContext2(context, b, hi, msg)
	return nb, nh, msg, err
}

type encodeSuccessCase struct {
	name        string
	context     fidl.MarshalerContext
	input       fidl.Message
	bytes       []byte
	handleInfos []zx.HandleInfo
	// TODO(fxbug.dev/41920): implement handle rights in GIDL
	// This parameter is used so that encodeSuccessCases generated from GIDL
	// ignore handle rights, but manual test cases can still opt to check them.
	// Setting it to true also enables stricter checking of the subtype (see
	// comment below)
	checkRights bool
}

func (ex encodeSuccessCase) check(t *testing.T) {
	t.Run(ex.name+" encode", func(t *testing.T) {
		t.Cleanup(func() {
			if t.Failed() {
				// encoding failed, so we assume it closed the handles as expected.
				return
			}
			for _, handleInfo := range ex.handleInfos {
				handleClose(&handleInfo.Handle)
			}
		})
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
		} else if len(ex.handleInfos) != len(hi) {
			t.Fatalf("expected %d handles, but encode outputed %d handles", len(ex.handleInfos), len(hi))
		} else {
			if ex.checkRights {
				if !reflect.DeepEqual(ex.handleInfos, hi) {
					t.Errorf("expected %v, got %v", ex.handleInfos, hi)
				}
			}
		}
	})
}

type decodeSuccessCase struct {
	name    string
	context fidl.MarshalerContext
	input   fidl.Message
	bytes   []byte
	// TODO(bprosnitz) This is misnamed and typed. Migrate to handle dispositions.
	handleInfos []zx.HandleInfo
}

func (ex decodeSuccessCase) check(t *testing.T) {
	t.Run(ex.name+" decode", func(t *testing.T) {
		t.Cleanup(func() {
			if t.Failed() {
				// decoding failed, so we assume it closed the handles as expected.
				return
			}
			for _, handleInfo := range ex.handleInfos {
				handleClose(&handleInfo.Handle)
			}
		})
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
	name    string
	context fidl.MarshalerContext
	input   fidl.Message
	bytes   []byte
	// TODO(bprosnitz) This is misnamed and typed. Migrate to handle dispositions.
	handleInfos []zx.HandleInfo
	checkRights bool
}

func (ex successCase) check(t *testing.T) {
	encodeSuccessCase{
		name:        ex.name,
		context:     ex.context,
		input:       ex.input,
		bytes:       ex.bytes,
		handleInfos: ex.handleInfos,
		checkRights: ex.checkRights,
	}.check(t)
	decodeSuccessCase{
		name:        ex.name,
		context:     ex.context,
		input:       ex.input,
		bytes:       ex.bytes,
		handleInfos: ex.handleInfos,
	}.check(t)
}

type encodeFailureCase struct {
	name    string
	context fidl.MarshalerContext
	input   fidl.Message
	code    fidl.ErrorCode
	handles []zx.Handle
}

func (ex encodeFailureCase) check(t *testing.T) {
	t.Run(ex.name, func(t *testing.T) {
		defer handlePanic(t)
		_, _, err := encode(ex.context, ex.input)
		if err == nil {
			t.Fatalf("encoding failure %s expected, but no errors were found", ex.code.String())
		}
		fidlError, ok := err.(fidl.ValidationError)
		if !ok {
			t.Fatalf("wrong error type: got %T, want fidl.ValidationError", err)
		}
		if fidlError.Code() != ex.code {
			t.Fatalf("wrong error code: got %s, want %s", fidlError.Code().String(), ex.code.String())
		}
		for i, handle := range ex.handles {
			if isHandleValid(&handle) {
				t.Errorf("failed to close handle at index #%d: %d", i, handle)
			}
		}
	})
}

type decodeFailureCase struct {
	name        string
	context     fidl.MarshalerContext
	valTyp      reflect.Type
	bytes       []byte
	code        fidl.ErrorCode
	handleInfos []zx.HandleInfo
}

func (ex decodeFailureCase) check(t *testing.T) {
	t.Run(ex.name, func(t *testing.T) {
		defer handlePanic(t)
		_, _, _, err := decode(ex.context, ex.valTyp, ex.bytes, ex.handleInfos)
		if err == nil {
			t.Fatalf("decoding failure %s expected, but no errors were found", ex.code.String())
		}
		fidlError, ok := err.(fidl.ValidationError)
		if !ok {
			t.Fatalf("wrong error type: got %T, want fidl.ValidationError", err)
		}
		if fidlError.Code() != ex.code {
			t.Fatalf("wrong error code: got %s, want %s", fidlError.Code().String(), ex.code.String())
		}
		for i, info := range ex.handleInfos {
			if isHandleValid(&info.Handle) {
				t.Fatalf("failed to close handle at index #%d: %v", i, info)
			}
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

type handleDef struct {
	subtype zx.ObjectType
	rights  zx.Rights
}

// TODO(bprosnitz) Remove this after migrating to createHandlesFromHandleDef.
func createHandles(subtypes []zx.ObjectType) []zx.Handle {
	// calculate the number of handles of each subtype that is needed
	handleCounts := make(map[zx.ObjectType]int)
	for _, subtype := range subtypes {
		handleCounts[subtype]++
	}

	// batch create the handles for each subtype. this makes it possible to
	// use both handles of a pair whenever possible
	handles := make(map[zx.ObjectType][]zx.Handle)
	for subtype, count := range handleCounts {
		switch subtype {
		case zx.ObjectTypeChannel:
			handles[subtype] = makeChannels(count)
		case zx.ObjectTypeEvent:
			handles[subtype] = makeEvents(count)
		default:
			panic(fmt.Sprintf("Unsupported handle subtype %d", subtype))
		}
	}

	// rearrange the created handles into the order specified by the input
	result := make([]zx.Handle, len(subtypes))
	for i, subtype := range subtypes {
		handleCounts[subtype]--
		result[i] = handles[subtype][handleCounts[subtype]]
	}
	return result
}

// createHandles returns a list handles where subtype of result[i] == subtypes[i]
func createHandlesFromHandleDef(defs []handleDef) []zx.Handle {
	// calculate the number of handles of each subtype that is needed
	handleCounts := make(map[zx.ObjectType]int)
	for _, def := range defs {
		handleCounts[def.subtype]++
	}

	// batch create the handles for each subtype. this makes it possible to
	// use both handles of a pair whenever possible
	handles := make(map[zx.ObjectType][]zx.Handle)
	for subtype, count := range handleCounts {
		switch subtype {
		case zx.ObjectTypeChannel:
			handles[subtype] = makeChannels(count)
		case zx.ObjectTypeEvent:
			handles[subtype] = makeEvents(count)
		default:
			panic(fmt.Sprintf("Unsupported handle subtype %d", subtype))
		}
	}

	// rearrange the created handles into the order specified by the input
	result := make([]zx.Handle, len(defs))
	for i, def := range defs {
		subtype := def.subtype
		handleCounts[subtype]--
		var err error
		handle := handles[subtype][handleCounts[subtype]]
		result[i], err = handleReplace(handle, def.rights)
		if err != nil {
			panic(fmt.Sprintf("Error in handle replace: %v", err))
		}
	}
	return result
}

func makeChannels(count int) []zx.Handle {
	channels := make([]zx.Handle, count)
	for i := 0; i < count/2; i++ {
		c1, c2, err := newChannel(0)
		if err != nil {
			panic(err)
		}
		channels[i*2] = zx.Handle(c1)
		channels[i*2+1] = zx.Handle(c2)
	}

	if count%2 == 1 {
		c1, c2, err := newChannel(0)
		if err != nil {
			panic(err)
		}
		channels[count-1] = zx.Handle(c1)
		channelClose(&c2)
	}

	return channels
}

func makeEvents(count int) []zx.Handle {
	events := make([]zx.Handle, count)
	for i := 0; i < count; i++ {
		event, err := newEvent(0)
		if err != nil {
			panic(err)
		}
		events[i] = zx.Handle(event)
	}
	return events
}
