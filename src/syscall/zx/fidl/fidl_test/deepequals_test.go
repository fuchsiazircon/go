// Copyright 2021 The Fuchsia Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package fidl_test

import (
	"fmt"
	"reflect"
	"syscall/zx"
)

// Like reflect.DeepEquals but compares handle type and rights, not the handle value itself.
// Outputs an error instead of a boolean for more detailed difference text.
func decodedValueDeepEquals(v1, v2 interface{}) error {
	return reflectDecodedValueDeepEquals(reflect.ValueOf(v1), reflect.ValueOf(v2))
}

func reflectDecodedValueDeepEquals(v1, v2 reflect.Value) error {
	if v1.Type() != v2.Type() {
		return fmt.Errorf("type mismatch: %v vs %v", v1, v2)
	}

	if isHandle(v1, v2) {
		// TODO(fxbug.dev/71765) Check handle type and rights.
		// Currently, in decodeSuccess tests, one of the handles is valid (with
		// replaced rights) and the other is invalid (it came from the same
		// original handle but was closed by the replace).
		// It should be possible to check handle rights and type, for instance
		// by creating different handles in the value with the correct type and
		// rights and comparing.
		return nil
	}

	typ := v1.Type()
	switch v1.Kind() {
	case reflect.Bool:
		if v1.Bool() != v2.Bool() {
			return fmt.Errorf("bool value mismatch: %v vs %v", v1.Bool(), v2.Bool())
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if v1.Int() != v2.Int() {
			return fmt.Errorf("integer value mismatch: %v vs %v", v1.Int(), v2.Int())
		}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		if v1.Uint() != v2.Uint() {
			return fmt.Errorf("unsigned integer value mismatch: %v vs %v", v1.Uint(), v2.Uint())
		}
	case reflect.Float32, reflect.Float64:
		if v1.Float() != v2.Float() {
			return fmt.Errorf("float value mismatch: %v vs %v", v1.Float(), v2.Float())
		}
	case reflect.String:
		if v1.String() != v2.String() {
			return fmt.Errorf("string value mismatch: %v vs %v", v1.String(), v2.String())
		}
	case reflect.Array:
		for i := 0; i < typ.Len(); i++ {
			if err := reflectDecodedValueDeepEquals(v1.Index(i), v2.Index(i)); err != nil {
				return fmt.Errorf("at array index %d: %v", i, err)
			}
		}
	case reflect.Slice:
		if v1.Len() != v2.Len() {
			return fmt.Errorf("vector size mismatch: %v vs %v", v1.Len(), v2.Len())
		}
		for i := 0; i < v1.Len(); i++ {
			if err := reflectDecodedValueDeepEquals(v1.Index(i), v2.Index(i)); err != nil {
				return fmt.Errorf("at vector index %d: %v", i, err)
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
				return fmt.Errorf("in %s.%s: %v", typ.Name(), typ.Field(i).Name, err)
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
			valV2 := v1.MapIndex(keyV1)
			if valV2 == (reflect.Value{}) {
				return fmt.Errorf("map key not found")
			}
			if err := reflectDecodedValueDeepEquals(valV1, valV2); err != nil {
				return fmt.Errorf("in map: %v", err)
			}
		}
	default:
		panic(fmt.Sprintf("unhandled kind %v", v1.Kind()))
	}
	return nil
}

var handleType reflect.Type = reflect.TypeOf(zx.Handle(0))

func isHandle(v1, v2 reflect.Value) bool {
	// Note: ClientEnd and ServerEnd have channel rights and type so normal equality is fine.
	if v1.Type() == handleType {
		return  true
	} else {
		typPtr := reflect.PtrTo(v1.Type())
		if m, ok := typPtr.MethodByName("Handle"); ok {
			if m.Type.NumIn() == 1 && m.Type.In(0) == typPtr &&
				m.Type.NumOut() == 1 && m.Type.Out(0) == reflect.PtrTo(handleType) {
				return true
			}
		}
	}
	return false
}
