package fidl_test

import (
	"reflect"
	"unsafe"
)

type ptr struct {
	p unsafe.Pointer
}

func ptrFromInterface(v interface{}) ptr {
	return ptr{
		p: unsafe.Pointer(reflect.ValueOf(v).Elem().UnsafeAddr()),
	}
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
	return *(*uintptr)(p.p) == 0
}

func (p ptr) pointerSetNil() {
	*(*uintptr)(p.p) = 0
}

func (p ptr) pointerDeref() ptr {
	return *(*ptr)(p.p)
}

func (p ptr) offset(o uintptr) ptr {
	return ptr{
		p: unsafe.Pointer(uintptr(p.p) + o),
	}
}
func (p ptr) field(typ reflect.Type, i int) ptr {
	return p.offset(typ.Field(i).Offset)
}

func (p ptr) sliceLen() int {
	return (*reflect.SliceHeader)(p.p).Len
}

func (p ptr) sliceIndex(elemSize, index int) ptr {
	return ptr{
		p: unsafe.Pointer((*reflect.SliceHeader)(p.p).Data),
	}.offset(uintptr(elemSize * index))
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
