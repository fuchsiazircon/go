package fidl

import (
	"reflect"
	"unsafe"
)

type ptr struct {
	p unsafe.Pointer
}

func ptrFromInterface(v interface{}) ptr {
	return newPtr(unsafe.Pointer(reflect.ValueOf(v).Elem().UnsafeAddr()))
}

func newPtr(p unsafe.Pointer) ptr {
	return ptr{p}
}

func (p ptr) setNewEmptyType(t reflect.Type) {
	reflect.NewAt(reflect.PtrTo(t), p.p).Elem().Set(reflect.New(t))
}

func (p ptr) setMakeSlice(t reflect.Type, len, cap int) {
	v := reflect.New(t).Elem()
	v.Set(reflect.MakeSlice(t, len, cap))
	*(*unsafe.Pointer)(p.p) = unsafe.Pointer(v.UnsafeAddr())
}

func (p ptr) pointerIsNil() bool {
	return (*(*ptr)(p.p)).p == nil
}

func (p ptr) pointerSetNil() {
	(*(*ptr)(p.p)).p = nil
}

func (p ptr) pointerDeref() ptr {
	return *(*ptr)(p.p)
}

func (p ptr) offset(o uintptr) ptr {
	return newPtr(unsafe.Pointer(uintptr(p.p) + o))
}
func (p ptr) field(typ reflect.Type, i int) ptr {
	return p.offset(typ.Field(i).Offset)
}

func (p ptr) sliceIsNil() bool {
	return (*reflect.SliceHeader)(p.p).Data == 0
}
func (p ptr) sliceSetNil() {
	*(*reflect.SliceHeader)(p.p) = reflect.SliceHeader{}
}

func (p ptr) sliceLen() int {
	return (*reflect.SliceHeader)(p.p).Len
}

func (p ptr) sliceIndex(elemSize, index int) ptr {
	return newPtr(unsafe.Pointer((*reflect.SliceHeader)(p.p).Data)).offset(uintptr(elemSize * index))
}
func (p ptr) arrayIndex(elemSize, index int) ptr {
	return p.offset(uintptr(elemSize * index))
}
func (p ptr) setSliceBytes(b []byte) {
	*(*[]byte)(p.raw()) = b
}
func (p ptr) raw() unsafe.Pointer {
	return p.p
}

func (p ptr) string() string {
	return *(*string)(p.p)
}
func (p ptr) setString(s string) {
	*(*reflect.StringHeader)(p.p) = *(*reflect.StringHeader)(unsafe.Pointer(&s))
}
func (p ptr) stringIsNil() bool {
	return (*reflect.StringHeader)(p.p).Data == 0
}
func (p ptr) stringSetNil() {
	*(*reflect.StringHeader)(p.p) = reflect.StringHeader{}
}

func (p ptr) uint64() uint64 {
	return *(*uint64)(p.p)
}
func (p ptr) uint32() uint32 {
	return *(*uint32)(p.p)
}
func (p ptr) uint16() uint16 {
	return *(*uint16)(p.p)
}
func (p ptr) uint8() uint8 {
	return *(*uint8)(p.p)
}
func (p ptr) int64() int64 {
	return *(*int64)(p.p)
}
func (p ptr) int32() int32 {
	return *(*int32)(p.p)
}
func (p ptr) int16() int16 {
	return *(*int16)(p.p)
}
func (p ptr) int8() int8 {
	return *(*int8)(p.p)
}

func (p ptr) setUint64(v uint64) {
	*(*uint64)(p.p) = v
}
func (p ptr) setUint32(v uint32) {
	*(*uint32)(p.p) = v
}
func (p ptr) setUint16(v uint16) {
	*(*uint16)(p.p) = v
}
func (p ptr) setUint8(v uint8) {
	*(*uint8)(p.p) = v
}
func (p ptr) setInt64(v int64) {
	*(*int64)(p.p) = v
}
func (p ptr) setInt32(v int32) {
	*(*int32)(p.p) = v
}
func (p ptr) setInt16(v int16) {
	*(*int16)(p.p) = v
}
func (p ptr) setInt8(v int8) {
	*(*int8)(p.p) = v
}

func (p ptr) bool() bool {
	return *(*bool)(p.p)
}
func (p ptr) setBool(v bool) {
	*(*bool)(p.p) = v
}

func (p ptr) float32() float32 {
	return *(*float32)(p.p)
}
func (p ptr) float64() float64 {
	return *(*float64)(p.p)
}
func (p ptr) setFloat32(v float32) {
	*(*float32)(p.p) = v
}
func (p ptr) setFloat64(v float64) {
	*(*float64)(p.p) = v
}
