package fastreflect

import (
	"reflect"
)

type BoolManipulator struct{}

func (bt BoolManipulator) Get(v Value) bool {
	return *(*bool)(v)
}

func (bt BoolManipulator) Set(v Value, b bool) {
	*(*bool)(v) = b
}

type Int8Manipulator struct{}

func (it Int8Manipulator) Get(v Value) int8 {
	return *(*int8)(v)
}

func (it Int8Manipulator) Set(v Value, i int8) {
	*(*int8)(v) = i
}

type Int16Manipulator struct{}

func (it Int16Manipulator) Get(v Value) int16 {
	return *(*int16)(v)
}

func (it Int16Manipulator) Set(v Value, i int16) {
	*(*int16)(v) = i
}

type Int32Manipulator struct{}

func (it Int32Manipulator) Get(v Value) int32 {
	return *(*int32)(v)
}

func (it Int32Manipulator) Set(v Value, i int32) {
	*(*int32)(v) = i
}

type Int64Manipulator struct{}

func (it Int64Manipulator) Get(v Value) int64 {
	return *(*int64)(v)
}

func (it Int64Manipulator) Set(v Value, i int64) {
	*(*int64)(v) = i
}

type Uint8Manipulator struct{}

func (it Uint8Manipulator) Get(v Value) uint8 {
	return *(*uint8)(v)
}

func (it Uint8Manipulator) Set(v Value, i uint8) {
	*(*uint8)(v) = i
}

type Uint16Manipulator struct{}

func (it Uint16Manipulator) Get(v Value) uint16 {
	return *(*uint16)(v)
}

func (it Uint16Manipulator) Set(v Value, i uint16) {
	*(*uint16)(v) = i
}

type Uint32Manipulator struct{}

func (it Uint32Manipulator) Get(v Value) uint32 {
	return *(*uint32)(v)
}

func (it Uint32Manipulator) Set(v Value, i uint32) {
	*(*uint32)(v) = i
}

type Uint64Manipulator struct{}

func (it Uint64Manipulator) Get(v Value) uint64 {
	return *(*uint64)(v)
}

func (it Uint64Manipulator) Set(v Value, i uint64) {
	*(*uint64)(v) = i
}

func NewArrayManipulator(rt reflect.Type) ArrayManipulator {
	if rt.Kind() != reflect.Array {
		panic("ArrayManipulator can only be created from an array type")
	}
	return ArrayManipulator{
		elemSize: rt.Elem().Size(),
	}
}

type ArrayManipulator struct {
	elemSize uintptr
}

func (at ArrayManipulator) Index(v Value, index int) Value {
	return Value(uintptr(v) + uintptr(index) * at.elemSize)
}

type PtrManipulator struct{}

func (pt PtrManipulator) IsNil(v Value) bool {
	return *(*Value)(v) == nil
}

func (pt PtrManipulator) Elem(v Value) Value {
	return *(*Value)(v)
}

type SliceManipulator struct {
	elemSize uintptr
}

func NewSliceManipulator(rt reflect.Type) SliceManipulator {
	if rt.Kind() != reflect.Slice {
		panic("SliceManipulator can only be created from a slice type")
	}
	return SliceManipulator{
		elemSize: rt.Elem().Size(),
	}
}

func (st SliceManipulator) Len(v Value) int {
	return (*reflect.SliceHeader)(v).Len
}

func (st SliceManipulator) Index(v Value, index int) Value {
	return Value(uintptr((*reflect.SliceHeader)(v).Data) + uintptr(index) * st.elemSize)
}

type StringManipulator struct {
}

func (st StringManipulator) Get(v Value) string {
	return *(*string)(v)
}

func (st StringManipulator) Set(v Value, s string) {
	*(*string)(v) = s
}

type StructManipulator struct {
	offsets []uintptr
}

func NewStructManipulator(rt reflect.Type) StructManipulator {
	if rt.Kind() != reflect.Struct {
		panic("StructManipulator can only be created from a struct type")
	}
	offsets := make([]uintptr, rt.NumField())
	for i := 0; i < rt.NumField(); i++ {
		offsets[i] = rt.Field(i).Offset
	}
	return StructManipulator{
		offsets: offsets,
	}
}

func (st StructManipulator) Field(v Value, index int) Value {
	return Value(st.offsets[index] + uintptr(v))
}
