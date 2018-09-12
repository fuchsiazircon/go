// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package fidl_test

import (
	"reflect"
	"syscall/zx"
	"testing"

	. "syscall/zx/fidl"
	. "syscall/zx/fidl/bindingstest"
)

func testIdentityWithMarshalNew(t *testing.T, input Payload2, expectSize int, output Payload2) {
	var respb [zx.ChannelMaxMessageBytes]byte
	var resph [zx.ChannelMaxMessageHandles]zx.Handle
	nb, nh, err := MarshalNew(input, respb[:], resph[:])
	if err != nil {
		t.Fatalf("[%T] MarshalNew failed: %s", input, err)
	}
	if nb != expectSize {
		t.Fatalf("[%T] Expected size %d but got %d: %v", input, expectSize, nb, respb[:nb])
	}
	if err := Unmarshal(respb[:nb], resph[:nh], output); err != nil {
		t.Fatalf("[%T] Unmarshal failed: %s", input, err)
	}
	if !reflect.DeepEqual(input, output) {
		t.Fatalf("[%T] Expected: %v, got: %v", input, input, output)
	}
}

func testIdentityWithUnmarshalNew(t *testing.T, input Payload2, expectSize int, output Payload2) {
	var respb [zx.ChannelMaxMessageBytes]byte
	var resph [zx.ChannelMaxMessageHandles]zx.Handle
	nb, nh, err := Marshal(input, respb[:], resph[:])
	if err != nil {
		t.Fatalf("[%T] Marshal failed: %s", input, err)
	}
	if nb != expectSize {
		t.Fatalf("[%T] Expected size %d but got %d: %v", input, expectSize, nb, respb[:nb])
	}
	if err := UnmarshalNew(respb[:nb], resph[:nh], output); err != nil {
		t.Fatalf("[%T] UnmarshalNew failed: %s", input, err)
	}
	if !reflect.DeepEqual(input, output) {
		t.Fatalf("[%T] Expected: %v, got: %v", input, input, output)
	}
}

type example struct {
	input      Payload2
	expectSize int
	output     Payload2
}

func examples() []example {
	return []example{
		{&TestSimple{X: 124}, 8, &TestSimple{}},
		{&TestAlignment1{X: -36, Y: -10, Z: 51}, 8, &TestAlignment1{}},
		{&TestArray1{A: [5]int8{1, 77, 2, 4, 5}}, 8, &TestArray1{}},
		{&TestString1{A: "str", B: nil}, 40, &TestString1{}},
	}
}

func TestCorrectnessMarshalNew(t *testing.T) {
	for _, ex := range examples() {
		testIdentityWithMarshalNew(t, ex.input, ex.expectSize, ex.output)
	}
}

func TestCorrectnessUnmarshalNew(t *testing.T) {
	for _, ex := range examples() {
		testIdentityWithUnmarshalNew(t, ex.input, ex.expectSize, ex.output)
	}
}

func BenchmarkMarshal(b *testing.B) {
	var respb [zx.ChannelMaxMessageBytes]byte
	var resph [zx.ChannelMaxMessageHandles]zx.Handle
	message := &TestAlignment1{X: -36, Y: -10, Z: 51}
	for n := 0; n < b.N; n++ {
		if _, _, err := Marshal(message, respb[:], resph[:]); err != nil {
			b.Fail()
		}
	}
}

func BenchmarkMarshalNew(b *testing.B) {
	var respb [zx.ChannelMaxMessageBytes]byte
	var resph [zx.ChannelMaxMessageHandles]zx.Handle
	message := &TestAlignment1{X: -36, Y: -10, Z: 51}
	for n := 0; n < b.N; n++ {
		if _, _, err := MarshalNew(message, respb[:], resph[:]); err != nil {
			b.Fail()
		}
	}
}

func BenchmarkUnmarshal(b *testing.B) {
	b.StopTimer()
	var respb [zx.ChannelMaxMessageBytes]byte
	var resph [zx.ChannelMaxMessageHandles]zx.Handle
	message := &TestAlignment1{X: -36, Y: -10, Z: 51}
	nb, nh, err := Marshal(message, respb[:], resph[:])
	if err != nil {
		b.Fail()
	}
	output := &TestAlignment1{}
	b.StartTimer()
	for n := 0; n < b.N; n++ {
		if err := Unmarshal(respb[:nb], resph[:nh], output); err != nil {
			b.Fail()
		}
	}
}

func BenchmarkUnmarshalNew(b *testing.B) {
	b.StopTimer()
	var respb [zx.ChannelMaxMessageBytes]byte
	var resph [zx.ChannelMaxMessageHandles]zx.Handle
	message := &TestAlignment1{X: -36, Y: -10, Z: 51}
	nb, nh, err := Marshal(message, respb[:], resph[:])
	if err != nil {
		b.Fail()
	}
	output := &TestAlignment1{}
	b.StartTimer()
	for n := 0; n < b.N; n++ {
		if err := UnmarshalNew(respb[:nb], resph[:nh], output); err != nil {
			b.Fail()
		}
	}
}
