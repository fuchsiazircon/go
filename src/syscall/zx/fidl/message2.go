// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package fidl

type Kind uint

const (
	// MVP for TestAlignment1
	kInvalid Kind = iota
	kInt8
	kUint32
	kStruct
)

type Int8 int64

func (_ Int8) InlineSize() int {
	panic("unused")
}

func (_ Int8) InlineAlignment() int {
	panic("unused")
}

func (v Int8) Int() int64 {
	return int64(v)
}

func (_ Int8) Uint() uint64 {
	panic("disallowed on non-uint kind")
}

func (_ Int8) Fields() []Payload2 {
	panic("disallowed on non-struct kind")
}

func (_ Int8) FieldNum() int {
	panic("unused")
}

func (_ Int8) Field(index int) Payload2 {
	panic("unused")
}

func (_ Int8) Kind() Kind {
	return kInt8
}

type Uint32 uint64

func (_ Uint32) InlineSize() int {
	panic("unused")
}

func (_ Uint32) InlineAlignment() int {
	panic("unused")
}

func (_ Uint32) Int() int64 {
	panic("disallowed on non-int kind")
}

func (v Uint32) Uint() uint64 {
	return uint64(v)
}

func (_ Uint32) Fields() []Payload2 {
	panic("disallowed on non-struct kind")
}

func (_ Uint32) FieldNum() int {
	panic("unused")
}

func (_ Uint32) Field(index int) Payload2 {
	panic("unused")
}

func (_ Uint32) Kind() Kind {
	return kUint32
}

type Struct struct{}

func (_ Struct) InlineSize() int {
	panic("must be overriden")
}

func (_ Struct) InlineAlignment() int {
	panic("must be overriden")
}

func (_ Struct) Int() int64 {
	panic("disallowed on non-int kind")
}

func (v Struct) Uint() uint64 {
	panic("disallowed on non-uint kind")
}

func (_ Struct) Fields() []Payload2 {
	panic("must be overriden")
}

func (_ Struct) FieldNum() int {
	panic("must be overriden")
}

func (_ Struct) Field(index int) Payload2 {
	panic("must be overriden")
}

func (_ Struct) Kind() Kind {
	return kStruct
}

// Assert that all value types properly implement the Payload2 interface.
var _ = []Payload2{
	Int8(0),
	Uint32(0),
	Struct{},
}

// type Payload2Impl struct {
// 	TheSize      int
// 	TheAlignment int
// 	TheKind      Kind
// 	TheInt       int64
// 	TheUint      uint64
// 	TheFields    []Payload2
// }
//
// var _ Payload2 = Payload2Impl{}
//
// func (impl Payload2Impl) Kind() Kind {
// 	return impl.TheKind
// }
//
// func (impl Payload2Impl) InlineSize() int {
// 	return impl.TheSize
// }
//
// func (impl Payload2Impl) InlineAlignment() int {
// 	return impl.TheAlignment
// }
//
// func (impl Payload2Impl) Int() int64 {
// 	if impl.TheKind != kInt8 {
// 		panic("should not call Int on non-int")
// 	}
// 	return impl.TheInt
// }
//
// func (impl Payload2Impl) Uint() uint64 {
// 	if impl.TheKind != kUint32 {
// 		panic("should not call Uint on non-uint")
// 	}
// 	return impl.TheUint
// }
//
// func (impl Payload2Impl) Fields() []Payload2 {
// 	if impl.TheKind != kStruct {
// 		panic("should not call Fields on non-struct")
// 	}
// 	return impl.TheFields
// }

type Payload2 interface {
	// TODO explore combining size & alignement
	Payload

	Kind() Kind

	// Int() only valid if Kind == int8, int16, etc.
	Int() int64

	// Uint() only valid if Kind == uint8, uint16, etc.
	Uint() uint64

	// Fields only valid if Kind == Struct
	Fields() []Payload2

	FieldNum() int

	Field(index int) Payload2
}

// TODO(pascallouis): We'd want to export a struct rather than an interface
type Encoder interface {
}

// Assert that encoder implements the Encoder interface.
var _ Encoder = &encoder{}
