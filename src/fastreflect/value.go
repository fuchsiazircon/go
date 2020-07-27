package fastreflect

import (
	"reflect"
	"unsafe"
)

type Value struct {
	typ  *Type
	data unsafe.Pointer
}

func ValueOf(typ *Type, v interface{}) Value {
	i := extractInterface(v)
	if i.rtype == 0 {
		panic("untyped nil not supported")
	}
	if i.rtype != typ.rtype {
		panic("fastreflect.Type doesn't match interface")
	}
	if typ.kind == Ptr {
		return Value{
			typ:  typ.elemType,
			data: i.data,
		}
	}
	return Value{
		typ:  typ,
		data: i.data,
	}
}

func (v Value) Type() *Type {
	return v.typ
}

func (v Value) UnsafeAddr() uintptr {
	return uintptr(v.data)
}

func (v Value) Len() int {
	if v.typ.kind != Slice {
		panic("Len() may only be called on Slice kinded types")
	}
	return (*reflect.SliceHeader)(v.data).Len
}

func (v Value) Index(index int) Value {
	switch v.typ.kind {
	case Array:
		return Value{
			typ:  v.typ.elemType,
			data: unsafe.Pointer(uintptr(v.data) + uintptr(index)*v.typ.elemType.size),
		}
	case Slice:
		return Value{
			typ:  v.typ.elemType,
			data: unsafe.Pointer(uintptr((*reflect.SliceHeader)(v.data).Data) + uintptr(index)*v.typ.elemType.size),
		}
	default:
		panic("Index() can only be called on Array or Slice kinded types")
	}
}

func (v Value) Field(index int) Value {
	if v.typ.structFields == nil {
		panic("Field() may only be called on Struct kinded types")
	}
	fld := v.typ.structFields[index]
	return Value{
		typ:  fld.Type,
		data: unsafe.Pointer(uintptr(v.data) + fld.Offset),
	}
}

func (v Value) IsNil() bool {
	if v.typ.kind != Ptr {
		panic("IsNil() may only be called on Ptr kinded types")
	}
	return *(*unsafe.Pointer)(v.data) == nil
}

func (v Value) Elem() Value {
	if v.typ.kind != Ptr {
		panic("Elem() may only be called on Ptr kinded types")
	}
	return Value{
		typ:  v.typ.elemType,
		data: *(*unsafe.Pointer)(v.data),
	}
}

func (v Value) Bool() bool {
	if v.typ.kind != Bool {
		panic("Bool() may only be called on Bool kinded types")
	}
	return *(*bool)(v.data)
}
func (v Value) Int8() int8 {
	if v.typ.kind != Int8 {
		panic("Int8() may only be called on Int8 kinded types")
	}
	return *(*int8)(v.data)
}
func (v Value) Int16() int16 {
	if v.typ.kind != Int16 {
		panic("Int16() may only be called on Int16 kinded types")
	}
	return *(*int16)(v.data)
}
func (v Value) Int32() int32 {
	if v.typ.kind != Int32 {
		panic("Int32() may only be called on Int32 kinded types")
	}
	return *(*int32)(v.data)
}
func (v Value) Int64() int64 {
	if v.typ.kind != Int64 {
		panic("Int64() may only be called on Int64 kinded types")
	}
	return *(*int64)(v.data)
}
func (v Value) Uint8() uint8 {
	if v.typ.kind != Uint8 {
		panic("Uint8() may only be called on Uint8 kinded types")
	}
	return *(*uint8)(v.data)
}
func (v Value) Uint16() uint16 {
	if v.typ.kind != Uint16 {
		panic("Uint16() may only be called on Uint16 kinded types")
	}
	return *(*uint16)(v.data)
}
func (v Value) Uint32() uint32 {
	if v.typ.kind != Uint32 {
		panic("Uint32() may only be called on Uint32 kinded types")
	}
	return *(*uint32)(v.data)
}
func (v Value) Uint64() uint64 {
	if v.typ.kind != Uint64 {
		panic("Uint64() may only be called on Uint64 kinded types")
	}
	return *(*uint64)(v.data)
}
func (v Value) String() string {
	if v.typ.kind != String {
		panic("String() may only be called on String kinded types")
	}
	return *(*string)(v.data)
}

func (v Value) SetBool(b bool) {
	if v.typ.kind != Bool {
		panic("Bool() may only be called on Bool kinded types")
	}
	*(*bool)(v.data) = b
}
func (v Value) SetInt8(i int8) {
	if v.typ.kind != Int8 {
		panic("Int8() may only be called on Int8 kinded types")
	}
	*(*int8)(v.data) = i
}
func (v Value) SetInt16(i int16) {
	if v.typ.kind != Int16 {
		panic("Int16() may only be called on Int16 kinded types")
	}
	*(*int16)(v.data) = i
}
func (v Value) SetInt32(i int32) {
	if v.typ.kind != Int32 {
		panic("Int32() may only be called on Int32 kinded types")
	}
	*(*int32)(v.data) = i
}
func (v Value) SetInt64(i int64) {
	if v.typ.kind != Int64 {
		panic("Int64() may only be called on Int64 kinded types")
	}
	*(*int64)(v.data) = i
}
func (v Value) SetUint8(i uint8) {
	if v.typ.kind != Uint8 {
		panic("Uint8() may only be called on Uint8 kinded types")
	}
	*(*uint8)(v.data) = i
}
func (v Value) SetUint16(i uint16) {
	if v.typ.kind != Uint16 {
		panic("Uint16() may only be called on Uint16 kinded types")
	}
	*(*uint16)(v.data) = i
}
func (v Value) SetUint32(i uint32) {
	if v.typ.kind != Uint32 {
		panic("Uint32() may only be called on Uint32 kinded types")
	}
	*(*uint32)(v.data) = i
}
func (v Value) SetUint64(i uint64) {
	if v.typ.kind != Uint64 {
		panic("Uint64() may only be called on Uint64 kinded types")
	}
	*(*uint64)(v.data) = i
}
func (v Value) SetString(s string) {
	if v.typ.kind != String {
		panic("String() may only be called on String kinded types")
	}
	*(*string)(v.data) = s
}
