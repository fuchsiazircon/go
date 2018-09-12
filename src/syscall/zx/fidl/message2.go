// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package fidl

type Kind uint

const (
	kInvalid Kind = iota
	kInt8
	kInt64
	kUint32
	kStruct
	kArray
	kString
	kOptString
)

// Assert that all value types properly implement the Payload2 interface.
var _ = []Payload2{
	Int8{},
	Int64{},
	Uint32{},
	Struct{},
	Array{},
	String{},
	OptString{},

	Base{},
}

type Int8 struct {
	Base
	X *int8
}

func (_ Int8) Kind() Kind {
	return kInt8
}

func (v Int8) Int() int64 {
	return int64(*v.X)
}

func (v Int8) SetInt(x int64) {
	*v.X = int8(x)
}

type Int64 struct {
	Base
	X *int64
}

func (_ Int64) Kind() Kind {
	return kInt64
}

func (v Int64) Int() int64 {
	return *v.X
}

func (v Int64) SetInt(x int64) {
	*v.X = x
}

type Uint32 struct {
	Base
	X *uint32
}

func (_ Uint32) Kind() Kind {
	return kUint32
}

func (v Uint32) Uint() uint64 {
	return uint64(*v.X)
}

func (v Uint32) SetUint(x uint64) {
	*v.X = uint32(x)
}

type Struct struct {
	Base
}

func (_ Struct) Kind() Kind {
	return kStruct
}

type Array struct {
	Base
}

func (_ Array) Kind() Kind {
	return kArray
}

type String struct {
	Base
	S       *string
	MaxSize uint64
}

func (_ String) Kind() Kind {
	return kString
}

func (v String) GetMaxSize() uint64 {
	return v.MaxSize
}

func (v String) GetString() string {
	return *v.S
}

func (v String) SetString(s string) {
	*v.S = s
}

type OptString struct {
	Base
	S       **string
	MaxSize uint64
}

func (_ OptString) Kind() Kind {
	return kOptString
}

func (v OptString) IsNil() bool {
	return *v.S == nil
}

func (v OptString) SetNil() {
	*v.S = nil
}

func (v OptString) OptElem() Payload2 {
	return String{S: *v.S, MaxSize: v.MaxSize}
}

type Base struct{}

func (_ Base) InlineSize() int {
	panic("must be overidden")
}

func (_ Base) InlineAlignment() int {
	panic("must be overidden")
}

func (_ Base) Kind() Kind {
	panic("must be overidden")
}

func (_ Base) Int() int64 {
	panic("must be overidden")
}

func (_ Base) SetInt(int64) {
	panic("must be overidden")
}

func (_ Base) Uint() uint64 {
	panic("must be overidden")
}

func (_ Base) SetUint(uint64) {
	panic("must be overidden")
}

func (_ Base) Fields() []Payload2 {
	panic("must be overidden")
}

func (_ Base) NumField() int {
	panic("must be overidden")
}

func (_ Base) Field(index int) Payload2 {
	panic("must be overidden")
}

func (_ Base) Len() int {
	panic("must be overidden")
}

func (_ Base) ElemKind() Kind {
	panic("must be overidden")
}

func (_ Base) Elem(i int) Payload2 {
	panic("must be overidden")
}

func (_ Base) IsNil() bool {
	panic("must be overidden")
}

func (_ Base) SetNil() {
	panic("must be overidden")
}

func (_ Base) OptElem() Payload2 {
	panic("must be overidden")
}

func (_ Base) GetString() string {
	panic("must be overidden")
}

func (_ Base) SetString(s string) {
	panic("must be overidden")
}

func (_ Base) GetMaxSize() uint64 {
	panic("must be overidden")
}

func (_ Base) Marshaler() Marshaler {
	panic("would not exist, prototype 2 only")
}

type Payload2 interface {
	// prototype 1
	Payload

	Kind() Kind

	Int() int64
	SetInt(int64)

	Uint() uint64
	SetUint(uint64)

	NumField() int
	Field(index int) Payload2

	Len() int
	ElemKind() Kind
	Elem(i int) Payload2

	IsNil() bool
	SetNil()
	OptElem() Payload2

	GetString() string
	SetString(s string)

	GetMaxSize() uint64

	// prototype 2
	Marshaler() Marshaler // TODO combine InlineSize into this?
}
