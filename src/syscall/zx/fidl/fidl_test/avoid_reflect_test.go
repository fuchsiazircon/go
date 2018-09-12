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
	name       string
	input      Payload2
	expectSize int
	output     Payload2
}

func examples() []example {
	return []example{
		{"simple", &TestSimple{X: 124}, 8, &TestSimple{}},
		{"align1", &TestAlignment1{X: -36, Y: -10, Z: 51}, 8, &TestAlignment1{}},
		{"array1", &TestArray1{A: [5]int8{1, 77, 2, 4, 5}}, 8, &TestArray1{}},
		{"string1", &TestString1{A: "str", B: nil}, 40, &TestString1{}},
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

type marshalFunc func(Payload2, []byte, []zx.Handle) (int, int, error)

func BenchmarkMarshal(b *testing.B) {
	funcs := []struct {
		name string
		fn   marshalFunc
	}{
		{"Marshal", marshalFunc(func(input Payload2, respb []byte, resph []zx.Handle) (int, int, error) {
			return Marshal(input, respb, resph)
		})},
		{"MarshalNew", marshalFunc(MarshalNew)},
	}
	for _, fn := range funcs {
		for _, ex := range examples() {
			b.Run(fn.name+"-"+ex.name, func(b *testing.B) {
				b.StopTimer()
				var respb [zx.ChannelMaxMessageBytes]byte
				var resph [zx.ChannelMaxMessageHandles]zx.Handle
				b.StartTimer()
				for n := 0; n < b.N; n++ {
					if _, _, err := fn.fn(ex.input, respb[:], resph[:]); err != nil {
						b.Fail()
					}
				}
			})
		}
	}
}

type unmarshalFunc func([]byte, []zx.Handle, Payload2) error

func BenchmarkUnmarshal(b *testing.B) {
	funcs := []struct {
		name string
		fn   unmarshalFunc
	}{
		{"Unmarshal", unmarshalFunc(func(respb []byte, resph []zx.Handle, output Payload2) error {
			return Unmarshal(respb, resph, output)
		})},
		{"UnmarshalNew", unmarshalFunc(UnmarshalNew)},
	}
	for _, fn := range funcs {
		for _, ex := range examples() {
			b.Run(fn.name+"-"+ex.name, func(b *testing.B) {
				b.StopTimer()
				var respb [zx.ChannelMaxMessageBytes]byte
				var resph [zx.ChannelMaxMessageHandles]zx.Handle
				nb, nh, err := Marshal(ex.input, respb[:], resph[:])
				if err != nil {
					b.Fail()
				}
				b.StartTimer()
				for n := 0; n < b.N; n++ {
					if err := fn.fn(respb[:nb], resph[:nh], ex.output); err != nil {
						b.Fail()
					}
				}
			})
		}
	}
}
