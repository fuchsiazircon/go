// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package fidl_test

import (
	"fmt"
	"reflect"
	"syscall/zx"
	"testing"

	. "syscall/zx/fidl"
	. "syscall/zx/fidl/bindingstest"
)

type marshalFunc func(Payload2, []byte, []zx.Handle) (int, int, error)

var marshalFuncs = map[string]marshalFunc{
	"Marshal": marshalFunc(func(input Payload2, respb []byte, resph []zx.Handle) (int, int, error) {
		return Marshal(input, respb, resph)
	}),
	"MarshalNew1": marshalFunc(MarshalNew1),
	"MarshalNew2": marshalFunc(MarshalNew2),
}

type unmarshalFunc func([]byte, []zx.Handle, Payload2) error

var unmarshalFuncs = map[string]unmarshalFunc{
	"Unmarshal": unmarshalFunc(func(respb []byte, resph []zx.Handle, output Payload2) error {
		return Unmarshal(respb, resph, output)
	}),
	"UnmarshalNew1": unmarshalFunc(UnmarshalNew1),
	"UnmarshalNew2": unmarshalFunc(UnmarshalNew2),
}

type example struct {
	input      Payload2
	expectSize int
	output     Payload2
}

func examples() map[string]example {
	return map[string]example{
		"simple":  {&TestSimple{X: 124}, 8, &TestSimple{}},
		"align1":  {&TestAlignment1{X: -36, Y: -10, Z: 51}, 8, &TestAlignment1{}},
		"array1":  {&TestArray1{A: [5]int8{1, 77, 2, 4, 89}}, 8, &TestArray1{}},
		"string1": {&TestString1{A: "str", B: nil}, 40, &TestString1{}},
	}
}

type checker struct {
	marshalFunc
	unmarshalFunc
}

func (c checker) check(t *testing.T, input Payload2, expectSize int, output Payload2) {
	var respb [zx.ChannelMaxMessageBytes]byte
	var resph [zx.ChannelMaxMessageHandles]zx.Handle
	nb, nh, err := c.marshalFunc(input, respb[:], resph[:])
	if err != nil {
		t.Fatalf("marshal: failed: %s", err)
	}
	if nb != expectSize {
		t.Fatalf("marshal: expected size %d but got %d: %v", expectSize, nb, respb[:nb])
	}
	if err := c.unmarshalFunc(respb[:nb], resph[:nh], output); err != nil {
		t.Fatalf("unmarshal: failed: %s", err)
	}
	if !reflect.DeepEqual(input, output) {
		t.Fatalf("unmarshal: expected: %v, got: %v", input, output)
	}
}

func TestCorrectness(t *testing.T) {
	for mName, mFn := range marshalFuncs {
		for uName, uFn := range unmarshalFuncs {
			c := checker{mFn, uFn}
			for exName, ex := range examples() {
				t.Run(fmt.Sprintf("%s-%s-%s", mName, uName, exName), func(t *testing.T) {
					c.check(t, ex.input, ex.expectSize, ex.output)
				})
			}
		}
	}
}

func BenchmarkMarshal(b *testing.B) {
	for mName, mFn := range marshalFuncs {
		for exName, ex := range examples() {
			b.Run(fmt.Sprintf("%s-%s", mName, exName), func(b *testing.B) {
				b.StopTimer()
				var respb [zx.ChannelMaxMessageBytes]byte
				var resph [zx.ChannelMaxMessageHandles]zx.Handle
				b.StartTimer()
				for n := 0; n < b.N; n++ {
					if _, _, err := mFn(ex.input, respb[:], resph[:]); err != nil {
						b.Fail()
					}
				}
			})
		}
	}
}

func BenchmarkUnmarshal(b *testing.B) {
	for uName, uFn := range unmarshalFuncs {
		for exName, ex := range examples() {
			b.Run(fmt.Sprintf("%s-%s", uName, exName), func(b *testing.B) {
				b.StopTimer()
				var respb [zx.ChannelMaxMessageBytes]byte
				var resph [zx.ChannelMaxMessageHandles]zx.Handle
				nb, nh, err := Marshal(ex.input, respb[:], resph[:])
				if err != nil {
					b.Fail()
				}
				b.StartTimer()
				for n := 0; n < b.N; n++ {
					if err := uFn(respb[:nb], resph[:nh], ex.output); err != nil {
						b.Fail()
					}
				}
			})
		}
	}
}
