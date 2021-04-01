// Copyright 2021 The Fuchsia Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package fidl_test

import (
	"fmt"
	"reflect"
	"syscall/zx"
	"testing"
)

// Like reflect.DeepEquals but compares handle type and rights, not the handle value itself.
// Outputs an error instead of a boolean for more detailed difference text.
func decodedValueDeepEquals(v1, v2 interface{}) error {
	return reflectDecodedValueDeepEquals(reflect.ValueOf(v1), reflect.ValueOf(v2))
}

func reflectDecodedValueDeepEquals(v1, v2 reflect.Value) error {
	if v1.Type() != v2.Type() {
		return fmt.Errorf("type mismatch: %s vs %s", v1, v2)
	}

	typ := v1.Type()
	if isHandle(typ) {
		if err := handleEquals(toHandle(v1), toHandle(v2)); err != nil {
			return err
		}
		return nil
	}

	switch v1.Kind() {
	case reflect.Bool:
		if v1.Bool() != v2.Bool() {
			return fmt.Errorf("bool value mismatch: %t vs %t", v1.Bool(), v2.Bool())
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if v1.Int() != v2.Int() {
			return fmt.Errorf("integer value mismatch: %d vs %d", v1.Int(), v2.Int())
		}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		if v1.Uint() != v2.Uint() {
			return fmt.Errorf("unsigned integer value mismatch: %d vs %d", v1.Uint(), v2.Uint())
		}
	case reflect.Float32, reflect.Float64:
		if v1.Float() != v2.Float() {
			return fmt.Errorf("float value mismatch: %f vs %f", v1.Float(), v2.Float())
		}
	case reflect.String:
		if v1.String() != v2.String() {
			return fmt.Errorf("string value mismatch: %s vs %s", v1.String(), v2.String())
		}
	case reflect.Array:
		for i := 0; i < typ.Len(); i++ {
			if err := reflectDecodedValueDeepEquals(v1.Index(i), v2.Index(i)); err != nil {
				return fmt.Errorf("at array index %d: %s", i, err)
			}
		}
	case reflect.Slice:
		if v1.Len() != v2.Len() {
			return fmt.Errorf("vector size mismatch: %d vs %d", v1.Len(), v2.Len())
		}
		for i := 0; i < v1.Len(); i++ {
			if err := reflectDecodedValueDeepEquals(v1.Index(i), v2.Index(i)); err != nil {
				return fmt.Errorf("at vector index %d: %s", i, err)
			}
		}
	case reflect.Interface, reflect.Ptr:
		if v1.IsNil() {
			if v2.IsNil() {
				return nil
			}
			return fmt.Errorf("first value is nil but second is not")
		}
		if v2.IsNil() {
			return fmt.Errorf("second value is nil but first is not")
		}
		return reflectDecodedValueDeepEquals(v1.Elem(), v2.Elem())
	case reflect.Struct:
		for i := 0; i < v1.NumField(); i++ {
			if err := reflectDecodedValueDeepEquals(v1.Field(i), v2.Field(i)); err != nil {
				return fmt.Errorf("in %s.%s: %s", typ.Name(), typ.Field(i).Name, err)
			}
		}
	case reflect.Map:
		keysV1 := v1.MapKeys()
		keysV2 := v2.MapKeys()
		if len(keysV1) != len(keysV2) {
			return fmt.Errorf("map key count mismatch")
		}
		for _, keyV1 := range keysV1 {
			valV1 := v1.MapIndex(keyV1)
			valV2 := v2.MapIndex(keyV1)
			if valV2 == (reflect.Value{}) {
				return fmt.Errorf("map key not found")
			}
			if err := reflectDecodedValueDeepEquals(valV1, valV2); err != nil {
				return fmt.Errorf("in map: %s", err)
			}
		}
	default:
		panic(fmt.Sprintf("unhandled kind %s", v1.Kind()))
	}
	return nil
}

var handleType reflect.Type = reflect.TypeOf(zx.Handle(0))

func isHandle(typ reflect.Type) bool {
	// Note: ClientEnd and ServerEnd have channel rights and type so normal equality is fine.
	if typ == handleType {
		return true
	}
	typPtr := reflect.PtrTo(typ)
	if m, ok := typPtr.MethodByName("Handle"); ok {
		if m.Type.NumIn() == 1 && m.Type.In(0) == typPtr &&
			m.Type.NumOut() == 1 && m.Type.Out(0) == reflect.PtrTo(handleType) {
			return true
		}
	}
	return false
}
func toHandle(v reflect.Value) zx.Handle {
	if v.Type() == handleType {
		return v.Interface().(zx.Handle)
	}
	if _, ok := reflect.PtrTo(v.Type()).MethodByName("Handle"); ok {
		nv := reflect.New(v.Type())
		nv.Elem().Set(v)
		return *(nv.MethodByName("Handle").Call(nil)[0].Interface().(*zx.Handle))
	}
	panic("toHandle called on non-handle type")
}

func TestDecodedValueDeepEqualsTrue(t *testing.T) {
	type TestStruct struct {
		A int
		b string
		C string
	}
	vals := []interface{}{
		true,
		int32(0),
		uint32(0),
		0.0,
		"",
		"hi",
		[]int{},
		[]int{1, 2},
		[0]int{},
		[2]int{1, 2},
		map[string]int{},
		map[interface{}]interface{}{"a": 1, 4: "x", nil: 1},
		TestStruct{A: 1, b: "b", C: "c"},
		&TestStruct{A: 1, b: "b", C: "c"},
		zx.Handle(1),
		zx.Event(1),
	}
	for _, val := range vals {
		if err := decodedValueDeepEquals(val, val); err != nil {
			t.Errorf("equality failed on %v: %s", val, err)
		}
	}
}

func TestDecodedValueDeepEqualsFalse(t *testing.T) {
	type TestStruct struct {
		A int
		b string
		C string
	}
	type testCase struct {
		first  interface{}
		second interface{}
	}
	testCases := []testCase{
		{true, false},
		{int32(0), int32(1)},
		{uint32(0), uint32(1)},
		{0.0, 1.0},
		{"", "x"},
		{"hi", "hg"},
		{[]int{}, []int{1}},
		{[]int{1, 2}, []int{1, 3}},
		{[0]int{}, [1]int{}},
		{[2]int{1, 2}, [2]int{1, 3}},
		{map[string]int{}, map[string]int{"a": 1}},
		{map[interface{}]int{"a": 1}, map[interface{}]int{"b": 1}},
		{map[interface{}]int{"a": 1}, map[interface{}]int{"a": 2}},
		{TestStruct{C: "A"}, TestStruct{C: "a"}},
		{TestStruct{b: "A"}, TestStruct{b: "a"}},
		// TODO(fxbug.dev/71765) Re-enable when handle rights and type are checked.
		// {zx.Handle(1), zx.Handle(2)},
		// {zx.Event(1), zx.Event(2)},

		// Type equality:
		{uint32(1), uint16(1)},
		{zx.Handle(1), zx.Event(1)},
		{[]int{}, []uint{}},
	}
	for _, test := range testCases {
		if err := decodedValueDeepEquals(test.first, test.second); err == nil {
			t.Errorf("expected %v and %v to be unequal", test.first, test.second)
		}
	}
}
