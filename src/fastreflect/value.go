package fastreflect

import (
	"reflect"
	"strconv"
	"unsafe"
)

type Value struct {
	typ  *Type
	data unsafe.Pointer
}

func ValueOf(typ *Type, i interface{}) Value {
	e := extractInterface(i)
	if e.rtype == 0 {
		panic("untyped nil not supported")
	}
	if e.rtype != typ.rtype {
		panic("fastreflect.Type doesn't match interface")
	}
	// The data part of an interface is always a pointer,
	// regarless of whether the value in the interface is.
	// For consistency, this always produces non-pointer types.
	if typ.kind == Ptr {
		return Value{
			typ:  typ.elemType,
			data: e.data,
		}
	}
	return Value{
		typ:  typ,
		data: e.data,
	}
}

func (v Value) Type() *Type {
	return v.typ
}

func (v Value) Addr() Value {
	return Value{
		typ:  PtrTo(v.typ),
		data: unsafe.Pointer(&v.data),
	}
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

func (v Value) Cap() int {
	if v.typ.kind != Slice {
		panic("Cap() may only be called on Slice kinded types")
	}
	return (*reflect.SliceHeader)(v.data).Cap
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

func (v Value) FieldByName(name string) Value {
	if fld, ok := v.typ.FieldByName(name); ok {
		return v.Field(fld.Index[0])
	}
	panic("No field with name " + name)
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
func (v Value) Float32() float32 {
	if v.typ.kind != Float32 {
		panic("Float32() may only be called on Float32 kinded types")
	}
	return *(*float32)(v.data)
}
func (v Value) Float64() float64 {
	if v.typ.kind != Float64 {
		panic("Float64() may only be called on Float64 kinded types")
	}
	return *(*float64)(v.data)
}
func (v Value) String() string {
	if v.typ.kind != String {
		panic("String() may only be called on String kinded types")
	}
	return *(*string)(v.data)
}
func (v Value) Bytes() []byte {
	if v.typ.kind != Slice || v.typ.elemType.kind != Uint8 {
		panic("Bytes() may only be called on []byte kinded types")
	}
	return *(*[]byte)(v.data)
}

func (v Value) SetBool(b bool) {
	if v.typ.kind != Bool {
		panic("SetBool() may only be called on Bool kinded types")
	}
	*(*bool)(v.data) = b
}
func (v Value) SetInt8(i int8) {
	if v.typ.kind != Int8 {
		panic("SetInt8() may only be called on Int8 kinded types")
	}
	*(*int8)(v.data) = i
}
func (v Value) SetInt16(i int16) {
	if v.typ.kind != Int16 {
		panic("SetInt16() may only be called on Int16 kinded types")
	}
	*(*int16)(v.data) = i
}
func (v Value) SetInt32(i int32) {
	if v.typ.kind != Int32 {
		panic("SetInt32() may only be called on Int32 kinded types")
	}
	*(*int32)(v.data) = i
}
func (v Value) SetInt64(i int64) {
	if v.typ.kind != Int64 {
		panic("SetInt64() may only be called on Int64 kinded types")
	}
	*(*int64)(v.data) = i
}
func (v Value) SetUint8(i uint8) {
	if v.typ.kind != Uint8 {
		panic("SetUint8() may only be called on Uint8 kinded types")
	}
	*(*uint8)(v.data) = i
}
func (v Value) SetUint16(i uint16) {
	if v.typ.kind != Uint16 {
		panic("SetUint16() may only be called on Uint16 kinded types")
	}
	*(*uint16)(v.data) = i
}
func (v Value) SetUint32(i uint32) {
	if v.typ.kind != Uint32 {
		panic("SetUint32() may only be called on Uint32 kinded types")
	}
	*(*uint32)(v.data) = i
}
func (v Value) SetUint64(i uint64) {
	if v.typ.kind != Uint64 {
		panic("SetUint64() may only be called on Uint64 kinded types")
	}
	*(*uint64)(v.data) = i
}
func (v Value) SetFloat32(i float32) {
	if v.typ.kind != Float32 {
		panic("SetFloat32() may only be called on Float32 kinded types")
	}
	*(*float32)(v.data) = i
}
func (v Value) SetFloat64(i float64) {
	if v.typ.kind != Float64 {
		panic("SetFloat64() may only be called on Float64 kinded types")
	}
	*(*float64)(v.data) = i
}
func (v Value) SetString(s string) {
	if v.typ.kind != String {
		panic("SetString() may only be called on String kinded types")
	}
	*(*string)(v.data) = s
}
func (v Value) SetBytes(b []byte) {
	if v.typ.kind != Slice || v.typ.elemType.kind != Uint8 {
		panic("SetBytes() may only be called on []byte kinded types")
	}
	*(*[]byte)(v.data) = b
}

func (v Value) SetNil() {
	if v.typ.kind != Ptr {
		panic("SetNil() may only be called on Ptr kinded types")
	}
	*(*unsafe.Pointer)(v.data) = nil
}

func (v Value) SetNew() {
	if v.typ.kind != Ptr {
		panic("SetNew() may only be called on Ptr kinded types")
	}
	*(*unsafe.Pointer)(v.data) = unsafeNew(runtimeTypeFromReflectType(v.typ.elemType.rt))
}

func (v Value) SetMakeSlice(len, cap int) {
	if v.typ.kind != Slice {
		panic("SetMakeSlice() may only be called on Slice kinded types")
	}
	sh := (*reflect.SliceHeader)(v.data)
	sh.Len = len
	sh.Cap = cap
	sh.Data = uintptr(unsafe_NewArray(runtimeTypeFromReflectType(v.typ.elemType.rt), cap))
}

func (v Value) Set(o Value) {
	if v.typ != o.typ {
		panic("Set() may only be called on the same type")
	}
	typedmemmove(runtimeTypeFromReflectType(v.typ.rt), v.data, o.data)
}

func Zero(typ *Type) Value {
	return ValueOf(typ, reflect.Zero(typ.rt).Interface())
}

func New(typ *Type) Value {
	return Value{
		typ:  typ,
		data: unsafeNew(runtimeTypeFromReflectType(typ.rt)),
	}
}

func MakeSlice(elemType *Type, len, cap int) Value {
	if len < 0 {
		panic("negative length")
	}
	if cap < len {
		panic("cap < len")
	}
	sh := reflect.SliceHeader{
		Len:  len,
		Cap:  cap,
		Data: uintptr(unsafe_NewArray(runtimeTypeFromReflectType(elemType.rt), cap)),
	}
	return Value{
		typ:  SliceOf(elemType),
		data: unsafe.Pointer(&sh),
	}
}
