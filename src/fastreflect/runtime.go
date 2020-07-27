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

func runtimeTypeFromReflect(rt reflect.Type) runtimeType {
	// Note: a no-allocation equivalent that assumes the implementation of
	// reflect.Type is runtimeType(extractInterface(rt).data).
	return extractInterface(reflect.Zero(rt).Interface()).rtype
}
