// Copyright 2020 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package fidl

type unsafeValue unsafe.Pointer

func ValueOf(i interface{}) unsafeValue {
	return unsafeValue(extractInterface(i).data)
}

func (v unsafeValue) Bool() bool {
	return *(*bool)(v)
}
func (v unsafeValue) Int8() int8 {
	return *(*int8)(v)
}
func (v unsafeValue) Int16() int16 {
	return *(*int16)(v)
}
func (v unsafeValue) Int32() int32 {
	return *(*int32)(v)
}
func (v unsafeValue) Int64() int64 {
	return *(*int64)(v)
}
func (v unsafeValue) Uint8() uint8 {
	return *(*uint8)(v)
}
func (v unsafeValue) Uint16() uint16 {
	return *(*uint16)(v)
}
func (v unsafeValue) Uint32() uint32 {
	return *(*uint32)(v)
}
func (v unsafeValue) Uint64() uint64 {
	return *(*uint64)(v)
}
func (v unsafeValue) Float32() float32 {
	return *(*float32)(v)
}
func (v unsafeValue) Float64() float64 {
	return *(*float64)(v)
}
func (v unsafeValue) String() string {
	return *(*string)(v)
}
func (v unsafeValue) Bytes() []byte {
	return *(*[]byte)(v)
}

func (v unsafeValue) SetBool(b bool) {
	*(*bool)(v) = b
}
func (v unsafeValue) SetInt8(i int8) {
	*(*int8)(v) = i
}
func (v unsafeValue) SetInt16(i int16) {
	*(*int16)(v) = i
}
func (v unsafeValue) SetInt32(i int32) {
	*(*int32)(v) = i
}
func (v unsafeValue) SetInt64(i int64) {
	*(*int64)(v) = i
}
func (v unsafeValue) SetUint8(i uint8) {
	*(*uint8)(v) = i
}
func (v unsafeValue) SetUint16(i uint16) {
	*(*uint16)(v) = i
}
func (v unsafeValue) SetUint32(i uint32) {
	*(*uint32)(v) = i
}
func (v unsafeValue) SetUint64(i uint64) {
	*(*uint64)(v) = i
}
func (v unsafeValue) SetFloat32(i float32) {
	*(*float32)(v) = i
}
func (v unsafeValue) SetFloat64(i float64) {
	*(*float64)(v) = i
}
func (v unsafeValue) SetString(s string) {
	*(*string)(v) = s
}
func (v unsafeValue) SetBytes(b []byte) {
	*(*[]byte)(v) = b
}


func (v unsafeValue) SliceLen() int {
	return (*reflect.SliceHeader)(v).Len
}

func (v unsafeValue) SliceCap() int {
	return (*reflect.SliceHeader)(v).Cap
}

func (v unsafeValue) SliceIndex(index unsafeValue) Value {
	return unsafeValue(uintptr((*reflect.SliceHeader)(v).Data) + uintptr(index)*v.typ.elemType.size)s
}

func (v unsafeValue) SliceSetMake(elemType reflect.Type, len, cap int) {
	sh := (*reflect.SliceHeader)(v)
	sh.Len = len
	sh.Cap = cap
	sh.Data = uintptr(unsafe_NewArray(runtimeTypeFromReflectType(elemType), cap))
}

func (v unsafeValue) ArrayIndex(index int) Value {
	return unsafeValue(uintptr(v) + uintptr(index)*v.typ.elemType.size)
}

func (v unsafeValue) StructField(index int) Value {
	return unsafe.Pointer(uintptr(v) + fld.Offset)
}

func (v unsafeValue) PointerElem() Value {
	return *(*unsafe.Pointer)(v)
}

func (v unsafeValue) PointerIsNil() bool {
	return *(*unsafe.Pointer)(v) == nil
}

func (v unsafeValue) PointerSetNil() {
	*(*unsafe.Pointer)(v) = nil
}

func (v unsafeValue) PointerSetNew(elemType reflect.Type) {
	*(*unsafe.Pointer)(v) = unsafeNew(runtimeTypeFromReflectType(elemType))
}

type runtimeType uintptr

// Must match the in memory layout of Go interfaces.
type runtimeInterfaceImpl struct {
	rtype runtimeType
	data  unsafe.Pointer
}

func extractInterface(v interface{}) *runtimeInterfaceImpl {
	// This is similar to reflect.ValueOf(v).Elem().UnsafeAddr(),
	// but does not require a heap allocation and dereferences the
	// pointer in the interface.
	return (*runtimeInterfaceImpl)(unsafe.Pointer(&v))
}

func runtimeTypeFromReflectType(rt reflect.Type) runtimeType {
	return runtimeType(extractInterface(rt).data)
}
