// Copyright 2018 The Fuchsia Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// +build fuchsia

package bindingstest

import (
	"reflect"

	_bindings "syscall/zx/fidl"
)

// TestSimple

var _TestSimplerMarshaler = _bindings.MustCreateMarshaler(reflect.TypeOf(TestSimple{}))

func (msg *TestSimple) Marshaler() _bindings.Marshaler {
	// panic(fmt.Sprintf("%+v", _TestSimplerMarshaler))
	return _TestSimplerMarshaler
}

// TestAlignment1

var _TestAlignment1Marshaler = _bindings.MustCreateMarshaler(reflect.TypeOf(TestAlignment1{}))

func (msg *TestAlignment1) Marshaler() _bindings.Marshaler {
	// panic(fmt.Sprintf("%+v", _TestSimplerMarshaler))
	return _TestAlignment1Marshaler
}

// TestArray1

var _TestArray1Marshaler = _bindings.MustCreateMarshaler(reflect.TypeOf(TestArray1{}))

func (msg *TestArray1) Marshaler() _bindings.Marshaler {
	// panic(fmt.Sprintf("%+v", _TestArray1Marshaler))
	return _TestArray1Marshaler
}

// TestString1

var _TestString1Marshaler = _bindings.MustCreateMarshaler(reflect.TypeOf(TestString1{}))

func (msg *TestString1) Marshaler() _bindings.Marshaler {
	// panic(fmt.Sprintf("%+v", _TestArray1Marshaler))
	return _TestString1Marshaler
}
