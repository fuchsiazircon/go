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

type marshalFunc func(Message, []byte, []zx.Handle) (int, int, error)

var marshalFuncs = map[string]marshalFunc{
	"Marshal": marshalFunc(func(input Message, respb []byte, resph []zx.Handle) (int, int, error) {
		return Marshal(input, respb, resph)
	}),
	"MarshalNew": marshalFunc(MarshalNew),
}

type unmarshalFunc func([]byte, []zx.Handle, Message) error

var unmarshalFuncs = map[string]unmarshalFunc{
	"Unmarshal": unmarshalFunc(func(respb []byte, resph []zx.Handle, output Message) error {
		return Unmarshal(respb, resph, output)
	}),
	"UnmarshalNew": unmarshalFunc(UnmarshalNew),
}

type example struct {
	name       string
	input      Message
	expectSize int
	output     Message
}

// examples provides all the test case examples used to verify correctness, and
// benchmark against.
//
// Keep these as a slice to preserve consistent ordering when running.
func examples() []example {
	s := "bye"

	v1 := []int64{-1}
	v2 := []string{"x", "hello"}

	u1 := Union1{}
	u1.SetB(TestSimple{X: 555})

	return []example{
		// simple (to get started)
		{"simple", &TestSimple{X: 124}, 8, &TestSimple{}},
		{"simplebool", &TestSimpleBool{X: true}, 8, &TestSimpleBool{}},

		// alignement
		{"align1", &TestAlignment1{X: -36, Y: -10, Z: 51}, 8, &TestAlignment1{}},
		{"align2", &TestAlignment2{
			A: 1212141,
			B: 908935,
			C: -1,
			D: 125,
			E: -22,
			F: 111,
			G: 1515,
			H: 65535,
			I: 1515,
		}, 24, &TestAlignment2{}},

		// floats
		{"float1", &TestFloat1{A: -36.0}, 8, &TestFloat1{}},
		{"float2", &TestFloat2{A: -1254918271.0}, 8, &TestFloat2{}},
		{"float3", &TestFloat3{A: 1241.1, B: 0.2141, C: 20, D: 0.0}, 32, &TestFloat3{}},

		// arrays
		{"array1", &TestArray1{A: [5]int8{1, 77, 2, 4, 89}}, 8, &TestArray1{}},
		{"array2", &TestArray2{A: -1.0, B: [1]float32{0.2}}, 16, &TestArray2{}},
		{"array3", &TestArray3{
			A: -999,
			B: [3]uint16{11, 12, 13},
			C: 1021,
		}, 24, &TestArray3{}},
		{"array4", &TestArray4{
			A: [9]bool{true, false, false, true, false, true, true, true, true},
		}, 16, &TestArray4{}},

		// strings
		{"string1", &TestString1{A: "str", B: nil}, 40, &TestString1{}},
		{"string2", &TestString2{A: [2]string{"hello", "g"}}, 48, &TestString2{}},
		{"string3", &TestString3{
			A: [2]string{"boop", "g"},
			B: [2]*string{&s, nil},
		}, 88, &TestString3{}},

		// vectors
		{"vector1", &TestVector1{
			A: []int8{1, 2, 3, 4},
			B: nil,
			C: []int32{99},
			D: &v1,
		}, 88, &TestVector1{}},
		{"vector2", &TestVector2{
			A: [2][]int8{{9, -1}, {}},
			B: [][]int8{{-111, 41}, {-1, -1, -1, -1}},
			C: []*[]string{nil, &v2},
		}, 200, &TestVector2{}},

		// structs
		{"union1", &TestUnion1{
			A: u1,
			B: nil,
		}, 24, &TestUnion1{}},
		{"union1-bis", &TestUnion1{
			A: u1,
			B: &u1,
		}, 40, &TestUnion1{}},
		// {"union2", &TestUnion2{
		// 	A: []Union1{u1, u1, u1},
		// 	B: []*Union1{&u1, nil, nil},
		// }, 120, &TestUnion2{}},

		// unions
		// TODO(pascallouis)

		// handles
		// TODO(pascallouis)

		// interfaces
		// TODO(pascallouis)
	}
}

type checker struct {
	marshalFunc
	unmarshalFunc
}

func (c checker) check(t *testing.T, input Message, expectSize int, output Message) {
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
			for _, ex := range examples() {
				t.Run(fmt.Sprintf("%s-%s-%s", mName, uName, ex.name), func(t *testing.T) {
					// defer func() {
					// 	if err := recover(); err != nil {
					// 		t.Fatalf("panicked: %s", err)
					// 	}
					// }()
					c.check(t, ex.input, ex.expectSize, ex.output)
				})
			}
		}
	}
}

func BenchmarkMarshal(b *testing.B) {
	for mName, mFn := range marshalFuncs {
		for _, ex := range examples() {
			b.Run(fmt.Sprintf("%s-%s", mName, ex.name), func(b *testing.B) {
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
		for _, ex := range examples() {
			b.Run(fmt.Sprintf("%s-%s", uName, ex.name), func(b *testing.B) {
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
