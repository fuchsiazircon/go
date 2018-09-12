// Copyright 2018 The Fuchsia Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// +build fuchsia

package bindingstest

import (
	"reflect"

	_bindings "syscall/zx/fidl"
)

var _mTestSimpler = _bindings.MustCreateMarshaler(reflect.TypeOf(TestSimple{}))

func (msg *TestSimple) Marshaler() _bindings.Marshaler {
	return _mTestSimpler
}

var _mTestSimpleBool = _bindings.MustCreateMarshaler(reflect.TypeOf(TestSimpleBool{}))

func (msg *TestSimpleBool) Marshaler() _bindings.Marshaler {
	return _mTestSimpleBool
}

var _mTestAlignment1 = _bindings.MustCreateMarshaler(reflect.TypeOf(TestAlignment1{}))

func (msg *TestAlignment1) Marshaler() _bindings.Marshaler {
	return _mTestAlignment1
}

var _mTestAlignment2 = _bindings.MustCreateMarshaler(reflect.TypeOf(TestAlignment2{}))

func (msg *TestAlignment2) Marshaler() _bindings.Marshaler {
	return _mTestAlignment2
}

var _mTestFloat1 = _bindings.MustCreateMarshaler(reflect.TypeOf(TestFloat1{}))

func (msg *TestFloat1) Marshaler() _bindings.Marshaler {
	return _mTestFloat1
}

var _mTestFloat2 = _bindings.MustCreateMarshaler(reflect.TypeOf(TestFloat2{}))

func (msg *TestFloat2) Marshaler() _bindings.Marshaler {
	return _mTestFloat2
}

var _mTestFloat3 = _bindings.MustCreateMarshaler(reflect.TypeOf(TestFloat3{}))

func (msg *TestFloat3) Marshaler() _bindings.Marshaler {
	return _mTestFloat3
}

var _mTestArray1 = _bindings.MustCreateMarshaler(reflect.TypeOf(TestArray1{}))

func (msg *TestArray1) Marshaler() _bindings.Marshaler {
	return _mTestArray1
}

var _mTestArray2 = _bindings.MustCreateMarshaler(reflect.TypeOf(TestArray2{}))

func (msg *TestArray2) Marshaler() _bindings.Marshaler {
	return _mTestArray2
}

var _mTestArray3 = _bindings.MustCreateMarshaler(reflect.TypeOf(TestArray3{}))

func (msg *TestArray3) Marshaler() _bindings.Marshaler {
	return _mTestArray3
}

var _mTestArray4 = _bindings.MustCreateMarshaler(reflect.TypeOf(TestArray4{}))

func (msg *TestArray4) Marshaler() _bindings.Marshaler {
	return _mTestArray4
}

var _mTestString1 = _bindings.MustCreateMarshaler(reflect.TypeOf(TestString1{}))

func (msg *TestString1) Marshaler() _bindings.Marshaler {
	return _mTestString1
}

var _mTestString2 = _bindings.MustCreateMarshaler(reflect.TypeOf(TestString2{}))

func (msg *TestString2) Marshaler() _bindings.Marshaler {
	return _mTestString2
}

var _mTestString3 = _bindings.MustCreateMarshaler(reflect.TypeOf(TestString3{}))

func (msg *TestString3) Marshaler() _bindings.Marshaler {
	return _mTestString3
}

var _mTestUnion1 = _bindings.MustCreateMarshaler(reflect.TypeOf(TestUnion1{}))

func (msg *TestUnion1) Marshaler() _bindings.Marshaler {
	return _mTestUnion1
}

// var _mTestUnion2 = _bindings.MustCreateMarshaler(reflect.TypeOf(TestUnion2{}))
//
// func (msg *TestUnion2) Marshaler() _bindings.Marshaler {
// 	return _mTestUnion2
// }
