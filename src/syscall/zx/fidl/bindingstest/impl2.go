// Copyright 2018 The Fuchsia Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// +build fuchsia

package bindingstest

import (
	"math"

	_bindings "syscall/zx/fidl"
)

// TestSimple

func (msg *TestSimple) NumField() int {
	return 1
}

func (msg *TestSimple) Field(index int) _bindings.Payload2 {
	switch index {
	case 0:
		return _bindings.Int64{X: &msg.X}
	default:
		panic("out-of-bounds")
	}
}

// TestAlignment1

func (msg *TestAlignment1) NumField() int {
	return 3
}

func (msg *TestAlignment1) Field(index int) _bindings.Payload2 {
	switch index {
	case 0:
		return _bindings.Int8{X: &msg.X}
	case 1:
		return _bindings.Int8{X: &msg.Y}
	case 2:
		return _bindings.Uint32{X: &msg.Z}
	default:
		panic("out-of-bounds")
	}
}

// TestArray1

func (msg *TestArray1) NumField() int {
	return 1
}

func (msg *TestArray1) Field(index int) _bindings.Payload2 {
	switch index {
	case 0:
		return Array5Int8{A: &msg.A}
	default:
		panic("out-of-bounds")
	}
}

type Array5Int8 struct {
	_bindings.Array
	A *[5]int8
}

func (_ Array5Int8) Len() int {
	return 5
}

func (_ Array5Int8) ElemKind() _bindings.Kind {
	return _bindings.Int8{}.Kind() // hack
}

func (msg Array5Int8) Elem(i int) _bindings.Payload2 {
	return _bindings.Int8{X: &msg.A[i]}
}

// TestString1

func (msg *TestString1) NumField() int {
	return 2
}

func (msg *TestString1) Field(index int) _bindings.Payload2 {
	switch index {
	case 0:
		return _bindings.String{S: &msg.A, MaxSize: math.MaxUint64}
	case 1:
		return _bindings.OptString{S: &msg.B, MaxSize: math.MaxUint64}
	default:
		panic("out-of-bounds")
	}
}
