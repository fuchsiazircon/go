package fastreflect

import (
	"reflect"
	"unsafe"
)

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

func packInterface(rt reflect.Type, data unsafe.Pointer) interface{} {
	i := runtimeInterfaceImpl{
		rtype: runtimeTypeFromReflectType(rt),
		data:  data,
	}
	return *(*interface{})(unsafe.Pointer(&i))
}

// Copy a typed value from src to dest.
//go:linkname typedmemmove runtime.typedmemmove
func typedmemmove(t runtimeType, dst, src unsafe.Pointer)

//go:linkname unsafeNew reflect.unsafe_New
func unsafeNew(rtype runtimeType) unsafe.Pointer

//go:linkname unsafe_NewArray reflect.unsafe_NewArray
func unsafe_NewArray(rtype runtimeType, length int) unsafe.Pointer
