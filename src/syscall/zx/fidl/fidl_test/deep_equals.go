// Copyright 2021 The Fuchsia Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package fidl_test

import (
	"reflect"
	"fmt"
)

// Like reflect.DeepEquals but compares handle type and rights, not the handle value itself.
// Outputs an error instead of a boolean for more detailed difference text.
func DecodedValueDeepEquals(v1, v2 interface{}) error {
	return ReflectDecodedValueDeepEquals(reflect.ValueOf(v1), reflect.ValueOf(v2))
}

func ReflectDecodedValueDeepEquals(v1, v2 reflect.Value) error {
	if v1.Type() != v2.Type() {
		return fmt.Errorf("type mismatch: %v vs %v", v1, v2)
	}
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
			for i := 0; i < v1.Type().Len(); i++ {
				if err := ReflectDecodedValueDeepEquals(v1.Index(i), v2.Index(i)); err != nil {
					return fmt.Errorf("at array index %d: %v", i, err)
				}
			}
		case reflect.Slice:
			if v1.Len() != v2.Len() {
				return fmt.Errorf("vector size mismatch: %v vs %v", v1.Len(), v2.Len())
			}
			for i := 0; i < v1.Len(); i++ {
				if err := ReflectDecodedValueDeepEquals(v1.Index(i), v2.Index(i)); err != nil {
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
			if v2.IsNil {
				return fmt.Errorf("second value is nil but first is not")
			}
			return ReflectDecodedValueDeepEquals(v1.Elem(), v2.Elem())
		case reflect.Struct:
			for i := 0; i < v1.NumField(); i++ {
				if err := ReflectDecodedValueDeepEquals(v1.Field(i), v2.Field(i)); err != nil {
					fmt.Errorf("in %s.%s: %v", v1.Type().Name(), v1.Type().Field(i).Name, err)
				}
			}
		default:
			panic("unhandled kind %v", v1.Kind())
	}
	return nil
}