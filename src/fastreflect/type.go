package fastreflect

import (
	"reflect"
	"sync"
)

type Kind int

const (
	_ Kind = iota
	Bool
	Int8
	Int16
	Int32
	Int64
	Uint8
	Uint16
	Uint32
	Uint64
	Float32
	Float64
	String
	Array
	Slice
	Ptr
	Struct
	Map
	Interface
	Uintptr
	Uint
	Int
	UnsafePointer
	Chan
	Func
)

func (k Kind) String() string {
	switch k {
	case Bool:
		return "bool"
	case Int8:
		return "int8"
	case Int16:
		return "int16"
	case Int32:
		return "int32"
	case Int64:
		return "int64"
	case Uint8:
		return "uint8"
	case Uint16:
		return "uint16"
	case Uint32:
		return "uint32"
	case Uint64:
		return "uint64"
	case Float32:
		return "float32"
	case Float64:
		return "float64"
	case String:
		return "string"
	case Array:
		return "array"
	case Slice:
		return "slice"
	case Ptr:
		return "ptr"
	case Struct:
		return "struct"
	case Map:
		return "map"
	case Interface:
		return "interface"
	case Uintptr:
		return "uintptr"
	case Uint:
		return "uint"
	case Int:
		return "int"
	case UnsafePointer:
		return "unsafe_pointer"
	case Chan:
		return "chan"
	case Func:
		return "func"
	default:
		panic("unknown kind")
	}
}

type Type struct {
	rtype        runtimeType
	rt           reflect.Type
	kind         Kind
	len          int
	size         uintptr
	elemType     *Type
	structFields []StructField
}

type StructTag string

func (tag StructTag) Get(key string) string {
	return reflect.StructTag(tag).Get(key)
}

func (tag StructTag) Lookup(key string) (value string, ok bool) {
	return reflect.StructTag(tag).Lookup(key)
}

type StructField struct {
	Name   string
	Type   *Type
	Tag    StructTag
	Offset uintptr
	Index  []int
}

var definedTypes = map[reflect.Type]*Type{}
var muDefinedTypes sync.Mutex

func TypeOf(v interface{}) *Type {
	muDefinedTypes.Lock()
	defer muDefinedTypes.Unlock()
	return typeOf(reflect.TypeOf(v))
}

func typeOf(rt reflect.Type) *Type {
	if typ, ok := definedTypes[rt]; ok {
		return typ
	}
	typ := &Type{
		rtype: runtimeTypeFromReflectType(rt),
		rt:    rt,
		size:  rt.Size(),
	}
	definedTypes[rt] = typ
	switch rt.Kind() {
	case reflect.Bool:
		typ.kind = Bool
	case reflect.Int8:
		typ.kind = Int8
	case reflect.Int16:
		typ.kind = Int16
	case reflect.Int32:
		typ.kind = Int32
	case reflect.Int64:
		typ.kind = Int64
	case reflect.Uint8:
		typ.kind = Uint8
	case reflect.Uint16:
		typ.kind = Uint16
	case reflect.Uint32:
		typ.kind = Uint32
	case reflect.Uint64:
		typ.kind = Uint64
	case reflect.Float32:
		typ.kind = Float32
	case reflect.Float64:
		typ.kind = Float64
	case reflect.String:
		typ.kind = String
	case reflect.Array:
		typ.elemType = typeOf(rt.Elem())
		typ.kind = Array
		typ.len = rt.Len()
	case reflect.Slice:
		typ.elemType = typeOf(rt.Elem())
		typ.kind = Slice
	case reflect.Ptr:
		typ.elemType = typeOf(rt.Elem())
		typ.kind = Ptr
	case reflect.Struct:
		typ.kind = Struct
		typ.structFields = make([]StructField, rt.NumField())
		for i := 0; i < rt.NumField(); i++ {
			fld := rt.Field(i)
			typ.structFields[i] = StructField{
				Name:   fld.Name,
				Type:   typeOf(fld.Type),
				Tag:    StructTag(fld.Tag),
				Offset: fld.Offset,
				Index:  fld.Index,
			}
		}
	// The following are not fully supported:
	case reflect.Map:
		typ.kind = Map
	case reflect.Interface:
		typ.kind = Interface
	case reflect.Uintptr:
		typ.kind = Uintptr
	case reflect.Uint:
		typ.kind = Uint
	case reflect.Int:
		typ.kind = Int
	case reflect.UnsafePointer:
		typ.kind = UnsafePointer
	case reflect.Chan:
		typ.kind = Chan
	case reflect.Func:
		typ.kind = Func
	default:
		panic("unhandled type " + rt.String())
	}
	return typ
}

func (typ *Type) Kind() Kind {
	return typ.kind
}

func (typ *Type) Name() string {
	return typ.rt.Name()
}

func (typ *Type) Len() int {
	if typ.kind != Array {
		panic("Len() may only be called on Array kinded types")
	}
	return typ.len
}

func (typ *Type) Align() int {
	return typ.rt.Align()
}

func (typ *Type) Size() uintptr {
	return typ.size
}

func (typ *Type) Elem() *Type {
	if typ.elemType == nil {
		panic("Elem() may only be called on Array, Slice or Ptr kinded types")
	}
	return typ.elemType
}

func (typ *Type) NumField() int {
	if typ.kind != Struct {
		panic("NumField() may only be called on Struct kinded types")
	}
	return len(typ.structFields)
}

func (typ *Type) Field(index int) StructField {
	if typ.kind != Struct {
		panic("Field() may only be called on Struct kinded types")
	}
	return typ.structFields[index]
}

func (typ *Type) FieldByName(name string) (StructField, bool) {
	for _, fld := range typ.structFields {
		if fld.Name == name {
			return fld, true
		}
	}
	return StructField{}, false
}

func (typ *Type) String() string {
	return typ.rt.String()
}

func (typ *Type) ConvertibleTo(ot *Type) bool {
	return typ.rt.ConvertibleTo(ot.rt)
}

func (typ *Type) AssignableTo(ot *Type) bool {
	return typ.rt.AssignableTo(ot.rt)
}

// TODO(bprosnitz) Get rid of this.
// This currently exists to support calling methods.
func (typ *Type) ReflectType() reflect.Type {
	return typ.rt
}

func SliceOf(typ *Type) *Type {
	rtSlice := reflect.SliceOf(typ.rt)
	muDefinedTypes.Lock()
	defer muDefinedTypes.Unlock()
	if t, ok := definedTypes[rtSlice]; ok {
		return t
	}
	st := &Type{
		rtype:    runtimeTypeFromReflectType(rtSlice),
		rt:       rtSlice,
		kind:     Slice,
		size:     rtSlice.Size(),
		elemType: typ,
	}
	definedTypes[rtSlice] = st
	return st
}

func PtrTo(typ *Type) *Type {
	rtPtr := reflect.PtrTo(typ.rt)
	muDefinedTypes.Lock()
	defer muDefinedTypes.Unlock()
	if t, ok := definedTypes[rtPtr]; ok {
		return t
	}
	rt := &Type{
		rtype:    runtimeTypeFromReflectType(rtPtr),
		rt:       rtPtr,
		kind:     Ptr,
		size:     rtPtr.Size(),
		elemType: typ,
	}
	definedTypes[rtPtr] = rt
	return rt
}
