package fastreflect

import "unsafe"

type Value unsafe.Pointer


// Layout of an interface in memory.
// See emptyInterface in reflect package's value.go.
type interfaceImpl struct {
	typ unsafe.Pointer
	data unsafe.Pointer
}

// Get a value representing the contents of the interface.
func ValueOf(v interface{}) Value {
	// This is equivalent to reflect.ValueOf(v).Elem().UnsafeAddr(),
	// but does not require a heap allocation.
	i := (*interfaceImpl)(unsafe.Pointer(&v))
	return Value(i.data)
}
