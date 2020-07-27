package fastreflect

import (
	"reflect"
	"strconv"
	"strings"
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
	String
	Array
	Slice
	Ptr
	Struct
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
	default:
		panic("unknown kind")
	}
}

type Type struct {
	rtype        runtimeType
	kind         Kind
	name         string
	len          int
	align        int
	size         uintptr
	elemType     *Type
	structFields []StructField
}

type StructTag string

func (tag StructTag) Get(key string) string {
	if value, ok := tag.Lookup(key); ok {
		return value
	}
	panic("key " + key + " not found")
}

func (tag StructTag) Lookup(key string) (value string, ok bool) {
	parts := strings.Split(strings.TrimSpace(string(tag)), `"`)
	if len(parts)%2 != 1 && parts[len(parts)-1] == "" {
		panic("invalid tag format")
	}
	parts = parts[:len(parts)-1]
	for i := 0; i < len(parts); i += 2 {
		parts[i] = strings.TrimSpace(parts[i])
		if !strings.HasSuffix(parts[i], ":") {
			panic("invalid tag format")
		}
		parts[i] = strings.TrimSuffix(parts[i], ":")
	}
	for i := 0; i < len(parts); i += 2 {
		if parts[i] == key {
			return parts[i+1], true
		}
	}
	return "", false
}

type StructField struct {
	Name   string
	Type   *Type
	Tag    StructTag
	Offset uintptr
}

func TypeOf(v interface{}) *Type {
	definedTypes := map[runtimeType]*Type{}
	return typeOf(definedTypes, reflect.TypeOf(v))
}

func typeOf(definedTypes map[runtimeType]*Type, rt reflect.Type) *Type {
	rtype := runtimeTypeFromReflect(rt)
	if typ, ok := definedTypes[rtype]; ok {
		return typ
	}
	typ := &Type{
		rtype: rtype,
		align: rt.Align(),
		size:  rt.Size(),
		name:  rt.Name(),
	}
	definedTypes[rtype] = typ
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
	case reflect.String:
		typ.kind = String
	case reflect.Array:
		typ.elemType = typeOf(definedTypes, rt.Elem())
		typ.kind = Array
		typ.len = rt.Len()
	case reflect.Slice:
		typ.elemType = typeOf(definedTypes, rt.Elem())
		typ.kind = Slice
	case reflect.Ptr:
		typ.elemType = typeOf(definedTypes, rt.Elem())
		typ.kind = Ptr
	case reflect.Struct:
		typ.kind = Struct
		typ.structFields = make([]StructField, rt.NumField())
		for i := 0; i < rt.NumField(); i++ {
			fld := rt.Field(i)
			typ.structFields[i] = StructField{
				Name:   fld.Name,
				Type:   typeOf(definedTypes, fld.Type),
				Tag:    StructTag(fld.Tag),
				Offset: fld.Offset,
			}
		}
	default:
		panic("unhandled type")
	}
	return typ
}

func (typ *Type) Kind() Kind {
	return typ.kind
}

func (typ *Type) Name() string {
	return typ.name
}

func (typ *Type) Len() int {
	if typ.kind != Array {
		panic("Len() may only be called on Array kinded types")
	}
	return typ.len
}

func (typ *Type) Align() int {
	return typ.align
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

func (typ *Type) String() string {
	if typ.name != "" {
		return typ.name
	}
	switch typ.kind {
	case Array:
		return "[" + strconv.FormatUint(uint64(typ.len), 10) + "]" + typ.elemType.String()
	case Slice:
		return "[]" + typ.elemType.String()
	case Ptr:
		return "*" + typ.elemType.String()
	case Struct:
		s := "struct{"
		for i, fld := range typ.structFields {
			if i != 0 {
				s += "; "
			}
			s += fld.Name + " " + fld.Type.String()
		}
		s += "}"
		return s
	}
	return typ.kind.String()
}
