package fastreflect_test

import (
	"fastreflect"
	"reflect"
	"testing"
	"unsafe"
)

func TestTypeOf(t *testing.T) {
	type testCaseStructField struct {
		Name   string
		Kind   fastreflect.Kind
		Tag    fastreflect.StructTag
		Offset uintptr
		Index  []int
	}
	type testCase struct {
		Input interface{}

		Kind  fastreflect.Kind
		Align uintptr
		Size  uintptr
		Name  string

		HasLen bool
		Len    int

		HasElem  bool
		ElemKind fastreflect.Kind

		HasStructField bool
		StructField    []testCaseStructField

		String string
	}
	type NamedTestStruct struct {
		_ struct{}
		A int32
		B []int8
	}
	testCases := []testCase{
		{
			Input:  false,
			Kind:   fastreflect.Bool,
			Name:   "bool",
			Align:  unsafe.Alignof(false),
			Size:   unsafe.Sizeof(false),
			String: "bool",
		},
		{
			Input:  int8(0),
			Kind:   fastreflect.Int8,
			Name:   "int8",
			Align:  unsafe.Alignof(int8(1)),
			Size:   unsafe.Sizeof(int8(1)),
			String: "int8",
		},
		{
			Input:  int16(0),
			Kind:   fastreflect.Int16,
			Name:   "int16",
			Align:  unsafe.Alignof(int16(1)),
			Size:   unsafe.Sizeof(int16(1)),
			String: "int16",
		},
		{
			Input:  int32(0),
			Kind:   fastreflect.Int32,
			Name:   "int32",
			Align:  unsafe.Alignof(int32(1)),
			Size:   unsafe.Sizeof(int32(1)),
			String: "int32",
		},
		{
			Input:  int64(0),
			Kind:   fastreflect.Int64,
			Name:   "int64",
			Align:  unsafe.Alignof(int64(1)),
			Size:   unsafe.Sizeof(int64(1)),
			String: "int64",
		},
		{
			Input:  uint8(0),
			Kind:   fastreflect.Uint8,
			Name:   "uint8",
			Align:  unsafe.Alignof(uint8(0)),
			Size:   unsafe.Sizeof(uint8(0)),
			String: "uint8",
		},
		{
			Input:  uint16(0),
			Kind:   fastreflect.Uint16,
			Name:   "uint16",
			Align:  unsafe.Alignof(uint16(0)),
			Size:   unsafe.Sizeof(uint16(0)),
			String: "uint16",
		},
		{
			Input:  uint32(0),
			Kind:   fastreflect.Uint32,
			Name:   "uint32",
			Align:  unsafe.Alignof(uint32(0)),
			Size:   unsafe.Sizeof(uint32(0)),
			String: "uint32",
		},
		{
			Input:  uint64(0),
			Kind:   fastreflect.Uint64,
			Name:   "uint64",
			Align:  unsafe.Alignof(uint64(0)),
			Size:   unsafe.Sizeof(uint64(0)),
			String: "uint64",
		},
		{
			Input:  "",
			Kind:   fastreflect.String,
			Name:   "string",
			Align:  unsafe.Alignof(reflect.StringHeader{}),
			Size:   unsafe.Sizeof(reflect.StringHeader{}),
			String: "string",
		},
		{
			Input:  "abcd",
			Kind:   fastreflect.String,
			Name:   "string",
			Align:  unsafe.Alignof(reflect.StringHeader{}),
			Size:   unsafe.Sizeof(reflect.StringHeader{}),
			String: "string",
		},
		{
			Input:    [0]int8{},
			Kind:     fastreflect.Array,
			Align:    1,
			Size:     0,
			HasLen:   true,
			Len:      0,
			HasElem:  true,
			ElemKind: fastreflect.Int8,
			String:   "[0]int8",
		},
		{
			Input:    [3]int16{},
			Kind:     fastreflect.Array,
			Align:    2,
			Size:     6,
			HasLen:   true,
			Len:      3,
			HasElem:  true,
			ElemKind: fastreflect.Int16,
			String:   "[3]int16",
		},
		{
			Input:    [3][2]int32{},
			Kind:     fastreflect.Array,
			Align:    4,
			Size:     24,
			HasLen:   true,
			Len:      3,
			HasElem:  true,
			ElemKind: fastreflect.Array,
			String:   "[3][2]int32",
		},
		{
			Input:    []int16(nil),
			Kind:     fastreflect.Slice,
			Align:    unsafe.Alignof(reflect.SliceHeader{}),
			Size:     24,
			HasElem:  true,
			ElemKind: fastreflect.Int16,
			String:   "[]int16",
		},
		{
			Input:    []int16{},
			Kind:     fastreflect.Slice,
			Align:    unsafe.Alignof(reflect.SliceHeader{}),
			Size:     unsafe.Sizeof(reflect.SliceHeader{}),
			HasElem:  true,
			ElemKind: fastreflect.Int16,
			String:   "[]int16",
		},
		{
			Input:    []int16{1, 2, 3},
			Kind:     fastreflect.Slice,
			Align:    unsafe.Alignof(reflect.SliceHeader{}),
			Size:     unsafe.Sizeof(reflect.SliceHeader{}),
			HasElem:  true,
			ElemKind: fastreflect.Int16,
			String:   "[]int16",
		},
		{
			Input:    (*int16)(nil),
			Kind:     fastreflect.Ptr,
			Align:    unsafe.Alignof((*int)(nil)),
			Size:     unsafe.Sizeof((*int)(nil)),
			HasElem:  true,
			ElemKind: fastreflect.Int16,
			String:   "*int16",
		},
		{
			Input:    &struct{}{},
			Kind:     fastreflect.Ptr,
			Align:    unsafe.Alignof((*int)(nil)),
			Size:     unsafe.Sizeof((*int)(nil)),
			HasElem:  true,
			ElemKind: fastreflect.Struct,
			String:   "*struct {}",
		},
		{
			Input:          struct{}{},
			Kind:           fastreflect.Struct,
			Align:          1,
			Size:           0,
			HasStructField: true,
			StructField:    []testCaseStructField{},
			String:         "struct {}",
		},
		{
			Input: struct {
				a int8
				B int32
				C int8
			}{1, 2, 3},
			Kind:           fastreflect.Struct,
			Align:          4,
			Size:           12,
			HasStructField: true,
			StructField: []testCaseStructField{
				{Name: "a", Offset: 0, Kind: fastreflect.Int8, Index: []int{0}},
				{Name: "B", Offset: 4, Kind: fastreflect.Int32, Index: []int{1}},
				{Name: "C", Offset: 8, Kind: fastreflect.Int8, Index: []int{2}},
			},
			String: "struct { a int8; B int32; C int8 }",
		},
		{
			Input:          NamedTestStruct{A: 2, B: nil},
			Name:           "NamedTestStruct",
			Kind:           fastreflect.Struct,
			Align:          8,
			Size:           8 + unsafe.Sizeof(reflect.SliceHeader{}),
			HasStructField: true,
			StructField: []testCaseStructField{
				{Name: "_", Offset: 0, Kind: fastreflect.Struct, Index: []int{0}},
				{Name: "A", Offset: 0, Kind: fastreflect.Int32, Index: []int{1}},
				{Name: "B", Offset: 8, Kind: fastreflect.Slice, Index: []int{2}},
			},
			String: "fastreflect_test.NamedTestStruct",
		},
	}
	for _, testCase := range testCases {
		typ := fastreflect.TypeOf(testCase.Input)
		if got, want := typ.Kind(), testCase.Kind; got != want {
			t.Errorf("invalid kind: got %v, want %v", got, want)
		}
		if got, want := typ.Name(), testCase.Name; got != want {
			t.Errorf("invalid name: got %v, want %v", got, want)
		}
		if got, want := typ.Align(), int(testCase.Align); got != want {
			t.Errorf("invalid alignment: got %v, want %v", got, want)
		}
		if got, want := typ.Size(), testCase.Size; got != want {
			t.Errorf("invalid size: got %v, want %v", got, want)
		}
		if got, want := typ.String(), testCase.String; got != want {
			t.Errorf("invalid String(): got %v, want %v", got, want)
		}
		if testCase.HasLen {
			if got, want := typ.Len(), testCase.Len; got != want {
				t.Errorf("invalid len: got %v, want %v", got, want)
			}
		} else {
			func() {
				defer func() {
					if r := recover(); r == nil {
						t.Errorf("expected panic when calling Len()")
					}
				}()
				typ.Len()
			}()
		}
		if testCase.HasElem {
			if got, want := typ.Elem().Kind(), testCase.ElemKind; got != want {
				t.Errorf("invalid elem kind: got %v, want %v", got, want)
			}
		} else {
			func() {
				defer func() {
					if r := recover(); r == nil {
						t.Errorf("expected panic when calling Elem()")
					}
				}()
				typ.Elem()
			}()
		}
		if testCase.HasStructField {
			if got, want := typ.NumField(), len(testCase.StructField); got != want {
				t.Errorf("invalid number of struct fields: got %v, want %v", got, want)
			} else {
				for i, f := range testCase.StructField {
					tf := typ.Field(i)
					if got, want := tf.Name, f.Name; got != want {
						t.Errorf("invalid struct field name: got %v, want %v", got, want)
					}
					if got, want := tf.Offset, f.Offset; got != want {
						t.Errorf("invalid struct field offset: got %v, want %v", got, want)
					}
					if len(tf.Index) != 1 {
						panic("assumed tests would use indexes of 1")
					}
					if got, want := tf.Index[0], f.Index[0]; got != want {
						t.Errorf("invalid struct field index: got %v, want %v", got, want)
					}
					if got, want := tf.Type.Kind(), f.Kind; got != want {
						t.Errorf("invalid struct field kind: got %v, want %v", got, want)
					}
				}
			}
		} else {
			func() {
				defer func() {
					if r := recover(); r == nil {
						t.Errorf("expected panic when calling NumField()")
					}
				}()
				typ.NumField()
			}()
			func() {
				defer func() {
					if r := recover(); r == nil {
						t.Errorf("expected panic when calling Field(0)")
					}
				}()
				typ.Field(0)
			}()
		}
	}
}

func TestTypeTag(t *testing.T) {
	type TestStruct struct {
		Field int32 `first:"abc" second:"def" third:"xyz"`
	}
	typ := fastreflect.TypeOf(TestStruct{})
	if got, want := typ.NumField(), 1; got != want {
		t.Fatalf("expected a single field: got %v, want %v", got, want)
	}

	tag := typ.Field(0).Tag
	if got, want := string(tag), `first:"abc" second:"def" third:"xyz"`; got != want {
		t.Fatalf("got %v, want %v", got, want)
	}

	if got, want := tag.Get("first"), "abc"; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	if got, ok := tag.Lookup("second"); ok {
		if want := "def"; got != want {
			t.Errorf("got %v, want %v", got, want)
		}
	} else {
		t.Errorf("second tag not found")
	}
	if got, ok := tag.Lookup("third"); ok {
		if want := "xyz"; got != want {
			t.Errorf("got %v, want %v", got, want)
		}
	} else {
		t.Errorf("third tag not found")
	}

	if _, ok := tag.Lookup("fourth"); ok {
		t.Errorf("fourth tag not present")
	}
}

type RecursionA struct {
	B *RecursionB
}
type RecursionB struct {
	A *RecursionA
}

func TestTypeOfRecursion(t *testing.T) {
	value := RecursionA{&RecursionB{&RecursionA{nil}}}
	typ := fastreflect.TypeOf(value)
	if got, want := typ.Field(0).Type.Elem().Field(0).Type.Elem(), typ; got != want {
		t.Errorf("different types for A. got %v, want %v", got, want)
	}
}

func TestConvertibleTo(t *testing.T) {
	// fill in
}

func TestAssignableTo(t *testing.T) {
	// fill in
}

func TestFieldByName(t *testing.T) {
	type TestStruct struct {
		_     struct{}
		Alpha int32
		Beta  bool
	}
	value := TestStruct{Alpha: 1, Beta: true}
	typ := fastreflect.TypeOf(value)

	if fld, ok := typ.FieldByName("_"); ok {
		if got, want := fld.Index[0], 0; got != want {
			t.Errorf("got %v, want %v", got, want)
		}
	} else {
		t.Errorf("field not found")
	}
	if fld, ok := typ.FieldByName("Alpha"); ok {
		if got, want := fld.Index[0], 1; got != want {
			t.Errorf("got %v, want %v", got, want)
		}
	} else {
		t.Errorf("field not found")
	}
	if fld, ok := typ.FieldByName("Beta"); ok {
		if got, want := fld.Index[0], 2; got != want {
			t.Errorf("got %v, want %v", got, want)
		}
	} else {
		t.Errorf("field not found")
	}

	if _, ok := typ.FieldByName("Other"); ok {
		t.Errorf("field should not have been found")
	}
}

func TestTypeInterning(t *testing.T) {
	if fastreflect.TypeOf(int32(0)) != fastreflect.TypeOf(int32(4)) {
		t.Errorf("expected identical type values")
	}
	if fastreflect.TypeOf(struct{ a int8 }{1}) != fastreflect.TypeOf(struct{ a int8 }{2}) {
		t.Errorf("expected identical type values")
	}

	if fastreflect.TypeOf(int32(0)) == fastreflect.TypeOf(uint32(0)) {
		t.Errorf("expected different types")
	}
}

func TestSliceOf(t *testing.T) {
	i32Type := fastreflect.TypeOf(int32(0))
	typ := fastreflect.SliceOf(i32Type)

	if got, want := typ.Kind(), fastreflect.Slice; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	if got, want := typ.Align(), int(unsafe.Alignof(reflect.SliceHeader{})); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	if got, want := typ.Size(), unsafe.Sizeof(reflect.SliceHeader{}); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	if got, want := typ.Elem(), i32Type; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestPtrTo(t *testing.T) {
	i32Type := fastreflect.TypeOf(int32(0))
	typ := fastreflect.PtrTo(i32Type)

	if got, want := typ.Kind(), fastreflect.Ptr; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	if got, want := typ.Align(), int(unsafe.Alignof((*int32)(nil))); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	if got, want := typ.Size(), unsafe.Sizeof((*int32)(nil)); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	if got, want := typ.Elem(), i32Type; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}
