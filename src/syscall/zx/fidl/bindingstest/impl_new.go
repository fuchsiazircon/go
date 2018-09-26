// Copyright 2018 The Fuchsia Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// +build fuchsia

package bindingstest

import (
	_bindings "syscall/zx/fidl"
)

var _mTestSimple = _bindings.MustCreateMarshaler(TestSimple{})

func (msg *TestSimple) Marshaler() _bindings.Marshaler {
	return _mTestSimple
}

var _mTestSimpleBool = _bindings.MustCreateMarshaler(TestSimpleBool{})

func (msg *TestSimpleBool) Marshaler() _bindings.Marshaler {
	return _mTestSimpleBool
}

var _mTestAlignment1 = _bindings.MustCreateMarshaler(TestAlignment1{})

func (msg *TestAlignment1) Marshaler() _bindings.Marshaler {
	return _mTestAlignment1
}

var _mTestAlignment2 = _bindings.MustCreateMarshaler(TestAlignment2{})

func (msg *TestAlignment2) Marshaler() _bindings.Marshaler {
	return _mTestAlignment2
}

var _mTestFloat1 = _bindings.MustCreateMarshaler(TestFloat1{})

func (msg *TestFloat1) Marshaler() _bindings.Marshaler {
	return _mTestFloat1
}

var _mTestFloat2 = _bindings.MustCreateMarshaler(TestFloat2{})

func (msg *TestFloat2) Marshaler() _bindings.Marshaler {
	return _mTestFloat2
}

var _mTestFloat3 = _bindings.MustCreateMarshaler(TestFloat3{})

func (msg *TestFloat3) Marshaler() _bindings.Marshaler {
	return _mTestFloat3
}

var _mTestArray1 = _bindings.MustCreateMarshaler(TestArray1{})

func (msg *TestArray1) Marshaler() _bindings.Marshaler {
	return _mTestArray1
}

var _mTestArray2 = _bindings.MustCreateMarshaler(TestArray2{})

func (msg *TestArray2) Marshaler() _bindings.Marshaler {
	return _mTestArray2
}

var _mTestArray3 = _bindings.MustCreateMarshaler(TestArray3{})

func (msg *TestArray3) Marshaler() _bindings.Marshaler {
	return _mTestArray3
}

var _mTestArray4 = _bindings.MustCreateMarshaler(TestArray4{})

func (msg *TestArray4) Marshaler() _bindings.Marshaler {
	return _mTestArray4
}

var _mTestString1 = _bindings.MustCreateMarshaler(TestString1{})

func (msg *TestString1) Marshaler() _bindings.Marshaler {
	return _mTestString1
}

var _mTestString2 = _bindings.MustCreateMarshaler(TestString2{})

func (msg *TestString2) Marshaler() _bindings.Marshaler {
	return _mTestString2
}

var _mTestString3 = _bindings.MustCreateMarshaler(TestString3{})

func (msg *TestString3) Marshaler() _bindings.Marshaler {
	return _mTestString3
}

var _mTestVector1 = _bindings.MustCreateMarshaler(TestVector1{})

func (msg *TestVector1) Marshaler() _bindings.Marshaler {
	return _mTestVector1
}

var _mTestVector2 = _bindings.MustCreateMarshaler(TestVector2{})

func (msg *TestVector2) Marshaler() _bindings.Marshaler {
	return _mTestVector2
}

var _mTestStruct1 = _bindings.MustCreateMarshaler(TestStruct1{})

func (msg *TestStruct1) Marshaler() _bindings.Marshaler {
	return _mTestStruct1
}

var _mTestStruct2 = _bindings.MustCreateMarshaler(TestStruct2{})

func (msg *TestStruct2) Marshaler() _bindings.Marshaler {
	return _mTestStruct2
}

var _mTestUnion1 = _bindings.MustCreateMarshaler(TestUnion1{})

func (msg *TestUnion1) Marshaler() _bindings.Marshaler {
	return _mTestUnion1
}

var _mTestUnion2 = _bindings.MustCreateMarshaler(TestUnion2{})

func (msg *TestUnion2) Marshaler() _bindings.Marshaler {
	return _mTestUnion2
}

var _mTestHandle1 = _bindings.MustCreateMarshaler(TestHandle1{})

func (msg *TestHandle1) Marshaler() _bindings.Marshaler {
	return _mTestHandle1
}

var _mTestHandle2 = _bindings.MustCreateMarshaler(TestHandle2{})

func (msg *TestHandle2) Marshaler() _bindings.Marshaler {
	return _mTestHandle2
}

var _mTestInterface1 = _bindings.MustCreateMarshaler(TestInterface1{})

func (msg *TestInterface1) Marshaler() _bindings.Marshaler {
	return _mTestInterface1
}

var _mTestFuchsiaIoReadAtResponse = _bindings.MustCreateMarshaler(TestFuchsiaIoReadAtResponse{})

func (msg *TestFuchsiaIoReadAtResponse) Marshaler() _bindings.Marshaler {
	return _mTestFuchsiaIoReadAtResponse
}

var _mTestFuchsiaIoWriteAtRequest = _bindings.MustCreateMarshaler(TestFuchsiaIoWriteAtRequest{})

func (msg *TestFuchsiaIoWriteAtRequest) Marshaler() _bindings.Marshaler {
	return _mTestFuchsiaIoWriteAtRequest
}

var _mTest1EchoRequest = _bindings.MustCreateMarshaler(Test1EchoRequest{})

func (msg *Test1EchoRequest) Marshaler() _bindings.Marshaler {
	return _mTest1EchoRequest
}

var _mTest1EchoResponse = _bindings.MustCreateMarshaler(Test1EchoResponse{})

func (msg *Test1EchoResponse) Marshaler() _bindings.Marshaler {
	return _mTest1EchoResponse
}

var _mTest1SurpriseResponse = _bindings.MustCreateMarshaler(Test1SurpriseResponse{})

func (msg *Test1SurpriseResponse) Marshaler() _bindings.Marshaler {
	return _mTest1SurpriseResponse
}
