// Copyright 2019 The Fuchsia Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
//
// GENERATED FILE: Do not edit!
//
// To rebuild this file, invoke third_party/go/regen-fidl.

// +build fuchsia

package conformance

import (
	_zx "syscall/zx"
	_bindings "syscall/zx/fidl"
)

type EnumUint32 uint32

const (
	EnumUint32Member EnumUint32 = 842084399
)

func (x EnumUint32) String() string {
	switch x {
	case 842084399:
		return "Member"
	}
	return "Unknown"
}

type EnumUint8 uint8

const (
	EnumUint8Member EnumUint8 = 8
)

func (x EnumUint8) String() string {
	switch x {
	case 8:
		return "Member"
	}
	return "Unknown"
}

type BitsUint32 uint32

const (
	BitsUint32MemberLow1 BitsUint32 = 1
	BitsUint32MemberLow2 BitsUint32 = 2
	BitsUint32MemberHig1 BitsUint32 = 268435456
	BitsUint32MemberHig2 BitsUint32 = 536870912
)

func (x BitsUint32) String() string {
	switch x {
	case 1:
		return "MemberLow1"
	case 2:
		return "MemberLow2"
	case 268435456:
		return "MemberHig1"
	case 536870912:
		return "MemberHig2"
	}
	return "Unknown"
}

type BitsUint8 uint8

const (
	BitsUint8Member BitsUint8 = 8
)

func (x BitsUint8) String() string {
	switch x {
	case 8:
		return "Member"
	}
	return "Unknown"
}

type ThreeByte struct {
	_     struct{} `fidl:"s,3,1" fidl_size_v1:"3" fidl_alignment_v1:"1" fidl_size_v1_no_ee:"3" fidl_alignment_v1_no_ee:"1"`
	Elem1 uint8    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Elem2 uint8    `fidl:"1" fidl_offset_v1:"1" fidl_offset_v1_no_ee:"1"`
	Elem3 uint8    `fidl:"2" fidl_offset_v1:"2" fidl_offset_v1_no_ee:"2"`
}

var _mThreeByte = _bindings.CreateLazyMarshaler(ThreeByte{})

func (msg *ThreeByte) Marshaler() _bindings.Marshaler {
	return _mThreeByte
}

type FiveByte struct {
	_     struct{} `fidl:"s,8,4" fidl_size_v1:"8" fidl_alignment_v1:"4" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"4"`
	Elem1 uint32   `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Elem2 uint8    `fidl:"4" fidl_offset_v1:"4" fidl_offset_v1_no_ee:"4"`
}

var _mFiveByte = _bindings.CreateLazyMarshaler(FiveByte{})

func (msg *FiveByte) Marshaler() _bindings.Marshaler {
	return _mFiveByte
}

type ThreeByteInStruct struct {
	_     struct{}  `fidl:"s,9,1" fidl_size_v1:"9" fidl_alignment_v1:"1" fidl_size_v1_no_ee:"9" fidl_alignment_v1_no_ee:"1"`
	Elem1 ThreeByte `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Elem2 ThreeByte `fidl:"3" fidl_offset_v1:"3" fidl_offset_v1_no_ee:"3"`
	Elem3 ThreeByte `fidl:"6" fidl_offset_v1:"6" fidl_offset_v1_no_ee:"6"`
}

var _mThreeByteInStruct = _bindings.CreateLazyMarshaler(ThreeByteInStruct{})

func (msg *ThreeByteInStruct) Marshaler() _bindings.Marshaler {
	return _mThreeByteInStruct
}

type FiveByteInStruct struct {
	_     struct{} `fidl:"s,24,4" fidl_size_v1:"24" fidl_alignment_v1:"4" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"4"`
	Elem1 FiveByte `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Elem2 FiveByte `fidl:"8" fidl_offset_v1:"8" fidl_offset_v1_no_ee:"8"`
	Elem3 FiveByte `fidl:"16" fidl_offset_v1:"16" fidl_offset_v1_no_ee:"16"`
}

var _mFiveByteInStruct = _bindings.CreateLazyMarshaler(FiveByteInStruct{})

func (msg *FiveByteInStruct) Marshaler() _bindings.Marshaler {
	return _mFiveByteInStruct
}

type ThreeByteInVector struct {
	_     struct{}    `fidl:"s,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	Elems []ThreeByte `fidl:"0," fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mThreeByteInVector = _bindings.CreateLazyMarshaler(ThreeByteInVector{})

func (msg *ThreeByteInVector) Marshaler() _bindings.Marshaler {
	return _mThreeByteInVector
}

type FiveByteInVector struct {
	_     struct{}   `fidl:"s,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	Elems []FiveByte `fidl:"0," fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mFiveByteInVector = _bindings.CreateLazyMarshaler(FiveByteInVector{})

func (msg *FiveByteInVector) Marshaler() _bindings.Marshaler {
	return _mFiveByteInVector
}

type ThreeByteInArray struct {
	_     struct{}     `fidl:"s,9,1" fidl_size_v1:"9" fidl_alignment_v1:"1" fidl_size_v1_no_ee:"9" fidl_alignment_v1_no_ee:"1"`
	Elems [3]ThreeByte `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mThreeByteInArray = _bindings.CreateLazyMarshaler(ThreeByteInArray{})

func (msg *ThreeByteInArray) Marshaler() _bindings.Marshaler {
	return _mThreeByteInArray
}

type FiveByteInArray struct {
	_     struct{}    `fidl:"s,24,4" fidl_size_v1:"24" fidl_alignment_v1:"4" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"4"`
	Elems [3]FiveByte `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mFiveByteInArray = _bindings.CreateLazyMarshaler(FiveByteInArray{})

func (msg *FiveByteInArray) Marshaler() _bindings.Marshaler {
	return _mFiveByteInArray
}

type StructWithInt struct {
	_ struct{} `fidl:"s,4,4" fidl_size_v1:"4" fidl_alignment_v1:"4" fidl_size_v1_no_ee:"4" fidl_alignment_v1_no_ee:"4"`
	X int32    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mStructWithInt = _bindings.CreateLazyMarshaler(StructWithInt{})

func (msg *StructWithInt) Marshaler() _bindings.Marshaler {
	return _mStructWithInt
}

type StructWithArrays struct {
	_                 struct{}          `fidl:"s,120,8" fidl_size_v1:"120" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"120" fidl_alignment_v1_no_ee:"8"`
	ArrInt            [2]int32          `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	ArrString         [2]string         `fidl:"8," fidl_offset_v1:"8" fidl_offset_v1_no_ee:"8"`
	ArrNullableString [2]*string        `fidl:"40," fidl_offset_v1:"40" fidl_offset_v1_no_ee:"40"`
	ArrStruct         [2]StructWithInt  `fidl:"72" fidl_offset_v1:"72" fidl_offset_v1_no_ee:"72"`
	ArrNullableStruct [2]*StructWithInt `fidl:"80" fidl_offset_v1:"80" fidl_offset_v1_no_ee:"80"`
	ArrArrInt         [2][3]int32       `fidl:"96" fidl_offset_v1:"96" fidl_offset_v1_no_ee:"96"`
}

var _mStructWithArrays = _bindings.CreateLazyMarshaler(StructWithArrays{})

func (msg *StructWithArrays) Marshaler() _bindings.Marshaler {
	return _mStructWithArrays
}

type StructWithVectors struct {
	_                 struct{}         `fidl:"s,112,8" fidl_size_v1:"112" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"112" fidl_alignment_v1_no_ee:"8"`
	VecEmpty          []int32          `fidl:"0," fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	VecInt            []int32          `fidl:"16," fidl_offset_v1:"16" fidl_offset_v1_no_ee:"16"`
	VecString         []string         `fidl:"32,," fidl_offset_v1:"32" fidl_offset_v1_no_ee:"32"`
	VecNullableString []*string        `fidl:"48,," fidl_offset_v1:"48" fidl_offset_v1_no_ee:"48"`
	VecStruct         []StructWithInt  `fidl:"64," fidl_offset_v1:"64" fidl_offset_v1_no_ee:"64"`
	VecNullableStruct []*StructWithInt `fidl:"80," fidl_offset_v1:"80" fidl_offset_v1_no_ee:"80"`
	VecVecInt         [][]int32        `fidl:"96,," fidl_offset_v1:"96" fidl_offset_v1_no_ee:"96"`
}

var _mStructWithVectors = _bindings.CreateLazyMarshaler(StructWithVectors{})

func (msg *StructWithVectors) Marshaler() _bindings.Marshaler {
	return _mStructWithVectors
}

type TestXUnionInTable struct {
	_     struct{}      `fidl:"s,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	Value XUnionInTable `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mTestXUnionInTable = _bindings.CreateLazyMarshaler(TestXUnionInTable{})

func (msg *TestXUnionInTable) Marshaler() _bindings.Marshaler {
	return _mTestXUnionInTable
}

type InterfaceConfig struct {
	_               struct{}        `fidl:"s,48,8" fidl_size_v1:"40" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"40" fidl_alignment_v1_no_ee:"8"`
	Name            string          `fidl:"0," fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	IpAddressConfig IpAddressConfig `fidl:"16" fidl_offset_v1:"16" fidl_offset_v1_no_ee:"16"`
}

var _mInterfaceConfig = _bindings.CreateLazyMarshaler(InterfaceConfig{})

func (msg *InterfaceConfig) Marshaler() _bindings.Marshaler {
	return _mInterfaceConfig
}

type TestAddEthernetDeviceRequest struct {
	_                   struct{}        `fidl:"s,72,8" fidl_size_v1:"64" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"64" fidl_alignment_v1_no_ee:"8"`
	TopologicalPath     string          `fidl:"0," fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Config              InterfaceConfig `fidl:"16" fidl_offset_v1:"16" fidl_offset_v1_no_ee:"16"`
	ThisShouldBeAHandle uint32          `fidl:"64" fidl_offset_v1:"56" fidl_offset_v1_no_ee:"56"`
}

var _mTestAddEthernetDeviceRequest = _bindings.CreateLazyMarshaler(TestAddEthernetDeviceRequest{})

func (msg *TestAddEthernetDeviceRequest) Marshaler() _bindings.Marshaler {
	return _mTestAddEthernetDeviceRequest
}

type NodeAttributes struct {
	_                struct{} `fidl:"s,56,8" fidl_size_v1:"56" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"56" fidl_alignment_v1_no_ee:"8"`
	Mode             uint32   `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Id               uint64   `fidl:"8" fidl_offset_v1:"8" fidl_offset_v1_no_ee:"8"`
	ContentSize      uint64   `fidl:"16" fidl_offset_v1:"16" fidl_offset_v1_no_ee:"16"`
	StorageSize      uint64   `fidl:"24" fidl_offset_v1:"24" fidl_offset_v1_no_ee:"24"`
	LinkCount        uint64   `fidl:"32" fidl_offset_v1:"32" fidl_offset_v1_no_ee:"32"`
	CreationTime     uint64   `fidl:"40" fidl_offset_v1:"40" fidl_offset_v1_no_ee:"40"`
	ModificationTime uint64   `fidl:"48" fidl_offset_v1:"48" fidl_offset_v1_no_ee:"48"`
}

var _mNodeAttributes = _bindings.CreateLazyMarshaler(NodeAttributes{})

func (msg *NodeAttributes) Marshaler() _bindings.Marshaler {
	return _mNodeAttributes
}

type FileGetAttrResponse struct {
	_          struct{}       `fidl:"s,64,8" fidl_size_v1:"64" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"64" fidl_alignment_v1_no_ee:"8"`
	S          int32          `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Attributes NodeAttributes `fidl:"8" fidl_offset_v1:"8" fidl_offset_v1_no_ee:"8"`
}

var _mFileGetAttrResponse = _bindings.CreateLazyMarshaler(FileGetAttrResponse{})

func (msg *FileGetAttrResponse) Marshaler() _bindings.Marshaler {
	return _mFileGetAttrResponse
}

type StructWithOptionals struct {
	_   struct{}               `fidl:"s,104,8" fidl_size_v1:"128" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"128" fidl_alignment_v1_no_ee:"8"`
	S   EmptyStruct            `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	S2  *EmptyStruct           `fidl:"8" fidl_offset_v1:"8" fidl_offset_v1_no_ee:"8"`
	T   TableWithEmptyStruct   `fidl:"16" fidl_offset_v1:"16" fidl_offset_v1_no_ee:"16"`
	Xu  XUnionWithEmptyStruct  `fidl:"32" fidl_offset_v1:"32" fidl_offset_v1_no_ee:"32"`
	Xu2 *XUnionWithEmptyStruct `fidl:"56" fidl_offset_v1:"56" fidl_offset_v1_no_ee:"56"`
	U   UnionWithEmptyStruct   `fidl:"80" fidl_offset_v1:"80" fidl_offset_v1_no_ee:"80"`
	U2  *UnionWithEmptyStruct  `fidl:"96" fidl_offset_v1:"104" fidl_offset_v1_no_ee:"104"`
}

var _mStructWithOptionals = _bindings.CreateLazyMarshaler(StructWithOptionals{})

func (msg *StructWithOptionals) Marshaler() _bindings.Marshaler {
	return _mStructWithOptionals
}

type MyBool struct {
	_     struct{} `fidl:"s,1,1" fidl_size_v1:"1" fidl_alignment_v1:"1" fidl_size_v1_no_ee:"1" fidl_alignment_v1_no_ee:"1"`
	Value bool     `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mMyBool = _bindings.CreateLazyMarshaler(MyBool{})

func (msg *MyBool) Marshaler() _bindings.Marshaler {
	return _mMyBool
}

type MyByte struct {
	_     struct{} `fidl:"s,1,1" fidl_size_v1:"1" fidl_alignment_v1:"1" fidl_size_v1_no_ee:"1" fidl_alignment_v1_no_ee:"1"`
	Value uint8    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mMyByte = _bindings.CreateLazyMarshaler(MyByte{})

func (msg *MyByte) Marshaler() _bindings.Marshaler {
	return _mMyByte
}

type MyInt8 struct {
	_     struct{} `fidl:"s,1,1" fidl_size_v1:"1" fidl_alignment_v1:"1" fidl_size_v1_no_ee:"1" fidl_alignment_v1_no_ee:"1"`
	Value int8     `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mMyInt8 = _bindings.CreateLazyMarshaler(MyInt8{})

func (msg *MyInt8) Marshaler() _bindings.Marshaler {
	return _mMyInt8
}

type MyInt16 struct {
	_     struct{} `fidl:"s,2,2" fidl_size_v1:"2" fidl_alignment_v1:"2" fidl_size_v1_no_ee:"2" fidl_alignment_v1_no_ee:"2"`
	Value int16    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mMyInt16 = _bindings.CreateLazyMarshaler(MyInt16{})

func (msg *MyInt16) Marshaler() _bindings.Marshaler {
	return _mMyInt16
}

type MyInt32 struct {
	_     struct{} `fidl:"s,4,4" fidl_size_v1:"4" fidl_alignment_v1:"4" fidl_size_v1_no_ee:"4" fidl_alignment_v1_no_ee:"4"`
	Value int32    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mMyInt32 = _bindings.CreateLazyMarshaler(MyInt32{})

func (msg *MyInt32) Marshaler() _bindings.Marshaler {
	return _mMyInt32
}

type MyInt64 struct {
	_     struct{} `fidl:"s,8,8" fidl_size_v1:"8" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"8"`
	Value int64    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mMyInt64 = _bindings.CreateLazyMarshaler(MyInt64{})

func (msg *MyInt64) Marshaler() _bindings.Marshaler {
	return _mMyInt64
}

type MyUint8 struct {
	_     struct{} `fidl:"s,1,1" fidl_size_v1:"1" fidl_alignment_v1:"1" fidl_size_v1_no_ee:"1" fidl_alignment_v1_no_ee:"1"`
	Value uint8    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mMyUint8 = _bindings.CreateLazyMarshaler(MyUint8{})

func (msg *MyUint8) Marshaler() _bindings.Marshaler {
	return _mMyUint8
}

type MyUint16 struct {
	_     struct{} `fidl:"s,2,2" fidl_size_v1:"2" fidl_alignment_v1:"2" fidl_size_v1_no_ee:"2" fidl_alignment_v1_no_ee:"2"`
	Value uint16   `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mMyUint16 = _bindings.CreateLazyMarshaler(MyUint16{})

func (msg *MyUint16) Marshaler() _bindings.Marshaler {
	return _mMyUint16
}

type MyUint32 struct {
	_     struct{} `fidl:"s,4,4" fidl_size_v1:"4" fidl_alignment_v1:"4" fidl_size_v1_no_ee:"4" fidl_alignment_v1_no_ee:"4"`
	Value uint32   `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mMyUint32 = _bindings.CreateLazyMarshaler(MyUint32{})

func (msg *MyUint32) Marshaler() _bindings.Marshaler {
	return _mMyUint32
}

type MyUint64 struct {
	_     struct{} `fidl:"s,8,8" fidl_size_v1:"8" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"8"`
	Value uint64   `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mMyUint64 = _bindings.CreateLazyMarshaler(MyUint64{})

func (msg *MyUint64) Marshaler() _bindings.Marshaler {
	return _mMyUint64
}

type MyFloat32 struct {
	_     struct{} `fidl:"s,4,4" fidl_size_v1:"4" fidl_alignment_v1:"4" fidl_size_v1_no_ee:"4" fidl_alignment_v1_no_ee:"4"`
	Value float32  `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mMyFloat32 = _bindings.CreateLazyMarshaler(MyFloat32{})

func (msg *MyFloat32) Marshaler() _bindings.Marshaler {
	return _mMyFloat32
}

type MyFloat64 struct {
	_     struct{} `fidl:"s,8,8" fidl_size_v1:"8" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"8"`
	Value float64  `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mMyFloat64 = _bindings.CreateLazyMarshaler(MyFloat64{})

func (msg *MyFloat64) Marshaler() _bindings.Marshaler {
	return _mMyFloat64
}

type Length2StringWrapper struct {
	_             struct{} `fidl:"s,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	Length2String string   `fidl:"0,2" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mLength2StringWrapper = _bindings.CreateLazyMarshaler(Length2StringWrapper{})

func (msg *Length2StringWrapper) Marshaler() _bindings.Marshaler {
	return _mLength2StringWrapper
}

type StringWrapper struct {
	_   struct{} `fidl:"s,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	Str string   `fidl:"0," fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mStringWrapper = _bindings.CreateLazyMarshaler(StringWrapper{})

func (msg *StringWrapper) Marshaler() _bindings.Marshaler {
	return _mStringWrapper
}

type EmptyStruct struct {
	_ struct{} `fidl:"s,1,1" fidl_size_v1:"1" fidl_alignment_v1:"1" fidl_size_v1_no_ee:"1" fidl_alignment_v1_no_ee:"1"`
}

var _mEmptyStruct = _bindings.CreateLazyMarshaler(EmptyStruct{})

func (msg *EmptyStruct) Marshaler() _bindings.Marshaler {
	return _mEmptyStruct
}

type EmptyStructSandwich struct {
	_      struct{}    `fidl:"s,40,8" fidl_size_v1:"40" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"40" fidl_alignment_v1_no_ee:"8"`
	Before string      `fidl:"0," fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Es     EmptyStruct `fidl:"16" fidl_offset_v1:"16" fidl_offset_v1_no_ee:"16"`
	After  string      `fidl:"24," fidl_offset_v1:"24" fidl_offset_v1_no_ee:"24"`
}

var _mEmptyStructSandwich = _bindings.CreateLazyMarshaler(EmptyStructSandwich{})

func (msg *EmptyStructSandwich) Marshaler() _bindings.Marshaler {
	return _mEmptyStructSandwich
}

type Uint8Uint16Uint32Uint64 struct {
	_  struct{} `fidl:"s,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	F1 uint8    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	F2 uint16   `fidl:"2" fidl_offset_v1:"2" fidl_offset_v1_no_ee:"2"`
	F3 uint32   `fidl:"4" fidl_offset_v1:"4" fidl_offset_v1_no_ee:"4"`
	F4 uint64   `fidl:"8" fidl_offset_v1:"8" fidl_offset_v1_no_ee:"8"`
}

var _mUint8Uint16Uint32Uint64 = _bindings.CreateLazyMarshaler(Uint8Uint16Uint32Uint64{})

func (msg *Uint8Uint16Uint32Uint64) Marshaler() _bindings.Marshaler {
	return _mUint8Uint16Uint32Uint64
}

type Uint64Uint32Uint16Uint8 struct {
	_  struct{} `fidl:"s,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	F1 uint64   `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	F2 uint32   `fidl:"8" fidl_offset_v1:"8" fidl_offset_v1_no_ee:"8"`
	F3 uint16   `fidl:"12" fidl_offset_v1:"12" fidl_offset_v1_no_ee:"12"`
	F4 uint8    `fidl:"14" fidl_offset_v1:"14" fidl_offset_v1_no_ee:"14"`
}

var _mUint64Uint32Uint16Uint8 = _bindings.CreateLazyMarshaler(Uint64Uint32Uint16Uint8{})

func (msg *Uint64Uint32Uint16Uint8) Marshaler() _bindings.Marshaler {
	return _mUint64Uint32Uint16Uint8
}

type StructOfSimpleTable struct {
	_     struct{}    `fidl:"s,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	Table SimpleTable `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mStructOfSimpleTable = _bindings.CreateLazyMarshaler(StructOfSimpleTable{})

func (msg *StructOfSimpleTable) Marshaler() _bindings.Marshaler {
	return _mStructOfSimpleTable
}

type SimpleTableThenUint64 struct {
	_      struct{}    `fidl:"s,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	Table  SimpleTable `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Number uint64      `fidl:"16" fidl_offset_v1:"16" fidl_offset_v1_no_ee:"16"`
}

var _mSimpleTableThenUint64 = _bindings.CreateLazyMarshaler(SimpleTableThenUint64{})

func (msg *SimpleTableThenUint64) Marshaler() _bindings.Marshaler {
	return _mSimpleTableThenUint64
}

type StructOfTableWithStringAndVector struct {
	_     struct{}                 `fidl:"s,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	Table TableWithStringAndVector `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mStructOfTableWithStringAndVector = _bindings.CreateLazyMarshaler(StructOfTableWithStringAndVector{})

func (msg *StructOfTableWithStringAndVector) Marshaler() _bindings.Marshaler {
	return _mStructOfTableWithStringAndVector
}

type StructOfReverseOrdinalTable struct {
	_     struct{}            `fidl:"s,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	Table ReverseOrdinalTable `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mStructOfReverseOrdinalTable = _bindings.CreateLazyMarshaler(StructOfReverseOrdinalTable{})

func (msg *StructOfReverseOrdinalTable) Marshaler() _bindings.Marshaler {
	return _mStructOfReverseOrdinalTable
}

type TransactionHeader struct {
	_           struct{} `fidl:"s,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	TxId        uint32   `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Flags       [3]uint8 `fidl:"4" fidl_offset_v1:"4" fidl_offset_v1_no_ee:"4"`
	MagicNumber uint8    `fidl:"7" fidl_offset_v1:"7" fidl_offset_v1_no_ee:"7"`
	Ordinal     uint64   `fidl:"8" fidl_offset_v1:"8" fidl_offset_v1_no_ee:"8"`
}

var _mTransactionHeader = _bindings.CreateLazyMarshaler(TransactionHeader{})

func (msg *TransactionHeader) Marshaler() _bindings.Marshaler {
	return _mTransactionHeader
}

type StructSize16Align8 struct {
	_  struct{} `fidl:"s,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	F1 uint64   `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	F2 uint64   `fidl:"8" fidl_offset_v1:"8" fidl_offset_v1_no_ee:"8"`
}

var _mStructSize16Align8 = _bindings.CreateLazyMarshaler(StructSize16Align8{})

func (msg *StructSize16Align8) Marshaler() _bindings.Marshaler {
	return _mStructSize16Align8
}

type Sandwich1 struct {
	_        struct{}         `fidl:"s,16,4" fidl_size_v1:"40" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"40" fidl_alignment_v1_no_ee:"8"`
	Before   uint32           `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	TheUnion UnionSize8Align4 `fidl:"4" fidl_offset_v1:"8" fidl_offset_v1_no_ee:"8"`
	After    uint32           `fidl:"12" fidl_offset_v1:"32" fidl_offset_v1_no_ee:"32"`
}

var _mSandwich1 = _bindings.CreateLazyMarshaler(Sandwich1{})

func (msg *Sandwich1) Marshaler() _bindings.Marshaler {
	return _mSandwich1
}

type Sandwich1Message struct {
	_      struct{}          `fidl:"s,32,8" fidl_size_v1:"56" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"56" fidl_alignment_v1_no_ee:"8"`
	Header TransactionHeader `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Body   Sandwich1         `fidl:"16" fidl_offset_v1:"16" fidl_offset_v1_no_ee:"16"`
}

var _mSandwich1Message = _bindings.CreateLazyMarshaler(Sandwich1Message{})

func (msg *Sandwich1Message) Marshaler() _bindings.Marshaler {
	return _mSandwich1Message
}

type Sandwich1WithOptUnion struct {
	_        struct{}          `fidl:"s,24,8" fidl_size_v1:"40" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"40" fidl_alignment_v1_no_ee:"8"`
	Before   uint32            `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	OptUnion *UnionSize8Align4 `fidl:"8" fidl_offset_v1:"8" fidl_offset_v1_no_ee:"8"`
	After    uint32            `fidl:"16" fidl_offset_v1:"32" fidl_offset_v1_no_ee:"32"`
}

var _mSandwich1WithOptUnion = _bindings.CreateLazyMarshaler(Sandwich1WithOptUnion{})

func (msg *Sandwich1WithOptUnion) Marshaler() _bindings.Marshaler {
	return _mSandwich1WithOptUnion
}

type Sandwich2 struct {
	_        struct{}          `fidl:"s,20,4" fidl_size_v1:"40" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"40" fidl_alignment_v1_no_ee:"8"`
	Before   uint32            `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	TheUnion UnionSize12Align4 `fidl:"4" fidl_offset_v1:"8" fidl_offset_v1_no_ee:"8"`
	After    uint32            `fidl:"16" fidl_offset_v1:"32" fidl_offset_v1_no_ee:"32"`
}

var _mSandwich2 = _bindings.CreateLazyMarshaler(Sandwich2{})

func (msg *Sandwich2) Marshaler() _bindings.Marshaler {
	return _mSandwich2
}

type Sandwich3 struct {
	_        struct{}          `fidl:"s,40,8" fidl_size_v1:"40" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"40" fidl_alignment_v1_no_ee:"8"`
	Before   uint32            `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	TheUnion UnionSize24Align8 `fidl:"8" fidl_offset_v1:"8" fidl_offset_v1_no_ee:"8"`
	After    uint32            `fidl:"32" fidl_offset_v1:"32" fidl_offset_v1_no_ee:"32"`
}

var _mSandwich3 = _bindings.CreateLazyMarshaler(Sandwich3{})

func (msg *Sandwich3) Marshaler() _bindings.Marshaler {
	return _mSandwich3
}

type Sandwich4 struct {
	_        struct{}          `fidl:"s,44,4" fidl_size_v1:"40" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"40" fidl_alignment_v1_no_ee:"8"`
	Before   uint32            `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	TheUnion UnionSize36Align4 `fidl:"4" fidl_offset_v1:"8" fidl_offset_v1_no_ee:"8"`
	After    uint32            `fidl:"40" fidl_offset_v1:"32" fidl_offset_v1_no_ee:"32"`
}

var _mSandwich4 = _bindings.CreateLazyMarshaler(Sandwich4{})

func (msg *Sandwich4) Marshaler() _bindings.Marshaler {
	return _mSandwich4
}

type Sandwich4Message struct {
	_      struct{}          `fidl:"s,64,8" fidl_size_v1:"56" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"56" fidl_alignment_v1_no_ee:"8"`
	Header TransactionHeader `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Body   Sandwich4         `fidl:"16" fidl_offset_v1:"16" fidl_offset_v1_no_ee:"16"`
}

var _mSandwich4Message = _bindings.CreateLazyMarshaler(Sandwich4Message{})

func (msg *Sandwich4Message) Marshaler() _bindings.Marshaler {
	return _mSandwich4Message
}

type Sandwich5 struct {
	_            struct{}     `fidl:"s,48,8" fidl_size_v1:"40" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"40" fidl_alignment_v1_no_ee:"8"`
	Before       uint32       `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	UnionOfUnion UnionOfUnion `fidl:"8" fidl_offset_v1:"8" fidl_offset_v1_no_ee:"8"`
	After        uint32       `fidl:"40" fidl_offset_v1:"32" fidl_offset_v1_no_ee:"32"`
}

var _mSandwich5 = _bindings.CreateLazyMarshaler(Sandwich5{})

func (msg *Sandwich5) Marshaler() _bindings.Marshaler {
	return _mSandwich5
}

type Sandwich5Message struct {
	_      struct{}          `fidl:"s,64,8" fidl_size_v1:"56" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"56" fidl_alignment_v1_no_ee:"8"`
	Header TransactionHeader `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Body   Sandwich5         `fidl:"16" fidl_offset_v1:"16" fidl_offset_v1_no_ee:"16"`
}

var _mSandwich5Message = _bindings.CreateLazyMarshaler(Sandwich5Message{})

func (msg *Sandwich5Message) Marshaler() _bindings.Marshaler {
	return _mSandwich5Message
}

type StructSize3Align1 struct {
	_          struct{} `fidl:"s,3,1" fidl_size_v1:"3" fidl_alignment_v1:"1" fidl_size_v1_no_ee:"3" fidl_alignment_v1_no_ee:"1"`
	ThreeBytes [3]uint8 `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mStructSize3Align1 = _bindings.CreateLazyMarshaler(StructSize3Align1{})

func (msg *StructSize3Align1) Marshaler() _bindings.Marshaler {
	return _mStructSize3Align1
}

type StructSize3Align2 struct {
	_  struct{} `fidl:"s,4,2" fidl_size_v1:"4" fidl_alignment_v1:"2" fidl_size_v1_no_ee:"4" fidl_alignment_v1_no_ee:"2"`
	F1 uint16   `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	F2 uint8    `fidl:"2" fidl_offset_v1:"2" fidl_offset_v1_no_ee:"2"`
}

var _mStructSize3Align2 = _bindings.CreateLazyMarshaler(StructSize3Align2{})

func (msg *StructSize3Align2) Marshaler() _bindings.Marshaler {
	return _mStructSize3Align2
}

type Sandwich6 struct {
	_        struct{}        `fidl:"s,40,8" fidl_size_v1:"40" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"40" fidl_alignment_v1_no_ee:"8"`
	Before   uint32          `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	TheUnion UnionWithVector `fidl:"8" fidl_offset_v1:"8" fidl_offset_v1_no_ee:"8"`
	After    uint32          `fidl:"32" fidl_offset_v1:"32" fidl_offset_v1_no_ee:"32"`
}

var _mSandwich6 = _bindings.CreateLazyMarshaler(Sandwich6{})

func (msg *Sandwich6) Marshaler() _bindings.Marshaler {
	return _mSandwich6
}

type Sandwich7 struct {
	_            struct{}   `fidl:"s,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	Before       uint32     `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	OptSandwich1 *Sandwich1 `fidl:"8" fidl_offset_v1:"8" fidl_offset_v1_no_ee:"8"`
	After        uint32     `fidl:"16" fidl_offset_v1:"16" fidl_offset_v1_no_ee:"16"`
}

var _mSandwich7 = _bindings.CreateLazyMarshaler(Sandwich7{})

func (msg *Sandwich7) Marshaler() _bindings.Marshaler {
	return _mSandwich7
}

type Sandwich7Message struct {
	_      struct{}          `fidl:"s,40,8" fidl_size_v1:"40" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"40" fidl_alignment_v1_no_ee:"8"`
	Header TransactionHeader `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Body   Sandwich7         `fidl:"16" fidl_offset_v1:"16" fidl_offset_v1_no_ee:"16"`
}

var _mSandwich7Message = _bindings.CreateLazyMarshaler(Sandwich7Message{})

func (msg *Sandwich7Message) Marshaler() _bindings.Marshaler {
	return _mSandwich7Message
}

type Sandwich8 struct {
	_            struct{}     `fidl:"s,48,8" fidl_size_v1:"40" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"40" fidl_alignment_v1_no_ee:"8"`
	Before       uint64       `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	UnionOfUnion UnionOfUnion `fidl:"8" fidl_offset_v1:"8" fidl_offset_v1_no_ee:"8"`
	After        uint32       `fidl:"40" fidl_offset_v1:"32" fidl_offset_v1_no_ee:"32"`
}

var _mSandwich8 = _bindings.CreateLazyMarshaler(Sandwich8{})

func (msg *Sandwich8) Marshaler() _bindings.Marshaler {
	return _mSandwich8
}

type Regression1 struct {
	_  struct{} `fidl:"s,32,8" fidl_size_v1:"32" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"32" fidl_alignment_v1_no_ee:"8"`
	F1 uint8    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	F2 uint32   `fidl:"4" fidl_offset_v1:"4" fidl_offset_v1_no_ee:"4"`
	F3 uint8    `fidl:"8" fidl_offset_v1:"8" fidl_offset_v1_no_ee:"8"`
	F4 uint16   `fidl:"10" fidl_offset_v1:"10" fidl_offset_v1_no_ee:"10"`
	F5 uint64   `fidl:"16" fidl_offset_v1:"16" fidl_offset_v1_no_ee:"16"`
	F6 uint8    `fidl:"24" fidl_offset_v1:"24" fidl_offset_v1_no_ee:"24"`
}

var _mRegression1 = _bindings.CreateLazyMarshaler(Regression1{})

func (msg *Regression1) Marshaler() _bindings.Marshaler {
	return _mRegression1
}

type Regression2 struct {
	_    struct{}    `fidl:"s,40,8" fidl_size_v1:"40" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"40" fidl_alignment_v1_no_ee:"8"`
	Head Regression1 `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	F7   uint8       `fidl:"32" fidl_offset_v1:"32" fidl_offset_v1_no_ee:"32"`
}

var _mRegression2 = _bindings.CreateLazyMarshaler(Regression2{})

func (msg *Regression2) Marshaler() _bindings.Marshaler {
	return _mRegression2
}

type Regression3 struct {
	_        struct{}     `fidl:"s,8,8" fidl_size_v1:"8" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"8"`
	OptValue *Regression2 `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mRegression3 = _bindings.CreateLazyMarshaler(Regression3{})

func (msg *Regression3) Marshaler() _bindings.Marshaler {
	return _mRegression3
}

type StructTableNoFields struct {
	_ struct{}      `fidl:"s,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	T TableNoFields `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mStructTableNoFields = _bindings.CreateLazyMarshaler(StructTableNoFields{})

func (msg *StructTableNoFields) Marshaler() _bindings.Marshaler {
	return _mStructTableNoFields
}

type StructTableTwoReservedFields struct {
	_ struct{}               `fidl:"s,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	T TableTwoReservedFields `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mStructTableTwoReservedFields = _bindings.CreateLazyMarshaler(StructTableTwoReservedFields{})

func (msg *StructTableTwoReservedFields) Marshaler() _bindings.Marshaler {
	return _mStructTableTwoReservedFields
}

type TableStructWithReservedSandwichStruct struct {
	_     struct{}                        `fidl:"s,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	Table TableStructWithReservedSandwich `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mTableStructWithReservedSandwichStruct = _bindings.CreateLazyMarshaler(TableStructWithReservedSandwichStruct{})

func (msg *TableStructWithReservedSandwichStruct) Marshaler() _bindings.Marshaler {
	return _mTableStructWithReservedSandwichStruct
}

type TableStructWithUint32SandwichStruct struct {
	_     struct{}                      `fidl:"s,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	Table TableStructWithUint32Sandwich `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mTableStructWithUint32SandwichStruct = _bindings.CreateLazyMarshaler(TableStructWithUint32SandwichStruct{})

func (msg *TableStructWithUint32SandwichStruct) Marshaler() _bindings.Marshaler {
	return _mTableStructWithUint32SandwichStruct
}

type TableUnionWithVectorReservedSandwichStruct struct {
	_     struct{}                             `fidl:"s,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	Table TableUnionWithVectorReservedSandwich `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mTableUnionWithVectorReservedSandwichStruct = _bindings.CreateLazyMarshaler(TableUnionWithVectorReservedSandwichStruct{})

func (msg *TableUnionWithVectorReservedSandwichStruct) Marshaler() _bindings.Marshaler {
	return _mTableUnionWithVectorReservedSandwichStruct
}

type TableUnionWithVectorStructSandwichStruct struct {
	_     struct{}                           `fidl:"s,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	Table TableUnionWithVectorStructSandwich `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mTableUnionWithVectorStructSandwichStruct = _bindings.CreateLazyMarshaler(TableUnionWithVectorStructSandwichStruct{})

func (msg *TableUnionWithVectorStructSandwichStruct) Marshaler() _bindings.Marshaler {
	return _mTableUnionWithVectorStructSandwichStruct
}

type XUnionWithStructStruct struct {
	_  struct{}         `fidl:"s,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	Xu XUnionWithStruct `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mXUnionWithStructStruct = _bindings.CreateLazyMarshaler(XUnionWithStructStruct{})

func (msg *XUnionWithStructStruct) Marshaler() _bindings.Marshaler {
	return _mXUnionWithStructStruct
}

type XUnionWithXUnionStruct struct {
	_  struct{}         `fidl:"s,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	Xu XUnionWithXUnion `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mXUnionWithXUnionStruct = _bindings.CreateLazyMarshaler(XUnionWithXUnionStruct{})

func (msg *XUnionWithXUnionStruct) Marshaler() _bindings.Marshaler {
	return _mXUnionWithXUnionStruct
}

type Size5Alignment1 struct {
	_    struct{} `fidl:"s,5,1" fidl_size_v1:"5" fidl_alignment_v1:"1" fidl_size_v1_no_ee:"5" fidl_alignment_v1_no_ee:"1"`
	Data [5]uint8 `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mSize5Alignment1 = _bindings.CreateLazyMarshaler(Size5Alignment1{})

func (msg *Size5Alignment1) Marshaler() _bindings.Marshaler {
	return _mSize5Alignment1
}

type Size5Alignment4 struct {
	_    struct{} `fidl:"s,8,4" fidl_size_v1:"8" fidl_alignment_v1:"4" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"4"`
	Four uint32   `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	One  uint8    `fidl:"4" fidl_offset_v1:"4" fidl_offset_v1_no_ee:"4"`
}

var _mSize5Alignment4 = _bindings.CreateLazyMarshaler(Size5Alignment4{})

func (msg *Size5Alignment4) Marshaler() _bindings.Marshaler {
	return _mSize5Alignment4
}

type Size5Alignment1Vector struct {
	_ struct{}          `fidl:"s,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	V []Size5Alignment1 `fidl:"0," fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mSize5Alignment1Vector = _bindings.CreateLazyMarshaler(Size5Alignment1Vector{})

func (msg *Size5Alignment1Vector) Marshaler() _bindings.Marshaler {
	return _mSize5Alignment1Vector
}

type Size5Alignment4Vector struct {
	_ struct{}          `fidl:"s,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	V []Size5Alignment4 `fidl:"0," fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mSize5Alignment4Vector = _bindings.CreateLazyMarshaler(Size5Alignment4Vector{})

func (msg *Size5Alignment4Vector) Marshaler() _bindings.Marshaler {
	return _mSize5Alignment4Vector
}

type Size5Alignment1Array struct {
	_ struct{}           `fidl:"s,15,1" fidl_size_v1:"15" fidl_alignment_v1:"1" fidl_size_v1_no_ee:"15" fidl_alignment_v1_no_ee:"1"`
	A [3]Size5Alignment1 `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mSize5Alignment1Array = _bindings.CreateLazyMarshaler(Size5Alignment1Array{})

func (msg *Size5Alignment1Array) Marshaler() _bindings.Marshaler {
	return _mSize5Alignment1Array
}

type Size5Alignment4Array struct {
	_ struct{}           `fidl:"s,24,4" fidl_size_v1:"24" fidl_alignment_v1:"4" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"4"`
	A [3]Size5Alignment4 `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mSize5Alignment4Array = _bindings.CreateLazyMarshaler(Size5Alignment4Array{})

func (msg *Size5Alignment4Array) Marshaler() _bindings.Marshaler {
	return _mSize5Alignment4Array
}

type ArrayStruct struct {
	_              struct{}        `fidl:"s,96,8" fidl_size_v1:"144" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"144" fidl_alignment_v1_no_ee:"8"`
	Unions         [3]StringUnion  `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	OptionalUnions [3]*StringUnion `fidl:"72" fidl_offset_v1:"72" fidl_offset_v1_no_ee:"72"`
}

var _mArrayStruct = _bindings.CreateLazyMarshaler(ArrayStruct{})

func (msg *ArrayStruct) Marshaler() _bindings.Marshaler {
	return _mArrayStruct
}

type TransformerEmptyStruct struct {
	_ struct{} `fidl:"s,1,1" fidl_size_v1:"1" fidl_alignment_v1:"1" fidl_size_v1_no_ee:"1" fidl_alignment_v1_no_ee:"1"`
}

var _mTransformerEmptyStruct = _bindings.CreateLazyMarshaler(TransformerEmptyStruct{})

func (msg *TransformerEmptyStruct) Marshaler() _bindings.Marshaler {
	return _mTransformerEmptyStruct
}

type EmptyStructUnionStruct struct {
	_ struct{}         `fidl:"s,8,4" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	U EmptyStructUnion `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mEmptyStructUnionStruct = _bindings.CreateLazyMarshaler(EmptyStructUnionStruct{})

func (msg *EmptyStructUnionStruct) Marshaler() _bindings.Marshaler {
	return _mEmptyStructUnionStruct
}

type Size8Align8 struct {
	_    struct{} `fidl:"s,8,8" fidl_size_v1:"8" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"8"`
	Data uint64   `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mSize8Align8 = _bindings.CreateLazyMarshaler(Size8Align8{})

func (msg *Size8Align8) Marshaler() _bindings.Marshaler {
	return _mSize8Align8
}

type NoCodingTablesStressor struct {
	_  struct{}          `fidl:"s,208,8" fidl_size_v1:"160" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"160" fidl_alignment_v1_no_ee:"8"`
	F1 uint64            `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	F2 uint64            `fidl:"8" fidl_offset_v1:"8" fidl_offset_v1_no_ee:"8"`
	U1 UnionSize36Align4 `fidl:"16" fidl_offset_v1:"16" fidl_offset_v1_no_ee:"16"`
	F3 uint64            `fidl:"56" fidl_offset_v1:"40" fidl_offset_v1_no_ee:"40"`
	F4 uint64            `fidl:"64" fidl_offset_v1:"48" fidl_offset_v1_no_ee:"48"`
	U2 UnionSize36Align4 `fidl:"72" fidl_offset_v1:"56" fidl_offset_v1_no_ee:"56"`
	F5 uint64            `fidl:"112" fidl_offset_v1:"80" fidl_offset_v1_no_ee:"80"`
	F6 uint64            `fidl:"120" fidl_offset_v1:"88" fidl_offset_v1_no_ee:"88"`
	U3 UnionSize36Align4 `fidl:"128" fidl_offset_v1:"96" fidl_offset_v1_no_ee:"96"`
	F7 uint64            `fidl:"168" fidl_offset_v1:"120" fidl_offset_v1_no_ee:"120"`
	P1 *Size8Align8      `fidl:"176" fidl_offset_v1:"128" fidl_offset_v1_no_ee:"128"`
	F8 uint64            `fidl:"184" fidl_offset_v1:"136" fidl_offset_v1_no_ee:"136"`
	P2 *Size8Align8      `fidl:"192" fidl_offset_v1:"144" fidl_offset_v1_no_ee:"144"`
	F9 uint64            `fidl:"200" fidl_offset_v1:"152" fidl_offset_v1_no_ee:"152"`
}

var _mNoCodingTablesStressor = _bindings.CreateLazyMarshaler(NoCodingTablesStressor{})

func (msg *NoCodingTablesStressor) Marshaler() _bindings.Marshaler {
	return _mNoCodingTablesStressor
}

type OutOfLineSandwich1 struct {
	_      struct{}    `fidl:"s,48,8" fidl_size_v1:"48" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"48" fidl_alignment_v1_no_ee:"8"`
	Before string      `fidl:"0," fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	V      []Sandwich1 `fidl:"16,1" fidl_offset_v1:"16" fidl_offset_v1_no_ee:"16"`
	After  string      `fidl:"32," fidl_offset_v1:"32" fidl_offset_v1_no_ee:"32"`
}

var _mOutOfLineSandwich1 = _bindings.CreateLazyMarshaler(OutOfLineSandwich1{})

func (msg *OutOfLineSandwich1) Marshaler() _bindings.Marshaler {
	return _mOutOfLineSandwich1
}

type OutOfLineSandwich1WithOptUnion struct {
	_      struct{}                `fidl:"s,48,8" fidl_size_v1:"48" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"48" fidl_alignment_v1_no_ee:"8"`
	Before string                  `fidl:"0," fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	V      []Sandwich1WithOptUnion `fidl:"16,1" fidl_offset_v1:"16" fidl_offset_v1_no_ee:"16"`
	After  string                  `fidl:"32," fidl_offset_v1:"32" fidl_offset_v1_no_ee:"32"`
}

var _mOutOfLineSandwich1WithOptUnion = _bindings.CreateLazyMarshaler(OutOfLineSandwich1WithOptUnion{})

func (msg *OutOfLineSandwich1WithOptUnion) Marshaler() _bindings.Marshaler {
	return _mOutOfLineSandwich1WithOptUnion
}

type Regression4 struct {
	_  struct{}          `fidl:"s,32,8" fidl_size_v1:"32" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"32" fidl_alignment_v1_no_ee:"8"`
	F1 uint8             `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	F2 uint32            `fidl:"4" fidl_offset_v1:"4" fidl_offset_v1_no_ee:"4"`
	S1 StructSize3Align1 `fidl:"8" fidl_offset_v1:"8" fidl_offset_v1_no_ee:"8"`
	F3 uint8             `fidl:"11" fidl_offset_v1:"11" fidl_offset_v1_no_ee:"11"`
	F4 uint16            `fidl:"12" fidl_offset_v1:"12" fidl_offset_v1_no_ee:"12"`
	F5 uint64            `fidl:"16" fidl_offset_v1:"16" fidl_offset_v1_no_ee:"16"`
	F6 uint8             `fidl:"24" fidl_offset_v1:"24" fidl_offset_v1_no_ee:"24"`
}

var _mRegression4 = _bindings.CreateLazyMarshaler(Regression4{})

func (msg *Regression4) Marshaler() _bindings.Marshaler {
	return _mRegression4
}

type Regression5 struct {
	_  struct{} `fidl:"s,32,8" fidl_size_v1:"32" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"32" fidl_alignment_v1_no_ee:"8"`
	F1 uint8    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	F2 uint32   `fidl:"4" fidl_offset_v1:"4" fidl_offset_v1_no_ee:"4"`
	F3 uint8    `fidl:"8" fidl_offset_v1:"8" fidl_offset_v1_no_ee:"8"`
	F4 uint16   `fidl:"10" fidl_offset_v1:"10" fidl_offset_v1_no_ee:"10"`
	F5 uint64   `fidl:"16" fidl_offset_v1:"16" fidl_offset_v1_no_ee:"16"`
	F6 uint8    `fidl:"24" fidl_offset_v1:"24" fidl_offset_v1_no_ee:"24"`
}

var _mRegression5 = _bindings.CreateLazyMarshaler(Regression5{})

func (msg *Regression5) Marshaler() _bindings.Marshaler {
	return _mRegression5
}

type Regression6 struct {
	_  struct{} `fidl:"s,32,8" fidl_size_v1:"32" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"32" fidl_alignment_v1_no_ee:"8"`
	F1 uint8    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	F2 uint32   `fidl:"4" fidl_offset_v1:"4" fidl_offset_v1_no_ee:"4"`
	F3 uint8    `fidl:"8" fidl_offset_v1:"8" fidl_offset_v1_no_ee:"8"`
	F4 uint16   `fidl:"10" fidl_offset_v1:"10" fidl_offset_v1_no_ee:"10"`
	F5 uint64   `fidl:"16" fidl_offset_v1:"16" fidl_offset_v1_no_ee:"16"`
	F6 uint8    `fidl:"24" fidl_offset_v1:"24" fidl_offset_v1_no_ee:"24"`
}

var _mRegression6 = _bindings.CreateLazyMarshaler(Regression6{})

func (msg *Regression6) Marshaler() _bindings.Marshaler {
	return _mRegression6
}

type Regression7TableUnionXUnion struct {
	_     struct{}                                           `fidl:"s,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	Value TableOfUnionThenXUnionThenTableThenXUnionThenUnion `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mRegression7TableUnionXUnion = _bindings.CreateLazyMarshaler(Regression7TableUnionXUnion{})

func (msg *Regression7TableUnionXUnion) Marshaler() _bindings.Marshaler {
	return _mRegression7TableUnionXUnion
}

type Regression8OptUnionSize12Align4 struct {
	_         struct{}           `fidl:"s,24,8" fidl_size_v1:"72" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"72" fidl_alignment_v1_no_ee:"8"`
	OptUnion1 *UnionSize12Align4 `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	OptUnion2 *UnionSize12Align4 `fidl:"8" fidl_offset_v1:"24" fidl_offset_v1_no_ee:"24"`
	OptUnion3 *UnionSize12Align4 `fidl:"16" fidl_offset_v1:"48" fidl_offset_v1_no_ee:"48"`
}

var _mRegression8OptUnionSize12Align4 = _bindings.CreateLazyMarshaler(Regression8OptUnionSize12Align4{})

func (msg *Regression8OptUnionSize12Align4) Marshaler() _bindings.Marshaler {
	return _mRegression8OptUnionSize12Align4
}

type Regression8VectorOfOptUnionSize12Align4 struct {
	_     struct{}             `fidl:"s,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	Value []*UnionSize12Align4 `fidl:"0," fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mRegression8VectorOfOptUnionSize12Align4 = _bindings.CreateLazyMarshaler(Regression8VectorOfOptUnionSize12Align4{})

func (msg *Regression8VectorOfOptUnionSize12Align4) Marshaler() _bindings.Marshaler {
	return _mRegression8VectorOfOptUnionSize12Align4
}

type Regression8TableWithUnionSize12Align4 struct {
	_     struct{}                   `fidl:"s,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	Value TableWithUnionSize12Align4 `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mRegression8TableWithUnionSize12Align4 = _bindings.CreateLazyMarshaler(Regression8TableWithUnionSize12Align4{})

func (msg *Regression8TableWithUnionSize12Align4) Marshaler() _bindings.Marshaler {
	return _mRegression8TableWithUnionSize12Align4
}

type StringUnionStruct struct {
	_         struct{}         `fidl:"s,32,8" fidl_size_v1:"48" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"48" fidl_alignment_v1_no_ee:"8"`
	U         StringBoolUnion  `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	NullableU *StringBoolUnion `fidl:"24" fidl_offset_v1:"24" fidl_offset_v1_no_ee:"24"`
}

var _mStringUnionStruct = _bindings.CreateLazyMarshaler(StringUnionStruct{})

func (msg *StringUnionStruct) Marshaler() _bindings.Marshaler {
	return _mStringUnionStruct
}

type StringUnionStructWrapper struct {
	_   struct{}          `fidl:"s,32,8" fidl_size_v1:"48" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"48" fidl_alignment_v1_no_ee:"8"`
	Sus StringUnionStruct `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mStringUnionStructWrapper = _bindings.CreateLazyMarshaler(StringUnionStructWrapper{})

func (msg *StringUnionStructWrapper) Marshaler() _bindings.Marshaler {
	return _mStringUnionStructWrapper
}

type StringUnionStructWrapperResponse struct {
	_      struct{}                 `fidl:"s,48,8" fidl_size_v1:"64" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"64" fidl_alignment_v1_no_ee:"8"`
	Header TransactionHeader        `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Body   StringUnionStructWrapper `fidl:"16" fidl_offset_v1:"16" fidl_offset_v1_no_ee:"16"`
}

var _mStringUnionStructWrapperResponse = _bindings.CreateLazyMarshaler(StringUnionStructWrapperResponse{})

func (msg *StringUnionStructWrapperResponse) Marshaler() _bindings.Marshaler {
	return _mStringUnionStructWrapperResponse
}

type Regression9Value struct {
	_         struct{}         `fidl:"s,32,8" fidl_size_v1:"48" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"48" fidl_alignment_v1_no_ee:"8"`
	U         StringBoolUnion  `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	NullableU *StringBoolUnion `fidl:"24" fidl_offset_v1:"24" fidl_offset_v1_no_ee:"24"`
}

var _mRegression9Value = _bindings.CreateLazyMarshaler(Regression9Value{})

func (msg *Regression9Value) Marshaler() _bindings.Marshaler {
	return _mRegression9Value
}

type Regression9Message struct {
	_      struct{}          `fidl:"s,56,8" fidl_size_v1:"40" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"40" fidl_alignment_v1_no_ee:"8"`
	Header TransactionHeader `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Body   Regression9Result `fidl:"16" fidl_offset_v1:"16" fidl_offset_v1_no_ee:"16"`
}

var _mRegression9Message = _bindings.CreateLazyMarshaler(Regression9Message{})

func (msg *Regression9Message) Marshaler() _bindings.Marshaler {
	return _mRegression9Message
}

type Regression10V1 struct {
	_     struct{}            `fidl:"s,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	Table Regression10TableV1 `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mRegression10V1 = _bindings.CreateLazyMarshaler(Regression10V1{})

func (msg *Regression10V1) Marshaler() _bindings.Marshaler {
	return _mRegression10V1
}

type Regression10V2 struct {
	_     struct{}            `fidl:"s,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	Table Regression10TableV2 `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mRegression10V2 = _bindings.CreateLazyMarshaler(Regression10V2{})

func (msg *Regression10V2) Marshaler() _bindings.Marshaler {
	return _mRegression10V2
}

type Regression10V3 struct {
	_     struct{}            `fidl:"s,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	Table Regression10TableV3 `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mRegression10V3 = _bindings.CreateLazyMarshaler(Regression10V3{})

func (msg *Regression10V3) Marshaler() _bindings.Marshaler {
	return _mRegression10V3
}

type Regression11 struct {
	_            struct{}                   `fidl:"s,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	TableOfTable UnionWithRegression10Table `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mRegression11 = _bindings.CreateLazyMarshaler(Regression11{})

func (msg *Regression11) Marshaler() _bindings.Marshaler {
	return _mRegression11
}

type Sandwich4Align8 struct {
	_                     struct{}  `fidl:"s,56,8" fidl_size_v1:"48" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"48" fidl_alignment_v1_no_ee:"8"`
	Sandwich4             Sandwich4 `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Alignment8Enforcement uint64    `fidl:"48" fidl_offset_v1:"40" fidl_offset_v1_no_ee:"40"`
}

var _mSandwich4Align8 = _bindings.CreateLazyMarshaler(Sandwich4Align8{})

func (msg *Sandwich4Align8) Marshaler() _bindings.Marshaler {
	return _mSandwich4Align8
}

type Sandwich4Align8WithPointer struct {
	_                     struct{}     `fidl:"s,56,8" fidl_size_v1:"48" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"48" fidl_alignment_v1_no_ee:"8"`
	Sandwich4             Sandwich4    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Alignment8Enforcement *Size8Align8 `fidl:"48" fidl_offset_v1:"40" fidl_offset_v1_no_ee:"40"`
}

var _mSandwich4Align8WithPointer = _bindings.CreateLazyMarshaler(Sandwich4Align8WithPointer{})

func (msg *Sandwich4Align8WithPointer) Marshaler() _bindings.Marshaler {
	return _mSandwich4Align8WithPointer
}

type Sandwich9 struct {
	_        struct{}                 `fidl:"s,40,8" fidl_size_v1:"40" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"40" fidl_alignment_v1_no_ee:"8"`
	Before   uint16                   `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	TheUnion UnionWithVectorOfVectors `fidl:"8" fidl_offset_v1:"8" fidl_offset_v1_no_ee:"8"`
	After    uint16                   `fidl:"32" fidl_offset_v1:"32" fidl_offset_v1_no_ee:"32"`
}

var _mSandwich9 = _bindings.CreateLazyMarshaler(Sandwich9{})

func (msg *Sandwich9) Marshaler() _bindings.Marshaler {
	return _mSandwich9
}

type SimpleTableArrayStruct struct {
	_        struct{}                  `fidl:"s,32,8" fidl_size_v1:"32" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"32" fidl_alignment_v1_no_ee:"8"`
	TheArray [2]TransformerSimpleTable `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mSimpleTableArrayStruct = _bindings.CreateLazyMarshaler(SimpleTableArrayStruct{})

func (msg *SimpleTableArrayStruct) Marshaler() _bindings.Marshaler {
	return _mSimpleTableArrayStruct
}

type StringUnionVector struct {
	_         struct{}       `fidl:"s,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	TheVector []*StringUnion `fidl:"0,3" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mStringUnionVector = _bindings.CreateLazyMarshaler(StringUnionVector{})

func (msg *StringUnionVector) Marshaler() _bindings.Marshaler {
	return _mStringUnionVector
}

type LaunchInfo struct {
	_                  struct{}                `fidl:"s,72,8" fidl_size_v1:"72" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"72" fidl_alignment_v1_no_ee:"8"`
	Url                string                  `fidl:"0,200" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Arguments          *[]string               `fidl:"16,," fidl_offset_v1:"16" fidl_offset_v1_no_ee:"16"`
	Out                *TransformerEmptyStruct `fidl:"32" fidl_offset_v1:"32" fidl_offset_v1_no_ee:"32"`
	Err                *TransformerEmptyStruct `fidl:"40" fidl_offset_v1:"40" fidl_offset_v1_no_ee:"40"`
	DirectoryRequest   uint32                  `fidl:"48" fidl_offset_v1:"48" fidl_offset_v1_no_ee:"48"`
	FlatNamespace      *TransformerEmptyStruct `fidl:"56" fidl_offset_v1:"56" fidl_offset_v1_no_ee:"56"`
	AdditionalServices *TransformerEmptyStruct `fidl:"64" fidl_offset_v1:"64" fidl_offset_v1_no_ee:"64"`
}

var _mLaunchInfo = _bindings.CreateLazyMarshaler(LaunchInfo{})

func (msg *LaunchInfo) Marshaler() _bindings.Marshaler {
	return _mLaunchInfo
}

type CreateComponentRequest struct {
	_          struct{}   `fidl:"s,80,8" fidl_size_v1:"80" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"80" fidl_alignment_v1_no_ee:"8"`
	LaunchInfo LaunchInfo `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Controller uint32     `fidl:"72" fidl_offset_v1:"72" fidl_offset_v1_no_ee:"72"`
}

var _mCreateComponentRequest = _bindings.CreateLazyMarshaler(CreateComponentRequest{})

func (msg *CreateComponentRequest) Marshaler() _bindings.Marshaler {
	return _mCreateComponentRequest
}

type CompatTable struct {
	_     struct{}         `fidl:"s,32,8" fidl_size_v1:"32" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"32" fidl_alignment_v1_no_ee:"8"`
	Value CompatTableValue `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Empty string           `fidl:"16," fidl_offset_v1:"16" fidl_offset_v1_no_ee:"16"`
}

var _mCompatTable = _bindings.CreateLazyMarshaler(CompatTable{})

func (msg *CompatTable) Marshaler() _bindings.Marshaler {
	return _mCompatTable
}

type MixedFieldsBody struct {
	_           struct{}         `fidl:"s,40,8" fidl_size_v1:"80" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"80" fidl_alignment_v1_no_ee:"8"`
	Before      uint32           `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	FirstUnion  UnionSize8Align4 `fidl:"4" fidl_offset_v1:"8" fidl_offset_v1_no_ee:"8"`
	MiddleStart uint16           `fidl:"12" fidl_offset_v1:"32" fidl_offset_v1_no_ee:"32"`
	MiddleEnd   uint64           `fidl:"16" fidl_offset_v1:"40" fidl_offset_v1_no_ee:"40"`
	SecondUnion UnionSize8Align4 `fidl:"24" fidl_offset_v1:"48" fidl_offset_v1_no_ee:"48"`
	After       uint32           `fidl:"32" fidl_offset_v1:"72" fidl_offset_v1_no_ee:"72"`
}

var _mMixedFieldsBody = _bindings.CreateLazyMarshaler(MixedFieldsBody{})

func (msg *MixedFieldsBody) Marshaler() _bindings.Marshaler {
	return _mMixedFieldsBody
}

type MixedFieldsMessage struct {
	_      struct{}          `fidl:"s,56,8" fidl_size_v1:"96" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"96" fidl_alignment_v1_no_ee:"8"`
	Header TransactionHeader `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Body   MixedFieldsBody   `fidl:"16" fidl_offset_v1:"16" fidl_offset_v1_no_ee:"16"`
}

var _mMixedFieldsMessage = _bindings.CreateLazyMarshaler(MixedFieldsMessage{})

func (msg *MixedFieldsMessage) Marshaler() _bindings.Marshaler {
	return _mMixedFieldsMessage
}

type StructOfTableWithXUnion struct {
	_     struct{}        `fidl:"s,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	Value TableWithXUnion `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mStructOfTableWithXUnion = _bindings.CreateLazyMarshaler(StructOfTableWithXUnion{})

func (msg *StructOfTableWithXUnion) Marshaler() _bindings.Marshaler {
	return _mStructOfTableWithXUnion
}

type UnionWithBoundStringStruct struct {
	_ struct{}             `fidl:"s,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	V UnionWithBoundString `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mUnionWithBoundStringStruct = _bindings.CreateLazyMarshaler(UnionWithBoundStringStruct{})

func (msg *UnionWithBoundStringStruct) Marshaler() _bindings.Marshaler {
	return _mUnionWithBoundStringStruct
}

type SingleVariantUnionStruct struct {
	_ struct{}           `fidl:"s,8,4" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	U SingleVariantUnion `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mSingleVariantUnionStruct = _bindings.CreateLazyMarshaler(SingleVariantUnionStruct{})

func (msg *SingleVariantUnionStruct) Marshaler() _bindings.Marshaler {
	return _mSingleVariantUnionStruct
}

type ReverseOrdinalUnionStruct struct {
	_ struct{}            `fidl:"s,16,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	U ReverseOrdinalUnion `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mReverseOrdinalUnionStruct = _bindings.CreateLazyMarshaler(ReverseOrdinalUnionStruct{})

func (msg *ReverseOrdinalUnionStruct) Marshaler() _bindings.Marshaler {
	return _mReverseOrdinalUnionStruct
}

type Int64Struct struct {
	_ struct{} `fidl:"s,8,8" fidl_size_v1:"8" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"8"`
	X int64    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mInt64Struct = _bindings.CreateLazyMarshaler(Int64Struct{})

func (msg *Int64Struct) Marshaler() _bindings.Marshaler {
	return _mInt64Struct
}

type TestInlineXUnionInStruct struct {
	_      struct{}     `fidl:"s,56,8" fidl_size_v1:"56" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"56" fidl_alignment_v1_no_ee:"8"`
	Before string       `fidl:"0," fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Xu     SampleXUnion `fidl:"16" fidl_offset_v1:"16" fidl_offset_v1_no_ee:"16"`
	After  string       `fidl:"40," fidl_offset_v1:"40" fidl_offset_v1_no_ee:"40"`
}

var _mTestInlineXUnionInStruct = _bindings.CreateLazyMarshaler(TestInlineXUnionInStruct{})

func (msg *TestInlineXUnionInStruct) Marshaler() _bindings.Marshaler {
	return _mTestInlineXUnionInStruct
}

type TestOptionalXUnionInStruct struct {
	_      struct{}      `fidl:"s,56,8" fidl_size_v1:"56" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"56" fidl_alignment_v1_no_ee:"8"`
	Before string        `fidl:"0," fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Xu     *SampleXUnion `fidl:"16" fidl_offset_v1:"16" fidl_offset_v1_no_ee:"16"`
	After  string        `fidl:"40," fidl_offset_v1:"40" fidl_offset_v1_no_ee:"40"`
}

var _mTestOptionalXUnionInStruct = _bindings.CreateLazyMarshaler(TestOptionalXUnionInStruct{})

func (msg *TestOptionalXUnionInStruct) Marshaler() _bindings.Marshaler {
	return _mTestOptionalXUnionInStruct
}

type TestStrictXUnionInStruct struct {
	_  struct{}           `fidl:"s,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	Xu SampleStrictXUnion `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mTestStrictXUnionInStruct = _bindings.CreateLazyMarshaler(TestStrictXUnionInStruct{})

func (msg *TestStrictXUnionInStruct) Marshaler() _bindings.Marshaler {
	return _mTestStrictXUnionInStruct
}

type TestFlexibleXUnionInStruct struct {
	_  struct{}     `fidl:"s,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	Xu SampleXUnion `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mTestFlexibleXUnionInStruct = _bindings.CreateLazyMarshaler(TestFlexibleXUnionInStruct{})

func (msg *TestFlexibleXUnionInStruct) Marshaler() _bindings.Marshaler {
	return _mTestFlexibleXUnionInStruct
}

type I_ipAddressConfigTag uint64

const (
	IpAddressConfigPaddingSize24Align4 = 1 // 0x00000001
	IpAddressConfigDhcp                = 2 // 0x00000002
)

type IpAddressConfig struct {
	I_ipAddressConfigTag `fidl:"x!,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	PaddingSize24Align4  [6]uint32 `fidl:"1"`
	Dhcp                 bool      `fidl:"2"`
}

func (_m *IpAddressConfig) Which() I_ipAddressConfigTag {
	return _m.I_ipAddressConfigTag
}

func (_m *IpAddressConfig) Ordinal() uint64 {
	return uint64(_m.I_ipAddressConfigTag)
}

func (_m *IpAddressConfig) SetPaddingSize24Align4(paddingSize24Align4 [6]uint32) {
	_m.I_ipAddressConfigTag = IpAddressConfigPaddingSize24Align4
	_m.PaddingSize24Align4 = paddingSize24Align4
}

func IpAddressConfigWithPaddingSize24Align4(paddingSize24Align4 [6]uint32) IpAddressConfig {
	var _u IpAddressConfig
	_u.SetPaddingSize24Align4(paddingSize24Align4)
	return _u
}

func (_m *IpAddressConfig) SetDhcp(dhcp bool) {
	_m.I_ipAddressConfigTag = IpAddressConfigDhcp
	_m.Dhcp = dhcp
}

func IpAddressConfigWithDhcp(dhcp bool) IpAddressConfig {
	var _u IpAddressConfig
	_u.SetDhcp(dhcp)
	return _u
}

type I_unionWithEmptyStructTag uint64

const (
	UnionWithEmptyStructS                 = 1 // 0x00000001
	UnionWithEmptyStructForceAlignmentOf8 = 2 // 0x00000002
)

type UnionWithEmptyStruct struct {
	I_unionWithEmptyStructTag `fidl:"x!,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	S                         EmptyStruct `fidl:"1"`
	ForceAlignmentOf8         uint64      `fidl:"2"`
}

func (_m *UnionWithEmptyStruct) Which() I_unionWithEmptyStructTag {
	return _m.I_unionWithEmptyStructTag
}

func (_m *UnionWithEmptyStruct) Ordinal() uint64 {
	return uint64(_m.I_unionWithEmptyStructTag)
}

func (_m *UnionWithEmptyStruct) SetS(s EmptyStruct) {
	_m.I_unionWithEmptyStructTag = UnionWithEmptyStructS
	_m.S = s
}

func UnionWithEmptyStructWithS(s EmptyStruct) UnionWithEmptyStruct {
	var _u UnionWithEmptyStruct
	_u.SetS(s)
	return _u
}

func (_m *UnionWithEmptyStruct) SetForceAlignmentOf8(forceAlignmentOf8 uint64) {
	_m.I_unionWithEmptyStructTag = UnionWithEmptyStructForceAlignmentOf8
	_m.ForceAlignmentOf8 = forceAlignmentOf8
}

func UnionWithEmptyStructWithForceAlignmentOf8(forceAlignmentOf8 uint64) UnionWithEmptyStruct {
	var _u UnionWithEmptyStruct
	_u.SetForceAlignmentOf8(forceAlignmentOf8)
	return _u
}

type I_unionSize8Align4Tag uint64

const (
	UnionSize8Align4Unused1 = 1 // 0x00000001
	UnionSize8Align4Unused2 = 2 // 0x00000002
	UnionSize8Align4Variant = 3 // 0x00000003
)

type UnionSize8Align4 struct {
	I_unionSize8Align4Tag `fidl:"x!,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	Unused1               uint8  `fidl:"1"`
	Unused2               uint8  `fidl:"2"`
	Variant               uint32 `fidl:"3"`
}

func (_m *UnionSize8Align4) Which() I_unionSize8Align4Tag {
	return _m.I_unionSize8Align4Tag
}

func (_m *UnionSize8Align4) Ordinal() uint64 {
	return uint64(_m.I_unionSize8Align4Tag)
}

func (_m *UnionSize8Align4) SetUnused1(unused1 uint8) {
	_m.I_unionSize8Align4Tag = UnionSize8Align4Unused1
	_m.Unused1 = unused1
}

func UnionSize8Align4WithUnused1(unused1 uint8) UnionSize8Align4 {
	var _u UnionSize8Align4
	_u.SetUnused1(unused1)
	return _u
}

func (_m *UnionSize8Align4) SetUnused2(unused2 uint8) {
	_m.I_unionSize8Align4Tag = UnionSize8Align4Unused2
	_m.Unused2 = unused2
}

func UnionSize8Align4WithUnused2(unused2 uint8) UnionSize8Align4 {
	var _u UnionSize8Align4
	_u.SetUnused2(unused2)
	return _u
}

func (_m *UnionSize8Align4) SetVariant(variant uint32) {
	_m.I_unionSize8Align4Tag = UnionSize8Align4Variant
	_m.Variant = variant
}

func UnionSize8Align4WithVariant(variant uint32) UnionSize8Align4 {
	var _u UnionSize8Align4
	_u.SetVariant(variant)
	return _u
}

type I_unionSize12Align4Tag uint64

const (
	UnionSize12Align4Unused1 = 1 // 0x00000001
	UnionSize12Align4Unused2 = 2 // 0x00000002
	UnionSize12Align4Unused3 = 3 // 0x00000003
	UnionSize12Align4Variant = 4 // 0x00000004
)

type UnionSize12Align4 struct {
	I_unionSize12Align4Tag `fidl:"x!,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	Unused1                uint8    `fidl:"1"`
	Unused2                uint8    `fidl:"2"`
	Unused3                uint8    `fidl:"3"`
	Variant                [6]uint8 `fidl:"4"`
}

func (_m *UnionSize12Align4) Which() I_unionSize12Align4Tag {
	return _m.I_unionSize12Align4Tag
}

func (_m *UnionSize12Align4) Ordinal() uint64 {
	return uint64(_m.I_unionSize12Align4Tag)
}

func (_m *UnionSize12Align4) SetUnused1(unused1 uint8) {
	_m.I_unionSize12Align4Tag = UnionSize12Align4Unused1
	_m.Unused1 = unused1
}

func UnionSize12Align4WithUnused1(unused1 uint8) UnionSize12Align4 {
	var _u UnionSize12Align4
	_u.SetUnused1(unused1)
	return _u
}

func (_m *UnionSize12Align4) SetUnused2(unused2 uint8) {
	_m.I_unionSize12Align4Tag = UnionSize12Align4Unused2
	_m.Unused2 = unused2
}

func UnionSize12Align4WithUnused2(unused2 uint8) UnionSize12Align4 {
	var _u UnionSize12Align4
	_u.SetUnused2(unused2)
	return _u
}

func (_m *UnionSize12Align4) SetUnused3(unused3 uint8) {
	_m.I_unionSize12Align4Tag = UnionSize12Align4Unused3
	_m.Unused3 = unused3
}

func UnionSize12Align4WithUnused3(unused3 uint8) UnionSize12Align4 {
	var _u UnionSize12Align4
	_u.SetUnused3(unused3)
	return _u
}

func (_m *UnionSize12Align4) SetVariant(variant [6]uint8) {
	_m.I_unionSize12Align4Tag = UnionSize12Align4Variant
	_m.Variant = variant
}

func UnionSize12Align4WithVariant(variant [6]uint8) UnionSize12Align4 {
	var _u UnionSize12Align4
	_u.SetVariant(variant)
	return _u
}

type I_unionSize24Align8Tag uint64

const (
	UnionSize24Align8Unused1 = 1 // 0x00000001
	UnionSize24Align8Unused2 = 2 // 0x00000002
	UnionSize24Align8Unused3 = 3 // 0x00000003
	UnionSize24Align8Variant = 4 // 0x00000004
)

type UnionSize24Align8 struct {
	I_unionSize24Align8Tag `fidl:"x!,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	Unused1                uint8              `fidl:"1"`
	Unused2                uint8              `fidl:"2"`
	Unused3                uint8              `fidl:"3"`
	Variant                StructSize16Align8 `fidl:"4"`
}

func (_m *UnionSize24Align8) Which() I_unionSize24Align8Tag {
	return _m.I_unionSize24Align8Tag
}

func (_m *UnionSize24Align8) Ordinal() uint64 {
	return uint64(_m.I_unionSize24Align8Tag)
}

func (_m *UnionSize24Align8) SetUnused1(unused1 uint8) {
	_m.I_unionSize24Align8Tag = UnionSize24Align8Unused1
	_m.Unused1 = unused1
}

func UnionSize24Align8WithUnused1(unused1 uint8) UnionSize24Align8 {
	var _u UnionSize24Align8
	_u.SetUnused1(unused1)
	return _u
}

func (_m *UnionSize24Align8) SetUnused2(unused2 uint8) {
	_m.I_unionSize24Align8Tag = UnionSize24Align8Unused2
	_m.Unused2 = unused2
}

func UnionSize24Align8WithUnused2(unused2 uint8) UnionSize24Align8 {
	var _u UnionSize24Align8
	_u.SetUnused2(unused2)
	return _u
}

func (_m *UnionSize24Align8) SetUnused3(unused3 uint8) {
	_m.I_unionSize24Align8Tag = UnionSize24Align8Unused3
	_m.Unused3 = unused3
}

func UnionSize24Align8WithUnused3(unused3 uint8) UnionSize24Align8 {
	var _u UnionSize24Align8
	_u.SetUnused3(unused3)
	return _u
}

func (_m *UnionSize24Align8) SetVariant(variant StructSize16Align8) {
	_m.I_unionSize24Align8Tag = UnionSize24Align8Variant
	_m.Variant = variant
}

func UnionSize24Align8WithVariant(variant StructSize16Align8) UnionSize24Align8 {
	var _u UnionSize24Align8
	_u.SetVariant(variant)
	return _u
}

type I_unionSize36Align4Tag uint64

const (
	UnionSize36Align4Unused1 = 1 // 0x00000001
	UnionSize36Align4Unused2 = 2 // 0x00000002
	UnionSize36Align4Unused3 = 3 // 0x00000003
	UnionSize36Align4Variant = 4 // 0x00000004
)

type UnionSize36Align4 struct {
	I_unionSize36Align4Tag `fidl:"x!,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	Unused1                uint8     `fidl:"1"`
	Unused2                uint8     `fidl:"2"`
	Unused3                uint8     `fidl:"3"`
	Variant                [32]uint8 `fidl:"4"`
}

func (_m *UnionSize36Align4) Which() I_unionSize36Align4Tag {
	return _m.I_unionSize36Align4Tag
}

func (_m *UnionSize36Align4) Ordinal() uint64 {
	return uint64(_m.I_unionSize36Align4Tag)
}

func (_m *UnionSize36Align4) SetUnused1(unused1 uint8) {
	_m.I_unionSize36Align4Tag = UnionSize36Align4Unused1
	_m.Unused1 = unused1
}

func UnionSize36Align4WithUnused1(unused1 uint8) UnionSize36Align4 {
	var _u UnionSize36Align4
	_u.SetUnused1(unused1)
	return _u
}

func (_m *UnionSize36Align4) SetUnused2(unused2 uint8) {
	_m.I_unionSize36Align4Tag = UnionSize36Align4Unused2
	_m.Unused2 = unused2
}

func UnionSize36Align4WithUnused2(unused2 uint8) UnionSize36Align4 {
	var _u UnionSize36Align4
	_u.SetUnused2(unused2)
	return _u
}

func (_m *UnionSize36Align4) SetUnused3(unused3 uint8) {
	_m.I_unionSize36Align4Tag = UnionSize36Align4Unused3
	_m.Unused3 = unused3
}

func UnionSize36Align4WithUnused3(unused3 uint8) UnionSize36Align4 {
	var _u UnionSize36Align4
	_u.SetUnused3(unused3)
	return _u
}

func (_m *UnionSize36Align4) SetVariant(variant [32]uint8) {
	_m.I_unionSize36Align4Tag = UnionSize36Align4Variant
	_m.Variant = variant
}

func UnionSize36Align4WithVariant(variant [32]uint8) UnionSize36Align4 {
	var _u UnionSize36Align4
	_u.SetVariant(variant)
	return _u
}

type I_unionOfUnionTag uint64

const (
	UnionOfUnionUnused1      = 1 // 0x00000001
	UnionOfUnionSize8align4  = 2 // 0x00000002
	UnionOfUnionSize12align4 = 3 // 0x00000003
	UnionOfUnionUnused2      = 4 // 0x00000004
	UnionOfUnionSize24align8 = 5 // 0x00000005
)

type UnionOfUnion struct {
	I_unionOfUnionTag `fidl:"x!,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	Unused1           uint8             `fidl:"1"`
	Size8align4       UnionSize8Align4  `fidl:"2"`
	Size12align4      UnionSize12Align4 `fidl:"3"`
	Unused2           uint8             `fidl:"4"`
	Size24align8      UnionSize24Align8 `fidl:"5"`
}

func (_m *UnionOfUnion) Which() I_unionOfUnionTag {
	return _m.I_unionOfUnionTag
}

func (_m *UnionOfUnion) Ordinal() uint64 {
	return uint64(_m.I_unionOfUnionTag)
}

func (_m *UnionOfUnion) SetUnused1(unused1 uint8) {
	_m.I_unionOfUnionTag = UnionOfUnionUnused1
	_m.Unused1 = unused1
}

func UnionOfUnionWithUnused1(unused1 uint8) UnionOfUnion {
	var _u UnionOfUnion
	_u.SetUnused1(unused1)
	return _u
}

func (_m *UnionOfUnion) SetSize8align4(size8align4 UnionSize8Align4) {
	_m.I_unionOfUnionTag = UnionOfUnionSize8align4
	_m.Size8align4 = size8align4
}

func UnionOfUnionWithSize8align4(size8align4 UnionSize8Align4) UnionOfUnion {
	var _u UnionOfUnion
	_u.SetSize8align4(size8align4)
	return _u
}

func (_m *UnionOfUnion) SetSize12align4(size12align4 UnionSize12Align4) {
	_m.I_unionOfUnionTag = UnionOfUnionSize12align4
	_m.Size12align4 = size12align4
}

func UnionOfUnionWithSize12align4(size12align4 UnionSize12Align4) UnionOfUnion {
	var _u UnionOfUnion
	_u.SetSize12align4(size12align4)
	return _u
}

func (_m *UnionOfUnion) SetUnused2(unused2 uint8) {
	_m.I_unionOfUnionTag = UnionOfUnionUnused2
	_m.Unused2 = unused2
}

func UnionOfUnionWithUnused2(unused2 uint8) UnionOfUnion {
	var _u UnionOfUnion
	_u.SetUnused2(unused2)
	return _u
}

func (_m *UnionOfUnion) SetSize24align8(size24align8 UnionSize24Align8) {
	_m.I_unionOfUnionTag = UnionOfUnionSize24align8
	_m.Size24align8 = size24align8
}

func UnionOfUnionWithSize24align8(size24align8 UnionSize24Align8) UnionOfUnion {
	var _u UnionOfUnion
	_u.SetSize24align8(size24align8)
	return _u
}

type I_unionWithVectorTag uint64

const (
	UnionWithVectorUnused        = 1 // 0x00000001
	UnionWithVectorVectorOfUint8 = 2 // 0x00000002
	UnionWithVectorS             = 3 // 0x00000003
	UnionWithVectorVectorS3A1    = 4 // 0x00000004
	UnionWithVectorVectorS3A2    = 5 // 0x00000005
	UnionWithVectorHandles       = 6 // 0x00000006
	UnionWithVectorArrayS3A1     = 7 // 0x00000007
	UnionWithVectorArrayS3A2     = 8 // 0x00000008
	UnionWithVectorVectorUnion   = 9 // 0x00000009
)

type UnionWithVector struct {
	I_unionWithVectorTag `fidl:"x!,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	Unused               uint8                `fidl:"1"`
	VectorOfUint8        []uint8              `fidl:"2,"`
	S                    string               `fidl:"3,"`
	VectorS3A1           []StructSize3Align1  `fidl:"4,"`
	VectorS3A2           []StructSize3Align2  `fidl:"5,"`
	Handles              []uint32             `fidl:"6,"`
	ArrayS3A1            [2]StructSize3Align1 `fidl:"7"`
	ArrayS3A2            [2]StructSize3Align2 `fidl:"8"`
	VectorUnion          []UnionSize8Align4   `fidl:"9,"`
}

func (_m *UnionWithVector) Which() I_unionWithVectorTag {
	return _m.I_unionWithVectorTag
}

func (_m *UnionWithVector) Ordinal() uint64 {
	return uint64(_m.I_unionWithVectorTag)
}

func (_m *UnionWithVector) SetUnused(unused uint8) {
	_m.I_unionWithVectorTag = UnionWithVectorUnused
	_m.Unused = unused
}

func UnionWithVectorWithUnused(unused uint8) UnionWithVector {
	var _u UnionWithVector
	_u.SetUnused(unused)
	return _u
}

func (_m *UnionWithVector) SetVectorOfUint8(vectorOfUint8 []uint8) {
	_m.I_unionWithVectorTag = UnionWithVectorVectorOfUint8
	_m.VectorOfUint8 = vectorOfUint8
}

func UnionWithVectorWithVectorOfUint8(vectorOfUint8 []uint8) UnionWithVector {
	var _u UnionWithVector
	_u.SetVectorOfUint8(vectorOfUint8)
	return _u
}

func (_m *UnionWithVector) SetS(s string) {
	_m.I_unionWithVectorTag = UnionWithVectorS
	_m.S = s
}

func UnionWithVectorWithS(s string) UnionWithVector {
	var _u UnionWithVector
	_u.SetS(s)
	return _u
}

func (_m *UnionWithVector) SetVectorS3A1(vectorS3A1 []StructSize3Align1) {
	_m.I_unionWithVectorTag = UnionWithVectorVectorS3A1
	_m.VectorS3A1 = vectorS3A1
}

func UnionWithVectorWithVectorS3A1(vectorS3A1 []StructSize3Align1) UnionWithVector {
	var _u UnionWithVector
	_u.SetVectorS3A1(vectorS3A1)
	return _u
}

func (_m *UnionWithVector) SetVectorS3A2(vectorS3A2 []StructSize3Align2) {
	_m.I_unionWithVectorTag = UnionWithVectorVectorS3A2
	_m.VectorS3A2 = vectorS3A2
}

func UnionWithVectorWithVectorS3A2(vectorS3A2 []StructSize3Align2) UnionWithVector {
	var _u UnionWithVector
	_u.SetVectorS3A2(vectorS3A2)
	return _u
}

func (_m *UnionWithVector) SetHandles(handles []uint32) {
	_m.I_unionWithVectorTag = UnionWithVectorHandles
	_m.Handles = handles
}

func UnionWithVectorWithHandles(handles []uint32) UnionWithVector {
	var _u UnionWithVector
	_u.SetHandles(handles)
	return _u
}

func (_m *UnionWithVector) SetArrayS3A1(arrayS3A1 [2]StructSize3Align1) {
	_m.I_unionWithVectorTag = UnionWithVectorArrayS3A1
	_m.ArrayS3A1 = arrayS3A1
}

func UnionWithVectorWithArrayS3A1(arrayS3A1 [2]StructSize3Align1) UnionWithVector {
	var _u UnionWithVector
	_u.SetArrayS3A1(arrayS3A1)
	return _u
}

func (_m *UnionWithVector) SetArrayS3A2(arrayS3A2 [2]StructSize3Align2) {
	_m.I_unionWithVectorTag = UnionWithVectorArrayS3A2
	_m.ArrayS3A2 = arrayS3A2
}

func UnionWithVectorWithArrayS3A2(arrayS3A2 [2]StructSize3Align2) UnionWithVector {
	var _u UnionWithVector
	_u.SetArrayS3A2(arrayS3A2)
	return _u
}

func (_m *UnionWithVector) SetVectorUnion(vectorUnion []UnionSize8Align4) {
	_m.I_unionWithVectorTag = UnionWithVectorVectorUnion
	_m.VectorUnion = vectorUnion
}

func UnionWithVectorWithVectorUnion(vectorUnion []UnionSize8Align4) UnionWithVector {
	var _u UnionWithVector
	_u.SetVectorUnion(vectorUnion)
	return _u
}

type I_stringUnionTag uint64

const (
	StringUnionUnused = 1 // 0x00000001
	StringUnionS      = 2 // 0x00000002
	StringUnionU8     = 3 // 0x00000003
)

type StringUnion struct {
	I_stringUnionTag `fidl:"x!,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	Unused           uint8  `fidl:"1"`
	S                string `fidl:"2,"`
	U8               uint8  `fidl:"3"`
}

func (_m *StringUnion) Which() I_stringUnionTag {
	return _m.I_stringUnionTag
}

func (_m *StringUnion) Ordinal() uint64 {
	return uint64(_m.I_stringUnionTag)
}

func (_m *StringUnion) SetUnused(unused uint8) {
	_m.I_stringUnionTag = StringUnionUnused
	_m.Unused = unused
}

func StringUnionWithUnused(unused uint8) StringUnion {
	var _u StringUnion
	_u.SetUnused(unused)
	return _u
}

func (_m *StringUnion) SetS(s string) {
	_m.I_stringUnionTag = StringUnionS
	_m.S = s
}

func StringUnionWithS(s string) StringUnion {
	var _u StringUnion
	_u.SetS(s)
	return _u
}

func (_m *StringUnion) SetU8(u8 uint8) {
	_m.I_stringUnionTag = StringUnionU8
	_m.U8 = u8
}

func StringUnionWithU8(u8 uint8) StringUnion {
	var _u StringUnion
	_u.SetU8(u8)
	return _u
}

type I_emptyStructUnionTag uint64

const (
	EmptyStructUnionUnused = 1 // 0x00000001
	EmptyStructUnionEs     = 2 // 0x00000002
)

type EmptyStructUnion struct {
	I_emptyStructUnionTag `fidl:"x!,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	Unused                uint8                  `fidl:"1"`
	Es                    TransformerEmptyStruct `fidl:"2"`
}

func (_m *EmptyStructUnion) Which() I_emptyStructUnionTag {
	return _m.I_emptyStructUnionTag
}

func (_m *EmptyStructUnion) Ordinal() uint64 {
	return uint64(_m.I_emptyStructUnionTag)
}

func (_m *EmptyStructUnion) SetUnused(unused uint8) {
	_m.I_emptyStructUnionTag = EmptyStructUnionUnused
	_m.Unused = unused
}

func EmptyStructUnionWithUnused(unused uint8) EmptyStructUnion {
	var _u EmptyStructUnion
	_u.SetUnused(unused)
	return _u
}

func (_m *EmptyStructUnion) SetEs(es TransformerEmptyStruct) {
	_m.I_emptyStructUnionTag = EmptyStructUnionEs
	_m.Es = es
}

func EmptyStructUnionWithEs(es TransformerEmptyStruct) EmptyStructUnion {
	var _u EmptyStructUnion
	_u.SetEs(es)
	return _u
}

type I_unionAtTheBottomTag uint64

const (
	UnionAtTheBottomUnused1 = 1 // 0x00000001
	UnionAtTheBottomUnused2 = 2 // 0x00000002
	UnionAtTheBottomTiny    = 3 // 0x00000003
)

type UnionAtTheBottom struct {
	I_unionAtTheBottomTag `fidl:"x!,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	Unused1               uint8 `fidl:"1"`
	Unused2               uint8 `fidl:"2"`
	Tiny                  uint8 `fidl:"3"`
}

func (_m *UnionAtTheBottom) Which() I_unionAtTheBottomTag {
	return _m.I_unionAtTheBottomTag
}

func (_m *UnionAtTheBottom) Ordinal() uint64 {
	return uint64(_m.I_unionAtTheBottomTag)
}

func (_m *UnionAtTheBottom) SetUnused1(unused1 uint8) {
	_m.I_unionAtTheBottomTag = UnionAtTheBottomUnused1
	_m.Unused1 = unused1
}

func UnionAtTheBottomWithUnused1(unused1 uint8) UnionAtTheBottom {
	var _u UnionAtTheBottom
	_u.SetUnused1(unused1)
	return _u
}

func (_m *UnionAtTheBottom) SetUnused2(unused2 uint8) {
	_m.I_unionAtTheBottomTag = UnionAtTheBottomUnused2
	_m.Unused2 = unused2
}

func UnionAtTheBottomWithUnused2(unused2 uint8) UnionAtTheBottom {
	var _u UnionAtTheBottom
	_u.SetUnused2(unused2)
	return _u
}

func (_m *UnionAtTheBottom) SetTiny(tiny uint8) {
	_m.I_unionAtTheBottomTag = UnionAtTheBottomTiny
	_m.Tiny = tiny
}

func UnionAtTheBottomWithTiny(tiny uint8) UnionAtTheBottom {
	var _u UnionAtTheBottom
	_u.SetTiny(tiny)
	return _u
}

type I_unionOfXUnionThenTableThenXUnionThenUnionTag uint64

const (
	UnionOfXUnionThenTableThenXUnionThenUnionUnused1 = 1 // 0x00000001
	UnionOfXUnionThenTableThenXUnionThenUnionVariant = 3 // 0x00000003
)

type UnionOfXUnionThenTableThenXUnionThenUnion struct {
	I_unionOfXUnionThenTableThenXUnionThenUnionTag `fidl:"x!,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	Unused1                                        uint8                            `fidl:"1"`
	Variant                                        XUnionOfTableThenXUnionThenUnion `fidl:"3"`
}

func (_m *UnionOfXUnionThenTableThenXUnionThenUnion) Which() I_unionOfXUnionThenTableThenXUnionThenUnionTag {
	return _m.I_unionOfXUnionThenTableThenXUnionThenUnionTag
}

func (_m *UnionOfXUnionThenTableThenXUnionThenUnion) Ordinal() uint64 {
	return uint64(_m.I_unionOfXUnionThenTableThenXUnionThenUnionTag)
}

func (_m *UnionOfXUnionThenTableThenXUnionThenUnion) SetUnused1(unused1 uint8) {
	_m.I_unionOfXUnionThenTableThenXUnionThenUnionTag = UnionOfXUnionThenTableThenXUnionThenUnionUnused1
	_m.Unused1 = unused1
}

func UnionOfXUnionThenTableThenXUnionThenUnionWithUnused1(unused1 uint8) UnionOfXUnionThenTableThenXUnionThenUnion {
	var _u UnionOfXUnionThenTableThenXUnionThenUnion
	_u.SetUnused1(unused1)
	return _u
}

func (_m *UnionOfXUnionThenTableThenXUnionThenUnion) SetVariant(variant XUnionOfTableThenXUnionThenUnion) {
	_m.I_unionOfXUnionThenTableThenXUnionThenUnionTag = UnionOfXUnionThenTableThenXUnionThenUnionVariant
	_m.Variant = variant
}

func UnionOfXUnionThenTableThenXUnionThenUnionWithVariant(variant XUnionOfTableThenXUnionThenUnion) UnionOfXUnionThenTableThenXUnionThenUnion {
	var _u UnionOfXUnionThenTableThenXUnionThenUnion
	_u.SetVariant(variant)
	return _u
}

type I_stringBoolUnionTag uint64

const (
	StringBoolUnionS = 1 // 0x00000001
	StringBoolUnionB = 2 // 0x00000002
)

type StringBoolUnion struct {
	I_stringBoolUnionTag `fidl:"x!,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	S                    string `fidl:"1,"`
	B                    bool   `fidl:"2"`
}

func (_m *StringBoolUnion) Which() I_stringBoolUnionTag {
	return _m.I_stringBoolUnionTag
}

func (_m *StringBoolUnion) Ordinal() uint64 {
	return uint64(_m.I_stringBoolUnionTag)
}

func (_m *StringBoolUnion) SetS(s string) {
	_m.I_stringBoolUnionTag = StringBoolUnionS
	_m.S = s
}

func StringBoolUnionWithS(s string) StringBoolUnion {
	var _u StringBoolUnion
	_u.SetS(s)
	return _u
}

func (_m *StringBoolUnion) SetB(b bool) {
	_m.I_stringBoolUnionTag = StringBoolUnionB
	_m.B = b
}

func StringBoolUnionWithB(b bool) StringBoolUnion {
	var _u StringBoolUnion
	_u.SetB(b)
	return _u
}

type I_regression9ResultTag uint64

const (
	Regression9ResultOk    = 1 // 0x00000001
	Regression9ResultError = 2 // 0x00000002
)

type Regression9Result struct {
	I_regression9ResultTag `fidl:"x!,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	Ok                     Regression9Value `fidl:"1"`
	Error                  uint32           `fidl:"2"`
}

func (_m *Regression9Result) Which() I_regression9ResultTag {
	return _m.I_regression9ResultTag
}

func (_m *Regression9Result) Ordinal() uint64 {
	return uint64(_m.I_regression9ResultTag)
}

func (_m *Regression9Result) SetOk(ok Regression9Value) {
	_m.I_regression9ResultTag = Regression9ResultOk
	_m.Ok = ok
}

func Regression9ResultWithOk(ok Regression9Value) Regression9Result {
	var _u Regression9Result
	_u.SetOk(ok)
	return _u
}

func (_m *Regression9Result) SetError(error uint32) {
	_m.I_regression9ResultTag = Regression9ResultError
	_m.Error = error
}

func Regression9ResultWithError(error uint32) Regression9Result {
	var _u Regression9Result
	_u.SetError(error)
	return _u
}

type I_unionWithRegression10TableTag uint64

const (
	UnionWithRegression10TableUnused = 1 // 0x00000001
	UnionWithRegression10TableAtV2   = 3 // 0x00000003
)

type UnionWithRegression10Table struct {
	I_unionWithRegression10TableTag `fidl:"x!,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	Unused                          uint8               `fidl:"1"`
	AtV2                            Regression10TableV2 `fidl:"3"`
}

func (_m *UnionWithRegression10Table) Which() I_unionWithRegression10TableTag {
	return _m.I_unionWithRegression10TableTag
}

func (_m *UnionWithRegression10Table) Ordinal() uint64 {
	return uint64(_m.I_unionWithRegression10TableTag)
}

func (_m *UnionWithRegression10Table) SetUnused(unused uint8) {
	_m.I_unionWithRegression10TableTag = UnionWithRegression10TableUnused
	_m.Unused = unused
}

func UnionWithRegression10TableWithUnused(unused uint8) UnionWithRegression10Table {
	var _u UnionWithRegression10Table
	_u.SetUnused(unused)
	return _u
}

func (_m *UnionWithRegression10Table) SetAtV2(atV2 Regression10TableV2) {
	_m.I_unionWithRegression10TableTag = UnionWithRegression10TableAtV2
	_m.AtV2 = atV2
}

func UnionWithRegression10TableWithAtV2(atV2 Regression10TableV2) UnionWithRegression10Table {
	var _u UnionWithRegression10Table
	_u.SetAtV2(atV2)
	return _u
}

type I_unionWithVectorOfVectorsTag uint64

const (
	UnionWithVectorOfVectorsV = 1 // 0x00000001
)

type UnionWithVectorOfVectors struct {
	I_unionWithVectorOfVectorsTag `fidl:"x!,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	V                             [][]*StructSize3Align1 `fidl:"1,,"`
}

func (_m *UnionWithVectorOfVectors) Which() I_unionWithVectorOfVectorsTag {
	return _m.I_unionWithVectorOfVectorsTag
}

func (_m *UnionWithVectorOfVectors) Ordinal() uint64 {
	return uint64(_m.I_unionWithVectorOfVectorsTag)
}

func (_m *UnionWithVectorOfVectors) SetV(v [][]*StructSize3Align1) {
	_m.I_unionWithVectorOfVectorsTag = UnionWithVectorOfVectorsV
	_m.V = v
}

func UnionWithVectorOfVectorsWithV(v [][]*StructSize3Align1) UnionWithVectorOfVectors {
	var _u UnionWithVectorOfVectors
	_u.SetV(v)
	return _u
}

type I_compatUnionTag uint64

const (
	CompatUnionS = 1 // 0x00000001
	CompatUnionB = 2 // 0x00000002
)

type CompatUnion struct {
	I_compatUnionTag `fidl:"x!,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	S                string `fidl:"1,"`
	B                bool   `fidl:"2"`
}

func (_m *CompatUnion) Which() I_compatUnionTag {
	return _m.I_compatUnionTag
}

func (_m *CompatUnion) Ordinal() uint64 {
	return uint64(_m.I_compatUnionTag)
}

func (_m *CompatUnion) SetS(s string) {
	_m.I_compatUnionTag = CompatUnionS
	_m.S = s
}

func CompatUnionWithS(s string) CompatUnion {
	var _u CompatUnion
	_u.SetS(s)
	return _u
}

func (_m *CompatUnion) SetB(b bool) {
	_m.I_compatUnionTag = CompatUnionB
	_m.B = b
}

func CompatUnionWithB(b bool) CompatUnion {
	var _u CompatUnion
	_u.SetB(b)
	return _u
}

type I_unionWithBoundStringTag uint64

const (
	UnionWithBoundStringBoundFiveStr = 1 // 0x00000001
)

type UnionWithBoundString struct {
	I_unionWithBoundStringTag `fidl:"x!,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	BoundFiveStr              string `fidl:"1,5"`
}

func (_m *UnionWithBoundString) Which() I_unionWithBoundStringTag {
	return _m.I_unionWithBoundStringTag
}

func (_m *UnionWithBoundString) Ordinal() uint64 {
	return uint64(_m.I_unionWithBoundStringTag)
}

func (_m *UnionWithBoundString) SetBoundFiveStr(boundFiveStr string) {
	_m.I_unionWithBoundStringTag = UnionWithBoundStringBoundFiveStr
	_m.BoundFiveStr = boundFiveStr
}

func UnionWithBoundStringWithBoundFiveStr(boundFiveStr string) UnionWithBoundString {
	var _u UnionWithBoundString
	_u.SetBoundFiveStr(boundFiveStr)
	return _u
}

type I_singleVariantUnionTag uint64

const (
	SingleVariantUnionX = 1 // 0x00000001
)

type SingleVariantUnion struct {
	I_singleVariantUnionTag `fidl:"x!,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	X                       uint32 `fidl:"1"`
}

func (_m *SingleVariantUnion) Which() I_singleVariantUnionTag {
	return _m.I_singleVariantUnionTag
}

func (_m *SingleVariantUnion) Ordinal() uint64 {
	return uint64(_m.I_singleVariantUnionTag)
}

func (_m *SingleVariantUnion) SetX(x uint32) {
	_m.I_singleVariantUnionTag = SingleVariantUnionX
	_m.X = x
}

func SingleVariantUnionWithX(x uint32) SingleVariantUnion {
	var _u SingleVariantUnion
	_u.SetX(x)
	return _u
}

type I_reverseOrdinalUnionTag uint64

const (
	ReverseOrdinalUnionZ = 1 // 0x00000001
	ReverseOrdinalUnionY = 2 // 0x00000002
	ReverseOrdinalUnionX = 4 // 0x00000004
)

type ReverseOrdinalUnion struct {
	I_reverseOrdinalUnionTag `fidl:"x!,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	Z                        uint32 `fidl:"1"`
	Y                        bool   `fidl:"2"`
	X                        int64  `fidl:"4"`
}

func (_m *ReverseOrdinalUnion) Which() I_reverseOrdinalUnionTag {
	return _m.I_reverseOrdinalUnionTag
}

func (_m *ReverseOrdinalUnion) Ordinal() uint64 {
	return uint64(_m.I_reverseOrdinalUnionTag)
}

func (_m *ReverseOrdinalUnion) SetZ(z uint32) {
	_m.I_reverseOrdinalUnionTag = ReverseOrdinalUnionZ
	_m.Z = z
}

func ReverseOrdinalUnionWithZ(z uint32) ReverseOrdinalUnion {
	var _u ReverseOrdinalUnion
	_u.SetZ(z)
	return _u
}

func (_m *ReverseOrdinalUnion) SetY(y bool) {
	_m.I_reverseOrdinalUnionTag = ReverseOrdinalUnionY
	_m.Y = y
}

func ReverseOrdinalUnionWithY(y bool) ReverseOrdinalUnion {
	var _u ReverseOrdinalUnion
	_u.SetY(y)
	return _u
}

func (_m *ReverseOrdinalUnion) SetX(x int64) {
	_m.I_reverseOrdinalUnionTag = ReverseOrdinalUnionX
	_m.X = x
}

func ReverseOrdinalUnionWithX(x int64) ReverseOrdinalUnion {
	var _u ReverseOrdinalUnion
	_u.SetX(x)
	return _u
}

type I_simpleUnionTag uint64

const (
	SimpleUnionI32 = 1 // 0x00000001
	SimpleUnionI64 = 2 // 0x00000002
	SimpleUnionS   = 3 // 0x00000003
	SimpleUnionStr = 4 // 0x00000004
)

type SimpleUnion struct {
	I_simpleUnionTag `fidl:"x!,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	I32              int32       `fidl:"1"`
	I64              int64       `fidl:"2"`
	S                Int64Struct `fidl:"3"`
	Str              string      `fidl:"4,"`
}

func (_m *SimpleUnion) Which() I_simpleUnionTag {
	return _m.I_simpleUnionTag
}

func (_m *SimpleUnion) Ordinal() uint64 {
	return uint64(_m.I_simpleUnionTag)
}

func (_m *SimpleUnion) SetI32(i32 int32) {
	_m.I_simpleUnionTag = SimpleUnionI32
	_m.I32 = i32
}

func SimpleUnionWithI32(i32 int32) SimpleUnion {
	var _u SimpleUnion
	_u.SetI32(i32)
	return _u
}

func (_m *SimpleUnion) SetI64(i64 int64) {
	_m.I_simpleUnionTag = SimpleUnionI64
	_m.I64 = i64
}

func SimpleUnionWithI64(i64 int64) SimpleUnion {
	var _u SimpleUnion
	_u.SetI64(i64)
	return _u
}

func (_m *SimpleUnion) SetS(s Int64Struct) {
	_m.I_simpleUnionTag = SimpleUnionS
	_m.S = s
}

func SimpleUnionWithS(s Int64Struct) SimpleUnion {
	var _u SimpleUnion
	_u.SetS(s)
	return _u
}

func (_m *SimpleUnion) SetStr(str string) {
	_m.I_simpleUnionTag = SimpleUnionStr
	_m.Str = str
}

func SimpleUnionWithStr(str string) SimpleUnion {
	var _u SimpleUnion
	_u.SetStr(str)
	return _u
}

type I_xUnionWithEmptyStructTag uint64

const (
	XUnionWithEmptyStruct_unknownData = 0          // 0x00000000
	XUnionWithEmptyStructS            = 1956241662 // 0x7499e0fe
)

type XUnionWithEmptyStruct struct {
	I_xUnionWithEmptyStructTag `fidl:"x,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	I_unknownData              []byte
	S                          EmptyStruct `fidl:"1956241662"`
}

func (_m *XUnionWithEmptyStruct) Which() I_xUnionWithEmptyStructTag {
	switch _m.I_xUnionWithEmptyStructTag {
	case 1956241662:
		return XUnionWithEmptyStructS
	default:
		return XUnionWithEmptyStruct_unknownData
	}
}

func (_m *XUnionWithEmptyStruct) Ordinal() uint64 {
	return uint64(_m.I_xUnionWithEmptyStructTag)
}

func (_m *XUnionWithEmptyStruct) SetS(s EmptyStruct) {
	_m.I_xUnionWithEmptyStructTag = XUnionWithEmptyStructS
	_m.S = s
}

func XUnionWithEmptyStructWithS(s EmptyStruct) XUnionWithEmptyStruct {
	var _u XUnionWithEmptyStruct
	_u.SetS(s)
	return _u
}

type I_xUnionWithStructTag uint64

const (
	XUnionWithStruct_unknownData = 0         // 0x00000000
	XUnionWithStructS            = 423517204 // 0x193e5c14
)

type XUnionWithStruct struct {
	I_xUnionWithStructTag `fidl:"x,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	I_unknownData         []byte
	S                     StructSize3Align1 `fidl:"423517204"`
}

func (_m *XUnionWithStruct) Which() I_xUnionWithStructTag {
	switch _m.I_xUnionWithStructTag {
	case 423517204:
		return XUnionWithStructS
	default:
		return XUnionWithStruct_unknownData
	}
}

func (_m *XUnionWithStruct) Ordinal() uint64 {
	return uint64(_m.I_xUnionWithStructTag)
}

func (_m *XUnionWithStruct) SetS(s StructSize3Align1) {
	_m.I_xUnionWithStructTag = XUnionWithStructS
	_m.S = s
}

func XUnionWithStructWithS(s StructSize3Align1) XUnionWithStruct {
	var _u XUnionWithStruct
	_u.SetS(s)
	return _u
}

type I_xUnionWithXUnionTag uint64

const (
	XUnionWithXUnion_unknownData = 0          // 0x00000000
	XUnionWithXUnionXu           = 1812359455 // 0x6c06691f
)

type XUnionWithXUnion struct {
	I_xUnionWithXUnionTag `fidl:"x,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	I_unknownData         []byte
	Xu                    XUnionWithStruct `fidl:"1812359455"`
}

func (_m *XUnionWithXUnion) Which() I_xUnionWithXUnionTag {
	switch _m.I_xUnionWithXUnionTag {
	case 1812359455:
		return XUnionWithXUnionXu
	default:
		return XUnionWithXUnion_unknownData
	}
}

func (_m *XUnionWithXUnion) Ordinal() uint64 {
	return uint64(_m.I_xUnionWithXUnionTag)
}

func (_m *XUnionWithXUnion) SetXu(xu XUnionWithStruct) {
	_m.I_xUnionWithXUnionTag = XUnionWithXUnionXu
	_m.Xu = xu
}

func XUnionWithXUnionWithXu(xu XUnionWithStruct) XUnionWithXUnion {
	var _u XUnionWithXUnion
	_u.SetXu(xu)
	return _u
}

type I_xUnionWithUnionsTag uint64

const (
	XUnionWithUnions_unknownData = 0          // 0x00000000
	XUnionWithUnionsU1           = 684009751  // 0x28c52917
	XUnionWithUnionsU2           = 1971727256 // 0x75862b98
)

type XUnionWithUnions struct {
	I_xUnionWithUnionsTag `fidl:"x,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	I_unknownData         []byte
	U1                    UnionSize8Align4  `fidl:"684009751"`
	U2                    UnionSize12Align4 `fidl:"1971727256"`
}

func (_m *XUnionWithUnions) Which() I_xUnionWithUnionsTag {
	switch _m.I_xUnionWithUnionsTag {
	case 684009751:
		return XUnionWithUnionsU1
	case 1971727256:
		return XUnionWithUnionsU2
	default:
		return XUnionWithUnions_unknownData
	}
}

func (_m *XUnionWithUnions) Ordinal() uint64 {
	return uint64(_m.I_xUnionWithUnionsTag)
}

func (_m *XUnionWithUnions) SetU1(u1 UnionSize8Align4) {
	_m.I_xUnionWithUnionsTag = XUnionWithUnionsU1
	_m.U1 = u1
}

func XUnionWithUnionsWithU1(u1 UnionSize8Align4) XUnionWithUnions {
	var _u XUnionWithUnions
	_u.SetU1(u1)
	return _u
}

func (_m *XUnionWithUnions) SetU2(u2 UnionSize12Align4) {
	_m.I_xUnionWithUnionsTag = XUnionWithUnionsU2
	_m.U2 = u2
}

func XUnionWithUnionsWithU2(u2 UnionSize12Align4) XUnionWithUnions {
	var _u XUnionWithUnions
	_u.SetU2(u2)
	return _u
}

type I_xUnionOfUnionTag uint64

const (
	XUnionOfUnion_unknownData = 0         // 0x00000000
	XUnionOfUnionVariant      = 941753748 // 0x38220594
)

type XUnionOfUnion struct {
	I_xUnionOfUnionTag `fidl:"x,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	I_unknownData      []byte
	Variant            UnionAtTheBottom `fidl:"941753748"`
}

func (_m *XUnionOfUnion) Which() I_xUnionOfUnionTag {
	switch _m.I_xUnionOfUnionTag {
	case 941753748:
		return XUnionOfUnionVariant
	default:
		return XUnionOfUnion_unknownData
	}
}

func (_m *XUnionOfUnion) Ordinal() uint64 {
	return uint64(_m.I_xUnionOfUnionTag)
}

func (_m *XUnionOfUnion) SetVariant(variant UnionAtTheBottom) {
	_m.I_xUnionOfUnionTag = XUnionOfUnionVariant
	_m.Variant = variant
}

func XUnionOfUnionWithVariant(variant UnionAtTheBottom) XUnionOfUnion {
	var _u XUnionOfUnion
	_u.SetVariant(variant)
	return _u
}

type I_xUnionOfTableThenXUnionThenUnionTag uint64

const (
	XUnionOfTableThenXUnionThenUnion_unknownData = 0         // 0x00000000
	XUnionOfTableThenXUnionThenUnionVariant      = 582508878 // 0x22b8614e
)

type XUnionOfTableThenXUnionThenUnion struct {
	I_xUnionOfTableThenXUnionThenUnionTag `fidl:"x,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	I_unknownData                         []byte
	Variant                               TableOfXUnionThenUnion `fidl:"582508878"`
}

func (_m *XUnionOfTableThenXUnionThenUnion) Which() I_xUnionOfTableThenXUnionThenUnionTag {
	switch _m.I_xUnionOfTableThenXUnionThenUnionTag {
	case 582508878:
		return XUnionOfTableThenXUnionThenUnionVariant
	default:
		return XUnionOfTableThenXUnionThenUnion_unknownData
	}
}

func (_m *XUnionOfTableThenXUnionThenUnion) Ordinal() uint64 {
	return uint64(_m.I_xUnionOfTableThenXUnionThenUnionTag)
}

func (_m *XUnionOfTableThenXUnionThenUnion) SetVariant(variant TableOfXUnionThenUnion) {
	_m.I_xUnionOfTableThenXUnionThenUnionTag = XUnionOfTableThenXUnionThenUnionVariant
	_m.Variant = variant
}

func XUnionOfTableThenXUnionThenUnionWithVariant(variant TableOfXUnionThenUnion) XUnionOfTableThenXUnionThenUnion {
	var _u XUnionOfTableThenXUnionThenUnion
	_u.SetVariant(variant)
	return _u
}

type I_compatXUnionTag uint64

const (
	CompatXUnion_unknownData = 0          // 0x00000000
	CompatXUnionS            = 1526263720 // 0x5af8efa8
	CompatXUnionB            = 1399571856 // 0x536bc590
)

type CompatXUnion struct {
	I_compatXUnionTag `fidl:"x,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	I_unknownData     []byte
	S                 string `fidl:"1526263720,"`
	B                 bool   `fidl:"1399571856"`
}

func (_m *CompatXUnion) Which() I_compatXUnionTag {
	switch _m.I_compatXUnionTag {
	case 1526263720:
		return CompatXUnionS
	case 1399571856:
		return CompatXUnionB
	default:
		return CompatXUnion_unknownData
	}
}

func (_m *CompatXUnion) Ordinal() uint64 {
	return uint64(_m.I_compatXUnionTag)
}

func (_m *CompatXUnion) SetS(s string) {
	_m.I_compatXUnionTag = CompatXUnionS
	_m.S = s
}

func CompatXUnionWithS(s string) CompatXUnion {
	var _u CompatXUnion
	_u.SetS(s)
	return _u
}

func (_m *CompatXUnion) SetB(b bool) {
	_m.I_compatXUnionTag = CompatXUnionB
	_m.B = b
}

func CompatXUnionWithB(b bool) CompatXUnion {
	var _u CompatXUnion
	_u.SetB(b)
	return _u
}

type I_sampleXUnionTag uint64

const (
	SampleXUnion_unknownData = 0          // 0x00000000
	SampleXUnionU            = 949769906  // 0x389c56b2
	SampleXUnionSu           = 2033143581 // 0x792f4f1d
	SampleXUnionSt           = 35514581   // 0x021de8d5
)

type SampleXUnion struct {
	I_sampleXUnionTag `fidl:"x,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	I_unknownData     []byte
	U                 uint32      `fidl:"949769906"`
	Su                SimpleUnion `fidl:"2033143581"`
	St                SimpleTable `fidl:"35514581"`
}

func (_m *SampleXUnion) Which() I_sampleXUnionTag {
	switch _m.I_sampleXUnionTag {
	case 949769906:
		return SampleXUnionU
	case 2033143581:
		return SampleXUnionSu
	case 35514581:
		return SampleXUnionSt
	default:
		return SampleXUnion_unknownData
	}
}

func (_m *SampleXUnion) Ordinal() uint64 {
	return uint64(_m.I_sampleXUnionTag)
}

func (_m *SampleXUnion) SetU(u uint32) {
	_m.I_sampleXUnionTag = SampleXUnionU
	_m.U = u
}

func SampleXUnionWithU(u uint32) SampleXUnion {
	var _u SampleXUnion
	_u.SetU(u)
	return _u
}

func (_m *SampleXUnion) SetSu(su SimpleUnion) {
	_m.I_sampleXUnionTag = SampleXUnionSu
	_m.Su = su
}

func SampleXUnionWithSu(su SimpleUnion) SampleXUnion {
	var _u SampleXUnion
	_u.SetSu(su)
	return _u
}

func (_m *SampleXUnion) SetSt(st SimpleTable) {
	_m.I_sampleXUnionTag = SampleXUnionSt
	_m.St = st
}

func SampleXUnionWithSt(st SimpleTable) SampleXUnion {
	var _u SampleXUnion
	_u.SetSt(st)
	return _u
}

type I_sampleStrictXUnionTag uint64

const (
	SampleStrictXUnionU  = 149088882 // 0x08e2ea72
	SampleStrictXUnionSu = 670279483 // 0x27f3a73b
	SampleStrictXUnionSt = 925062383 // 0x372354ef
)

type SampleStrictXUnion struct {
	I_sampleStrictXUnionTag `fidl:"x!,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	U                       uint32      `fidl:"149088882"`
	Su                      SimpleUnion `fidl:"670279483"`
	St                      SimpleTable `fidl:"925062383"`
}

func (_m *SampleStrictXUnion) Which() I_sampleStrictXUnionTag {
	return _m.I_sampleStrictXUnionTag
}

func (_m *SampleStrictXUnion) Ordinal() uint64 {
	return uint64(_m.I_sampleStrictXUnionTag)
}

func (_m *SampleStrictXUnion) SetU(u uint32) {
	_m.I_sampleStrictXUnionTag = SampleStrictXUnionU
	_m.U = u
}

func SampleStrictXUnionWithU(u uint32) SampleStrictXUnion {
	var _u SampleStrictXUnion
	_u.SetU(u)
	return _u
}

func (_m *SampleStrictXUnion) SetSu(su SimpleUnion) {
	_m.I_sampleStrictXUnionTag = SampleStrictXUnionSu
	_m.Su = su
}

func SampleStrictXUnionWithSu(su SimpleUnion) SampleStrictXUnion {
	var _u SampleStrictXUnion
	_u.SetSu(su)
	return _u
}

func (_m *SampleStrictXUnion) SetSt(st SimpleTable) {
	_m.I_sampleStrictXUnionTag = SampleStrictXUnionSt
	_m.St = st
}

func SampleStrictXUnionWithSt(st SimpleTable) SampleStrictXUnion {
	var _u SampleStrictXUnion
	_u.SetSt(st)
	return _u
}

type XUnionInTable struct {
	_             struct{} `fidl:"t,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	Before        string   `fidl:"1,"`
	BeforePresent bool
	Xu            SampleXUnion `fidl:"2"`
	XuPresent     bool
	After         string `fidl:"3,"`
	AfterPresent  bool
}

func (u *XUnionInTable) SetBefore(before string) {
	u.Before = before
	u.BeforePresent = true
}

func (u *XUnionInTable) GetBefore() string {
	return u.Before
}

func (u *XUnionInTable) GetBeforeWithDefault(_default string) string {
	if !u.HasBefore() {
		return _default
	}
	return u.Before
}

func (u *XUnionInTable) HasBefore() bool {
	return u.BeforePresent
}

func (u *XUnionInTable) ClearBefore() {
	u.BeforePresent = false
}

func (u *XUnionInTable) SetXu(xu SampleXUnion) {
	u.Xu = xu
	u.XuPresent = true
}

func (u *XUnionInTable) GetXu() SampleXUnion {
	return u.Xu
}

func (u *XUnionInTable) GetXuWithDefault(_default SampleXUnion) SampleXUnion {
	if !u.HasXu() {
		return _default
	}
	return u.Xu
}

func (u *XUnionInTable) HasXu() bool {
	return u.XuPresent
}

func (u *XUnionInTable) ClearXu() {
	u.XuPresent = false
}

func (u *XUnionInTable) SetAfter(after string) {
	u.After = after
	u.AfterPresent = true
}

func (u *XUnionInTable) GetAfter() string {
	return u.After
}

func (u *XUnionInTable) GetAfterWithDefault(_default string) string {
	if !u.HasAfter() {
		return _default
	}
	return u.After
}

func (u *XUnionInTable) HasAfter() bool {
	return u.AfterPresent
}

func (u *XUnionInTable) ClearAfter() {
	u.AfterPresent = false
}

type TableWithEmptyStruct struct {
	_        struct{}    `fidl:"t,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	S        EmptyStruct `fidl:"1"`
	SPresent bool
}

func (u *TableWithEmptyStruct) SetS(s EmptyStruct) {
	u.S = s
	u.SPresent = true
}

func (u *TableWithEmptyStruct) GetS() EmptyStruct {
	return u.S
}

func (u *TableWithEmptyStruct) GetSWithDefault(_default EmptyStruct) EmptyStruct {
	if !u.HasS() {
		return _default
	}
	return u.S
}

func (u *TableWithEmptyStruct) HasS() bool {
	return u.SPresent
}

func (u *TableWithEmptyStruct) ClearS() {
	u.SPresent = false
}

type SimpleTable struct {
	_        struct{} `fidl:"t,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	X        int64    `fidl:"1"`
	XPresent bool
	Y        int64 `fidl:"5"`
	YPresent bool
}

func (u *SimpleTable) SetX(x int64) {
	u.X = x
	u.XPresent = true
}

func (u *SimpleTable) GetX() int64 {
	return u.X
}

func (u *SimpleTable) GetXWithDefault(_default int64) int64 {
	if !u.HasX() {
		return _default
	}
	return u.X
}

func (u *SimpleTable) HasX() bool {
	return u.XPresent
}

func (u *SimpleTable) ClearX() {
	u.XPresent = false
}

func (u *SimpleTable) SetY(y int64) {
	u.Y = y
	u.YPresent = true
}

func (u *SimpleTable) GetY() int64 {
	return u.Y
}

func (u *SimpleTable) GetYWithDefault(_default int64) int64 {
	if !u.HasY() {
		return _default
	}
	return u.Y
}

func (u *SimpleTable) HasY() bool {
	return u.YPresent
}

func (u *SimpleTable) ClearY() {
	u.YPresent = false
}

type TableWithStringAndVector struct {
	_          struct{} `fidl:"t,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	Foo        string   `fidl:"1,"`
	FooPresent bool
	Bar        int32 `fidl:"2"`
	BarPresent bool
	Baz        []uint8 `fidl:"3,"`
	BazPresent bool
}

func (u *TableWithStringAndVector) SetFoo(foo string) {
	u.Foo = foo
	u.FooPresent = true
}

func (u *TableWithStringAndVector) GetFoo() string {
	return u.Foo
}

func (u *TableWithStringAndVector) GetFooWithDefault(_default string) string {
	if !u.HasFoo() {
		return _default
	}
	return u.Foo
}

func (u *TableWithStringAndVector) HasFoo() bool {
	return u.FooPresent
}

func (u *TableWithStringAndVector) ClearFoo() {
	u.FooPresent = false
}

func (u *TableWithStringAndVector) SetBar(bar int32) {
	u.Bar = bar
	u.BarPresent = true
}

func (u *TableWithStringAndVector) GetBar() int32 {
	return u.Bar
}

func (u *TableWithStringAndVector) GetBarWithDefault(_default int32) int32 {
	if !u.HasBar() {
		return _default
	}
	return u.Bar
}

func (u *TableWithStringAndVector) HasBar() bool {
	return u.BarPresent
}

func (u *TableWithStringAndVector) ClearBar() {
	u.BarPresent = false
}

func (u *TableWithStringAndVector) SetBaz(baz []uint8) {
	u.Baz = baz
	u.BazPresent = true
}

func (u *TableWithStringAndVector) GetBaz() []uint8 {
	return u.Baz
}

func (u *TableWithStringAndVector) GetBazWithDefault(_default []uint8) []uint8 {
	if !u.HasBaz() {
		return _default
	}
	return u.Baz
}

func (u *TableWithStringAndVector) HasBaz() bool {
	return u.BazPresent
}

func (u *TableWithStringAndVector) ClearBaz() {
	u.BazPresent = false
}

type ReverseOrdinalTable struct {
	_        struct{} `fidl:"t,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	Z        int64    `fidl:"1"`
	ZPresent bool
	Y        int64 `fidl:"2"`
	YPresent bool
	X        int64 `fidl:"4"`
	XPresent bool
}

func (u *ReverseOrdinalTable) SetZ(z int64) {
	u.Z = z
	u.ZPresent = true
}

func (u *ReverseOrdinalTable) GetZ() int64 {
	return u.Z
}

func (u *ReverseOrdinalTable) GetZWithDefault(_default int64) int64 {
	if !u.HasZ() {
		return _default
	}
	return u.Z
}

func (u *ReverseOrdinalTable) HasZ() bool {
	return u.ZPresent
}

func (u *ReverseOrdinalTable) ClearZ() {
	u.ZPresent = false
}

func (u *ReverseOrdinalTable) SetY(y int64) {
	u.Y = y
	u.YPresent = true
}

func (u *ReverseOrdinalTable) GetY() int64 {
	return u.Y
}

func (u *ReverseOrdinalTable) GetYWithDefault(_default int64) int64 {
	if !u.HasY() {
		return _default
	}
	return u.Y
}

func (u *ReverseOrdinalTable) HasY() bool {
	return u.YPresent
}

func (u *ReverseOrdinalTable) ClearY() {
	u.YPresent = false
}

func (u *ReverseOrdinalTable) SetX(x int64) {
	u.X = x
	u.XPresent = true
}

func (u *ReverseOrdinalTable) GetX() int64 {
	return u.X
}

func (u *ReverseOrdinalTable) GetXWithDefault(_default int64) int64 {
	if !u.HasX() {
		return _default
	}
	return u.X
}

func (u *ReverseOrdinalTable) HasX() bool {
	return u.XPresent
}

func (u *ReverseOrdinalTable) ClearX() {
	u.XPresent = false
}

type TableNoFields struct {
	_ struct{} `fidl:"t,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
}

type TableTwoReservedFields struct {
	_ struct{} `fidl:"t,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
}

type TableStructWithReservedSandwich struct {
	_         struct{}          `fidl:"t,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	S1        StructSize3Align1 `fidl:"2"`
	S1Present bool
	S2        StructSize3Align1 `fidl:"3"`
	S2Present bool
}

func (u *TableStructWithReservedSandwich) SetS1(s1 StructSize3Align1) {
	u.S1 = s1
	u.S1Present = true
}

func (u *TableStructWithReservedSandwich) GetS1() StructSize3Align1 {
	return u.S1
}

func (u *TableStructWithReservedSandwich) GetS1WithDefault(_default StructSize3Align1) StructSize3Align1 {
	if !u.HasS1() {
		return _default
	}
	return u.S1
}

func (u *TableStructWithReservedSandwich) HasS1() bool {
	return u.S1Present
}

func (u *TableStructWithReservedSandwich) ClearS1() {
	u.S1Present = false
}

func (u *TableStructWithReservedSandwich) SetS2(s2 StructSize3Align1) {
	u.S2 = s2
	u.S2Present = true
}

func (u *TableStructWithReservedSandwich) GetS2() StructSize3Align1 {
	return u.S2
}

func (u *TableStructWithReservedSandwich) GetS2WithDefault(_default StructSize3Align1) StructSize3Align1 {
	if !u.HasS2() {
		return _default
	}
	return u.S2
}

func (u *TableStructWithReservedSandwich) HasS2() bool {
	return u.S2Present
}

func (u *TableStructWithReservedSandwich) ClearS2() {
	u.S2Present = false
}

type TableStructWithUint32Sandwich struct {
	_         struct{} `fidl:"t,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	I         uint32   `fidl:"1"`
	IPresent  bool
	S1        StructSize3Align1 `fidl:"2"`
	S1Present bool
	S2        StructSize3Align1 `fidl:"3"`
	S2Present bool
	I2        uint32 `fidl:"4"`
	I2Present bool
}

func (u *TableStructWithUint32Sandwich) SetI(i uint32) {
	u.I = i
	u.IPresent = true
}

func (u *TableStructWithUint32Sandwich) GetI() uint32 {
	return u.I
}

func (u *TableStructWithUint32Sandwich) GetIWithDefault(_default uint32) uint32 {
	if !u.HasI() {
		return _default
	}
	return u.I
}

func (u *TableStructWithUint32Sandwich) HasI() bool {
	return u.IPresent
}

func (u *TableStructWithUint32Sandwich) ClearI() {
	u.IPresent = false
}

func (u *TableStructWithUint32Sandwich) SetS1(s1 StructSize3Align1) {
	u.S1 = s1
	u.S1Present = true
}

func (u *TableStructWithUint32Sandwich) GetS1() StructSize3Align1 {
	return u.S1
}

func (u *TableStructWithUint32Sandwich) GetS1WithDefault(_default StructSize3Align1) StructSize3Align1 {
	if !u.HasS1() {
		return _default
	}
	return u.S1
}

func (u *TableStructWithUint32Sandwich) HasS1() bool {
	return u.S1Present
}

func (u *TableStructWithUint32Sandwich) ClearS1() {
	u.S1Present = false
}

func (u *TableStructWithUint32Sandwich) SetS2(s2 StructSize3Align1) {
	u.S2 = s2
	u.S2Present = true
}

func (u *TableStructWithUint32Sandwich) GetS2() StructSize3Align1 {
	return u.S2
}

func (u *TableStructWithUint32Sandwich) GetS2WithDefault(_default StructSize3Align1) StructSize3Align1 {
	if !u.HasS2() {
		return _default
	}
	return u.S2
}

func (u *TableStructWithUint32Sandwich) HasS2() bool {
	return u.S2Present
}

func (u *TableStructWithUint32Sandwich) ClearS2() {
	u.S2Present = false
}

func (u *TableStructWithUint32Sandwich) SetI2(i2 uint32) {
	u.I2 = i2
	u.I2Present = true
}

func (u *TableStructWithUint32Sandwich) GetI2() uint32 {
	return u.I2
}

func (u *TableStructWithUint32Sandwich) GetI2WithDefault(_default uint32) uint32 {
	if !u.HasI2() {
		return _default
	}
	return u.I2
}

func (u *TableStructWithUint32Sandwich) HasI2() bool {
	return u.I2Present
}

func (u *TableStructWithUint32Sandwich) ClearI2() {
	u.I2Present = false
}

type TableUnionWithVectorReservedSandwich struct {
	_         struct{}        `fidl:"t,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	Uv        UnionWithVector `fidl:"2"`
	UvPresent bool
}

func (u *TableUnionWithVectorReservedSandwich) SetUv(uv UnionWithVector) {
	u.Uv = uv
	u.UvPresent = true
}

func (u *TableUnionWithVectorReservedSandwich) GetUv() UnionWithVector {
	return u.Uv
}

func (u *TableUnionWithVectorReservedSandwich) GetUvWithDefault(_default UnionWithVector) UnionWithVector {
	if !u.HasUv() {
		return _default
	}
	return u.Uv
}

func (u *TableUnionWithVectorReservedSandwich) HasUv() bool {
	return u.UvPresent
}

func (u *TableUnionWithVectorReservedSandwich) ClearUv() {
	u.UvPresent = false
}

type TableUnionWithVectorStructSandwich struct {
	_         struct{}          `fidl:"t,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	S1        StructSize3Align1 `fidl:"1"`
	S1Present bool
	Uv        UnionWithVector `fidl:"2"`
	UvPresent bool
	S2        StructSize3Align1 `fidl:"3"`
	S2Present bool
}

func (u *TableUnionWithVectorStructSandwich) SetS1(s1 StructSize3Align1) {
	u.S1 = s1
	u.S1Present = true
}

func (u *TableUnionWithVectorStructSandwich) GetS1() StructSize3Align1 {
	return u.S1
}

func (u *TableUnionWithVectorStructSandwich) GetS1WithDefault(_default StructSize3Align1) StructSize3Align1 {
	if !u.HasS1() {
		return _default
	}
	return u.S1
}

func (u *TableUnionWithVectorStructSandwich) HasS1() bool {
	return u.S1Present
}

func (u *TableUnionWithVectorStructSandwich) ClearS1() {
	u.S1Present = false
}

func (u *TableUnionWithVectorStructSandwich) SetUv(uv UnionWithVector) {
	u.Uv = uv
	u.UvPresent = true
}

func (u *TableUnionWithVectorStructSandwich) GetUv() UnionWithVector {
	return u.Uv
}

func (u *TableUnionWithVectorStructSandwich) GetUvWithDefault(_default UnionWithVector) UnionWithVector {
	if !u.HasUv() {
		return _default
	}
	return u.Uv
}

func (u *TableUnionWithVectorStructSandwich) HasUv() bool {
	return u.UvPresent
}

func (u *TableUnionWithVectorStructSandwich) ClearUv() {
	u.UvPresent = false
}

func (u *TableUnionWithVectorStructSandwich) SetS2(s2 StructSize3Align1) {
	u.S2 = s2
	u.S2Present = true
}

func (u *TableUnionWithVectorStructSandwich) GetS2() StructSize3Align1 {
	return u.S2
}

func (u *TableUnionWithVectorStructSandwich) GetS2WithDefault(_default StructSize3Align1) StructSize3Align1 {
	if !u.HasS2() {
		return _default
	}
	return u.S2
}

func (u *TableUnionWithVectorStructSandwich) HasS2() bool {
	return u.S2Present
}

func (u *TableUnionWithVectorStructSandwich) ClearS2() {
	u.S2Present = false
}

type TableOfXUnionThenUnion struct {
	_             struct{}      `fidl:"t,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	Member        XUnionOfUnion `fidl:"2"`
	MemberPresent bool
}

func (u *TableOfXUnionThenUnion) SetMember(member XUnionOfUnion) {
	u.Member = member
	u.MemberPresent = true
}

func (u *TableOfXUnionThenUnion) GetMember() XUnionOfUnion {
	return u.Member
}

func (u *TableOfXUnionThenUnion) GetMemberWithDefault(_default XUnionOfUnion) XUnionOfUnion {
	if !u.HasMember() {
		return _default
	}
	return u.Member
}

func (u *TableOfXUnionThenUnion) HasMember() bool {
	return u.MemberPresent
}

func (u *TableOfXUnionThenUnion) ClearMember() {
	u.MemberPresent = false
}

type TableOfUnionThenXUnionThenTableThenXUnionThenUnion struct {
	_             struct{}                                  `fidl:"t,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	Member        UnionOfXUnionThenTableThenXUnionThenUnion `fidl:"3"`
	MemberPresent bool
}

func (u *TableOfUnionThenXUnionThenTableThenXUnionThenUnion) SetMember(member UnionOfXUnionThenTableThenXUnionThenUnion) {
	u.Member = member
	u.MemberPresent = true
}

func (u *TableOfUnionThenXUnionThenTableThenXUnionThenUnion) GetMember() UnionOfXUnionThenTableThenXUnionThenUnion {
	return u.Member
}

func (u *TableOfUnionThenXUnionThenTableThenXUnionThenUnion) GetMemberWithDefault(_default UnionOfXUnionThenTableThenXUnionThenUnion) UnionOfXUnionThenTableThenXUnionThenUnion {
	if !u.HasMember() {
		return _default
	}
	return u.Member
}

func (u *TableOfUnionThenXUnionThenTableThenXUnionThenUnion) HasMember() bool {
	return u.MemberPresent
}

func (u *TableOfUnionThenXUnionThenTableThenXUnionThenUnion) ClearMember() {
	u.MemberPresent = false
}

type TableWithUnionSize12Align4 struct {
	_             struct{} `fidl:"t,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	Before        uint8    `fidl:"1"`
	BeforePresent bool
	Member        UnionSize12Align4 `fidl:"3"`
	MemberPresent bool
	After         uint8 `fidl:"5"`
	AfterPresent  bool
}

func (u *TableWithUnionSize12Align4) SetBefore(before uint8) {
	u.Before = before
	u.BeforePresent = true
}

func (u *TableWithUnionSize12Align4) GetBefore() uint8 {
	return u.Before
}

func (u *TableWithUnionSize12Align4) GetBeforeWithDefault(_default uint8) uint8 {
	if !u.HasBefore() {
		return _default
	}
	return u.Before
}

func (u *TableWithUnionSize12Align4) HasBefore() bool {
	return u.BeforePresent
}

func (u *TableWithUnionSize12Align4) ClearBefore() {
	u.BeforePresent = false
}

func (u *TableWithUnionSize12Align4) SetMember(member UnionSize12Align4) {
	u.Member = member
	u.MemberPresent = true
}

func (u *TableWithUnionSize12Align4) GetMember() UnionSize12Align4 {
	return u.Member
}

func (u *TableWithUnionSize12Align4) GetMemberWithDefault(_default UnionSize12Align4) UnionSize12Align4 {
	if !u.HasMember() {
		return _default
	}
	return u.Member
}

func (u *TableWithUnionSize12Align4) HasMember() bool {
	return u.MemberPresent
}

func (u *TableWithUnionSize12Align4) ClearMember() {
	u.MemberPresent = false
}

func (u *TableWithUnionSize12Align4) SetAfter(after uint8) {
	u.After = after
	u.AfterPresent = true
}

func (u *TableWithUnionSize12Align4) GetAfter() uint8 {
	return u.After
}

func (u *TableWithUnionSize12Align4) GetAfterWithDefault(_default uint8) uint8 {
	if !u.HasAfter() {
		return _default
	}
	return u.After
}

func (u *TableWithUnionSize12Align4) HasAfter() bool {
	return u.AfterPresent
}

func (u *TableWithUnionSize12Align4) ClearAfter() {
	u.AfterPresent = false
}

type Regression10TableV1 struct {
	_              struct{} `fidl:"t,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	Member1        uint64   `fidl:"1"`
	Member1Present bool
}

func (u *Regression10TableV1) SetMember1(member1 uint64) {
	u.Member1 = member1
	u.Member1Present = true
}

func (u *Regression10TableV1) GetMember1() uint64 {
	return u.Member1
}

func (u *Regression10TableV1) GetMember1WithDefault(_default uint64) uint64 {
	if !u.HasMember1() {
		return _default
	}
	return u.Member1
}

func (u *Regression10TableV1) HasMember1() bool {
	return u.Member1Present
}

func (u *Regression10TableV1) ClearMember1() {
	u.Member1Present = false
}

type Regression10TableV2 struct {
	_              struct{} `fidl:"t,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	Member1        uint64   `fidl:"1"`
	Member1Present bool
	Member2        uint64 `fidl:"5"`
	Member2Present bool
}

func (u *Regression10TableV2) SetMember1(member1 uint64) {
	u.Member1 = member1
	u.Member1Present = true
}

func (u *Regression10TableV2) GetMember1() uint64 {
	return u.Member1
}

func (u *Regression10TableV2) GetMember1WithDefault(_default uint64) uint64 {
	if !u.HasMember1() {
		return _default
	}
	return u.Member1
}

func (u *Regression10TableV2) HasMember1() bool {
	return u.Member1Present
}

func (u *Regression10TableV2) ClearMember1() {
	u.Member1Present = false
}

func (u *Regression10TableV2) SetMember2(member2 uint64) {
	u.Member2 = member2
	u.Member2Present = true
}

func (u *Regression10TableV2) GetMember2() uint64 {
	return u.Member2
}

func (u *Regression10TableV2) GetMember2WithDefault(_default uint64) uint64 {
	if !u.HasMember2() {
		return _default
	}
	return u.Member2
}

func (u *Regression10TableV2) HasMember2() bool {
	return u.Member2Present
}

func (u *Regression10TableV2) ClearMember2() {
	u.Member2Present = false
}

type Regression10TableV3 struct {
	_        struct{} `fidl:"t,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	X        int64    `fidl:"1"`
	XPresent bool
	Y        int64 `fidl:"5"`
	YPresent bool
	Z        int64 `fidl:"6"`
	ZPresent bool
}

func (u *Regression10TableV3) SetX(x int64) {
	u.X = x
	u.XPresent = true
}

func (u *Regression10TableV3) GetX() int64 {
	return u.X
}

func (u *Regression10TableV3) GetXWithDefault(_default int64) int64 {
	if !u.HasX() {
		return _default
	}
	return u.X
}

func (u *Regression10TableV3) HasX() bool {
	return u.XPresent
}

func (u *Regression10TableV3) ClearX() {
	u.XPresent = false
}

func (u *Regression10TableV3) SetY(y int64) {
	u.Y = y
	u.YPresent = true
}

func (u *Regression10TableV3) GetY() int64 {
	return u.Y
}

func (u *Regression10TableV3) GetYWithDefault(_default int64) int64 {
	if !u.HasY() {
		return _default
	}
	return u.Y
}

func (u *Regression10TableV3) HasY() bool {
	return u.YPresent
}

func (u *Regression10TableV3) ClearY() {
	u.YPresent = false
}

func (u *Regression10TableV3) SetZ(z int64) {
	u.Z = z
	u.ZPresent = true
}

func (u *Regression10TableV3) GetZ() int64 {
	return u.Z
}

func (u *Regression10TableV3) GetZWithDefault(_default int64) int64 {
	if !u.HasZ() {
		return _default
	}
	return u.Z
}

func (u *Regression10TableV3) HasZ() bool {
	return u.ZPresent
}

func (u *Regression10TableV3) ClearZ() {
	u.ZPresent = false
}

type TransformerSimpleTable struct {
	_            struct{} `fidl:"t,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	Value        uint32   `fidl:"1"`
	ValuePresent bool
}

func (u *TransformerSimpleTable) SetValue(value uint32) {
	u.Value = value
	u.ValuePresent = true
}

func (u *TransformerSimpleTable) GetValue() uint32 {
	return u.Value
}

func (u *TransformerSimpleTable) GetValueWithDefault(_default uint32) uint32 {
	if !u.HasValue() {
		return _default
	}
	return u.Value
}

func (u *TransformerSimpleTable) HasValue() bool {
	return u.ValuePresent
}

func (u *TransformerSimpleTable) ClearValue() {
	u.ValuePresent = false
}

type CompatTableString struct {
	_        struct{} `fidl:"t,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	S        string   `fidl:"1,"`
	SPresent bool
}

func (u *CompatTableString) SetS(s string) {
	u.S = s
	u.SPresent = true
}

func (u *CompatTableString) GetS() string {
	return u.S
}

func (u *CompatTableString) GetSWithDefault(_default string) string {
	if !u.HasS() {
		return _default
	}
	return u.S
}

func (u *CompatTableString) HasS() bool {
	return u.SPresent
}

func (u *CompatTableString) ClearS() {
	u.SPresent = false
}

type CompatTableValue struct {
	_                   struct{}    `fidl:"t,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	UnionMember         CompatUnion `fidl:"1"`
	UnionMemberPresent  bool
	ArrayMember         [3]uint32 `fidl:"2"`
	ArrayMemberPresent  bool
	TableMember         CompatTableString `fidl:"3"`
	TableMemberPresent  bool
	XunionMember        CompatXUnion `fidl:"4"`
	XunionMemberPresent bool
}

func (u *CompatTableValue) SetUnionMember(unionMember CompatUnion) {
	u.UnionMember = unionMember
	u.UnionMemberPresent = true
}

func (u *CompatTableValue) GetUnionMember() CompatUnion {
	return u.UnionMember
}

func (u *CompatTableValue) GetUnionMemberWithDefault(_default CompatUnion) CompatUnion {
	if !u.HasUnionMember() {
		return _default
	}
	return u.UnionMember
}

func (u *CompatTableValue) HasUnionMember() bool {
	return u.UnionMemberPresent
}

func (u *CompatTableValue) ClearUnionMember() {
	u.UnionMemberPresent = false
}

func (u *CompatTableValue) SetArrayMember(arrayMember [3]uint32) {
	u.ArrayMember = arrayMember
	u.ArrayMemberPresent = true
}

func (u *CompatTableValue) GetArrayMember() [3]uint32 {
	return u.ArrayMember
}

func (u *CompatTableValue) GetArrayMemberWithDefault(_default [3]uint32) [3]uint32 {
	if !u.HasArrayMember() {
		return _default
	}
	return u.ArrayMember
}

func (u *CompatTableValue) HasArrayMember() bool {
	return u.ArrayMemberPresent
}

func (u *CompatTableValue) ClearArrayMember() {
	u.ArrayMemberPresent = false
}

func (u *CompatTableValue) SetTableMember(tableMember CompatTableString) {
	u.TableMember = tableMember
	u.TableMemberPresent = true
}

func (u *CompatTableValue) GetTableMember() CompatTableString {
	return u.TableMember
}

func (u *CompatTableValue) GetTableMemberWithDefault(_default CompatTableString) CompatTableString {
	if !u.HasTableMember() {
		return _default
	}
	return u.TableMember
}

func (u *CompatTableValue) HasTableMember() bool {
	return u.TableMemberPresent
}

func (u *CompatTableValue) ClearTableMember() {
	u.TableMemberPresent = false
}

func (u *CompatTableValue) SetXunionMember(xunionMember CompatXUnion) {
	u.XunionMember = xunionMember
	u.XunionMemberPresent = true
}

func (u *CompatTableValue) GetXunionMember() CompatXUnion {
	return u.XunionMember
}

func (u *CompatTableValue) GetXunionMemberWithDefault(_default CompatXUnion) CompatXUnion {
	if !u.HasXunionMember() {
		return _default
	}
	return u.XunionMember
}

func (u *CompatTableValue) HasXunionMember() bool {
	return u.XunionMemberPresent
}

func (u *CompatTableValue) ClearXunionMember() {
	u.XunionMemberPresent = false
}

type TableWithXUnion struct {
	_             struct{}     `fidl:"t,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	Member        CompatXUnion `fidl:"1"`
	MemberPresent bool
}

func (u *TableWithXUnion) SetMember(member CompatXUnion) {
	u.Member = member
	u.MemberPresent = true
}

func (u *TableWithXUnion) GetMember() CompatXUnion {
	return u.Member
}

func (u *TableWithXUnion) GetMemberWithDefault(_default CompatXUnion) CompatXUnion {
	if !u.HasMember() {
		return _default
	}
	return u.Member
}

func (u *TableWithXUnion) HasMember() bool {
	return u.MemberPresent
}

func (u *TableWithXUnion) ClearMember() {
	u.MemberPresent = false
}

type EthernetDeviceInterface _bindings.ChannelProxy

type EthernetDeviceWithCtx interface {
}

type EthernetDeviceWithCtxTransitionalBase struct{}

type EthernetDevice interface {
}

type EthernetDeviceTransitionalBase struct{}

type EthernetDeviceInterfaceRequest _bindings.InterfaceRequest

func NewEthernetDeviceInterfaceRequest() (EthernetDeviceInterfaceRequest, *EthernetDeviceInterface, error) {
	req, cli, err := _bindings.NewInterfaceRequest()
	return EthernetDeviceInterfaceRequest(req), (*EthernetDeviceInterface)(cli), err
}

type EthernetDeviceStub struct {
	Impl EthernetDevice
}

func (s_ *EthernetDeviceStub) DispatchImpl(ctx_ _bindings.Context, ordinal_ uint64, data_ []byte, handles_ []_zx.Handle) (_bindings.Message, bool, error) {
	switch ordinal_ {
	}
	return nil, false, _bindings.ErrUnknownOrdinal
}

func (s_ *EthernetDeviceStub) DispatchImplWithCtx(ordinal_ uint64, ctx_ _bindings.MarshalerContext, data_ []byte, handles_ []_zx.Handle) (_bindings.Message, bool, error) {
	switch ordinal_ {
	}
	return nil, false, _bindings.ErrUnknownOrdinal
}

type EthernetDeviceService struct {
	_bindings.BindingSet
}

func (s *EthernetDeviceService) Add(impl EthernetDevice, c _zx.Channel, onError func(error)) (_bindings.BindingKey, error) {
	return s.BindingSet.Add(&EthernetDeviceStub{Impl: impl}, c, onError)
}

func (s *EthernetDeviceService) EventProxyFor(key _bindings.BindingKey) (*EthernetDeviceEventProxy, bool) {
	pxy, err := s.BindingSet.ProxyFor(key)
	return (*EthernetDeviceEventProxy)(pxy), err
}

type EthernetDeviceEventProxy _bindings.ChannelProxy
