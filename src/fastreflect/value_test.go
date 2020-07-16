package fastreflect_test

import (
	"fastreflect"
	"reflect"
	"testing"
	"unsafe"
)

func TestValueOfUntypedNil(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("expected panic when calling TypeOf() on untyped nil")
		}
	}()
	fastreflect.ValueOf(nil, nil)
}

func TestValueOfDifferentTypedNil(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("expected panic when calling TypeOf() with a nil of different type")
		}
	}()
	fastreflect.ValueOf(fastreflect.TypeOf((*int32)(nil)), (*bool)(nil))
}

func TestValueOfPointerToType(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("expected panic when calling TypeOf() with pointer to a type")
		}
	}()
	fastreflect.ValueOf(fastreflect.TypeOf((int32)(5)), (*int32)(nil))
}

func TestValueOfPointerElemType(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("expected panic when calling TypeOf() with pointer to a type")
		}
	}()
	fastreflect.ValueOf(fastreflect.TypeOf((*int32)(nil)), (int32)(5))
}

func TestValueOfPointerType(t *testing.T) {
	var x int32 = 5
	v := fastreflect.ValueOf(fastreflect.TypeOf(&x), &x)
	if got, want := v.Type().Kind(), fastreflect.Int32; got != want {
		t.Fatalf("got %v, want %v", got, want)
	}
	if got, want := (*int32)((unsafe.Pointer)(v.UnsafeAddr())), &x; got != want {
		t.Fatalf("got %v, want %v", got, want)
	}
	if got, want := v.Int32(), x; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestValueOfValueType(t *testing.T) {
	var x int32 = 5
	v := fastreflect.ValueOf(fastreflect.TypeOf(x), x)
	if got, want := v.Type().Kind(), fastreflect.Int32; got != want {
		t.Fatalf("got %v, want %v", got, want)
	}
	if got, want := (*int32)((unsafe.Pointer)(v.UnsafeAddr())), &x; got == want {
		t.Fatalf("got %v, want %v", got, want)
	}
	if got, want := v.Int32(), x; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestLenNil(t *testing.T) {
	x := []int32(nil)
	v := fastreflect.ValueOf(fastreflect.TypeOf(&x), &x)
	if got, want := v.Len(), len(x); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestLenZero(t *testing.T) {
	x := []int32{}
	v := fastreflect.ValueOf(fastreflect.TypeOf(&x), &x)
	if got, want := v.Len(), len(x); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestLenNonzero(t *testing.T) {
	x := []int32{1, 2, 3}
	v := fastreflect.ValueOf(fastreflect.TypeOf(&x), &x)
	if got, want := v.Len(), len(x); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestIndexSlice(t *testing.T) {
	x := []int32{1, 2, 3}
	v := fastreflect.ValueOf(fastreflect.TypeOf(&x), &x)

	if got, want := (*int32)((unsafe.Pointer)(v.Index(0).UnsafeAddr())), &x[0]; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	if got, want := (*int32)((unsafe.Pointer)(v.Index(1).UnsafeAddr())), &x[1]; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	if got, want := (*int32)((unsafe.Pointer)(v.Index(2).UnsafeAddr())), &x[2]; got != want {
		t.Errorf("got %v, want %v", got, want)
	}

	if got, want := v.Index(2).Int32(), x[2]; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	v.Index(1).SetInt32(5)
	if got, want := x[1], int32(5); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestIndexArray(t *testing.T) {
	x := [3]int32{1, 2, 3}
	v := fastreflect.ValueOf(fastreflect.TypeOf(&x), &x)

	if got, want := (*int32)((unsafe.Pointer)(v.Index(0).UnsafeAddr())), &x[0]; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	if got, want := (*int32)((unsafe.Pointer)(v.Index(1).UnsafeAddr())), &x[1]; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	if got, want := (*int32)((unsafe.Pointer)(v.Index(2).UnsafeAddr())), &x[2]; got != want {
		t.Errorf("got %v, want %v", got, want)
	}

	if got, want := v.Index(2).Int32(), x[2]; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	v.Index(1).SetInt32(5)
	if got, want := x[1], int32(5); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestField(t *testing.T) {
	type TestStruct struct {
		_ struct{}
		A uint16
		B uint8
		C string
	}
	x := TestStruct{A: 1, B: 2, C: "three"}
	v := fastreflect.ValueOf(fastreflect.TypeOf(&x), &x)

	if got, want := (*TestStruct)((unsafe.Pointer)(v.Field(0).UnsafeAddr())), &x; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	if got, want := (*TestStruct)((unsafe.Pointer)(v.Field(1).UnsafeAddr())), &x; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	if got, want := (*uint16)((unsafe.Pointer)(v.Field(1).UnsafeAddr())), &x.A; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	if got, want := (*uint8)((unsafe.Pointer)(v.Field(2).UnsafeAddr())), &x.B; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	if got, want := (*string)((unsafe.Pointer)(v.Field(3).UnsafeAddr())), &x.C; got != want {
		t.Errorf("got %v, want %v", got, want)
	}

	if got, want := v.Field(2).Uint8(), x.B; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	v.Field(1).SetUint16(5)
	if got, want := x.A, uint16(5); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestIsNilWhenTrue(t *testing.T) {
	var x *uint8
	v := fastreflect.ValueOf(fastreflect.TypeOf(&x), &x)
	if got, want := v.IsNil(), true; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestIsNilWhenFalse(t *testing.T) {
	var y uint8
	x := &y
	v := fastreflect.ValueOf(fastreflect.TypeOf(&x), &x)
	if got, want := v.IsNil(), false; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestElem(t *testing.T) {
	var y uint8 = 5
	x := &y
	v := fastreflect.ValueOf(fastreflect.TypeOf(&x), &x)
	if got, want := (*uint8)((unsafe.Pointer)(v.Elem().UnsafeAddr())), &y; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	if got, want := v.Elem().Uint8(), y; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	v.Elem().SetUint8(7)
	if got, want := y, uint8(7); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestBool(t *testing.T) {
	x := true
	v := fastreflect.ValueOf(fastreflect.TypeOf(&x), &x)
	if got, want := v.Bool(), x; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestSetBool(t *testing.T) {
	x := true
	y := false
	v := fastreflect.ValueOf(fastreflect.TypeOf(&x), &x)
	v.SetBool(y)
	if got, want := x, y; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestInt8(t *testing.T) {
	var x int8 = 1
	v := fastreflect.ValueOf(fastreflect.TypeOf(&x), &x)
	if got, want := v.Int8(), x; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestSetInt8(t *testing.T) {
	var x int8 = 1
	var y int8 = 2
	v := fastreflect.ValueOf(fastreflect.TypeOf(&x), &x)
	v.SetInt8(y)
	if got, want := x, y; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestInt16(t *testing.T) {
	var x int16 = 1
	v := fastreflect.ValueOf(fastreflect.TypeOf(&x), &x)
	if got, want := v.Int16(), x; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}
func TestSetInt16(t *testing.T) {
	var x int16 = 1
	var y int16 = 2
	v := fastreflect.ValueOf(fastreflect.TypeOf(&x), &x)
	v.SetInt16(y)
	if got, want := x, y; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestInt32(t *testing.T) {
	var x int32 = 1
	v := fastreflect.ValueOf(fastreflect.TypeOf(&x), &x)
	if got, want := v.Int32(), x; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}
func TestSetInt32(t *testing.T) {
	var x int32 = 1
	var y int32 = 2
	v := fastreflect.ValueOf(fastreflect.TypeOf(&x), &x)
	v.SetInt32(y)
	if got, want := x, y; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestInt64(t *testing.T) {
	var x int64 = 1
	v := fastreflect.ValueOf(fastreflect.TypeOf(&x), &x)
	if got, want := v.Int64(), x; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestSetInt64(t *testing.T) {
	var x int64 = 1
	var y int64 = 2
	v := fastreflect.ValueOf(fastreflect.TypeOf(&x), &x)
	v.SetInt64(y)
	if got, want := x, y; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestUint8(t *testing.T) {
	var x uint8 = 1
	v := fastreflect.ValueOf(fastreflect.TypeOf(&x), &x)
	if got, want := v.Uint8(), x; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestSetUint8(t *testing.T) {
	var x uint8 = 1
	var y uint8 = 2
	v := fastreflect.ValueOf(fastreflect.TypeOf(&x), &x)
	v.SetUint8(y)
	if got, want := x, y; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestUint16(t *testing.T) {
	var x uint16 = 1
	v := fastreflect.ValueOf(fastreflect.TypeOf(&x), &x)
	if got, want := v.Uint16(), x; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestSetUint16(t *testing.T) {
	var x uint16 = 1
	var y uint16 = 2
	v := fastreflect.ValueOf(fastreflect.TypeOf(&x), &x)
	v.SetUint16(y)
	if got, want := x, y; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestUint32(t *testing.T) {
	var x uint32 = 1
	v := fastreflect.ValueOf(fastreflect.TypeOf(&x), &x)
	if got, want := v.Uint32(), x; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestSetUint32(t *testing.T) {
	var x uint32 = 1
	var y uint32 = 2
	v := fastreflect.ValueOf(fastreflect.TypeOf(&x), &x)
	v.SetUint32(y)
	if got, want := x, y; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestUint64(t *testing.T) {
	var x uint64 = 1
	v := fastreflect.ValueOf(fastreflect.TypeOf(&x), &x)
	if got, want := v.Uint64(), x; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestSetUint64(t *testing.T) {
	var x uint64 = 1
	var y uint64 = 2
	v := fastreflect.ValueOf(fastreflect.TypeOf(&x), &x)
	v.SetUint64(y)
	if got, want := x, y; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestFloat32(t *testing.T) {
	var x float32 = 1
	v := fastreflect.ValueOf(fastreflect.TypeOf(&x), &x)
	if got, want := v.Float32(), x; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestSetFloat32(t *testing.T) {
	var x float32 = 1
	var y float32 = 2
	v := fastreflect.ValueOf(fastreflect.TypeOf(&x), &x)
	v.SetFloat32(y)
	if got, want := x, y; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestFloat64(t *testing.T) {
	var x float64 = 1
	v := fastreflect.ValueOf(fastreflect.TypeOf(&x), &x)
	if got, want := v.Float64(), x; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestSetFloat64(t *testing.T) {
	var x float64 = 1
	var y float64 = 2
	v := fastreflect.ValueOf(fastreflect.TypeOf(&x), &x)
	v.SetFloat64(y)
	if got, want := x, y; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestString(t *testing.T) {
	x := "abcd"
	v := fastreflect.ValueOf(fastreflect.TypeOf(&x), &x)
	if got, want := v.String(), x; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestSetString(t *testing.T) {
	x := "abcd"
	y := "xyz"
	v := fastreflect.ValueOf(fastreflect.TypeOf(&x), &x)
	v.SetString(y)
	if got, want := x, y; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestBytes(t *testing.T) {
	x := []byte{1, 2, 3}
	v := fastreflect.ValueOf(fastreflect.TypeOf(&x), &x)
	if got, want := v.Bytes(), x; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestSetBytes(t *testing.T) {
	x := []byte{1, 2, 3}
	y := []byte{4, 5}
	v := fastreflect.ValueOf(fastreflect.TypeOf(&x), &x)
	v.SetBytes(y)
	if got, want := x, y; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestSetNil(t *testing.T) {
	var x int64
	y := &x
	v := fastreflect.ValueOf(fastreflect.TypeOf(&y), &y)
	v.SetNil()
	if got, want := y, (*int64)(nil); got != want {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestSetNew(t *testing.T) {
	var x *int64
	v := fastreflect.ValueOf(fastreflect.TypeOf(&x), &x)
	v.SetNew()
	if got, want := *x, int64(0); got != want {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestSetMakeSlice(t *testing.T) {
	var x []int32
	v := fastreflect.ValueOf(fastreflect.TypeOf(&x), &x)
	v.SetMakeSlice(3, 4)

	if got, want := len(x), 3; got != want {
		t.Fatalf("got %v, want %v", got, want)
	}
	if got, want := cap(x), 4; got != want {
		t.Fatalf("got %v, want %v", got, want)
	}
	if got, want := x[0], int32(0); got != want {
		t.Fatalf("got %v, want %v", got, want)
	}

	x[0] = 1
	v.SetMakeSlice(1, 2)
	if got, want := len(x), 1; got != want {
		t.Fatalf("got %v, want %v", got, want)
	}
	if got, want := cap(x), 2; got != want {
		t.Fatalf("got %v, want %v", got, want)
	}
	if got, want := x[0], int32(0); got != want {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestSet(t *testing.T) {
	var x int64 = 1
	var y int64 = 2
	vx := fastreflect.ValueOf(fastreflect.TypeOf(&x), &x)
	vy := fastreflect.ValueOf(fastreflect.TypeOf(y), y)
	vx.Set(vy)
	if got, want := x, y; got != want {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestZero(t *testing.T) {
	if got, want := fastreflect.Zero(fastreflect.TypeOf(int32(4))).Int32(), int32(0); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	if got, want := fastreflect.Zero(fastreflect.TypeOf("abcd")).String(), ""; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestNew(t *testing.T) {
	type TestStruct struct {
		a int64
		b int8
	}

	typ := fastreflect.TypeOf(TestStruct{})
	val := fastreflect.New(typ)

	if got, want := val.Type().Kind(), fastreflect.Struct; got != want {
		t.Fatalf("got %v, want %v", got, want)
	}

	if got, want := val.Field(0).Int64(), int64(0); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	if got, want := val.Field(1).Int8(), int8(0); got != want {
		t.Errorf("got %v, want %v", got, want)
	}

	val.Field(0).SetInt64(1)
	val.Field(1).SetInt8(2)
	if got, want := val.Field(0).Int64(), int64(1); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	if got, want := val.Field(1).Int8(), int8(2); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestAddr(t *testing.T) {
	typ := fastreflect.TypeOf(int32(5))
	val := fastreflect.New(typ)
	v := val.Addr()

	if got, want := v.Type().Kind(), fastreflect.Ptr; got != want {
		t.Fatalf("got %v, want %v", got, want)
	}
	if got, want := v.Elem().Type(), typ; got != want {
		t.Fatalf("got %v, want %v", got, want)
	}

	if got, want := v.Elem().Int32(), int32(0); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	v.Elem().SetInt32(5)
	if got, want := v.Elem().Int32(), int32(5); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestMakeSlice(t *testing.T) {
	typ := fastreflect.TypeOf(int32(0))
	s := fastreflect.MakeSlice(typ, 5, 7)
	if got, want := s.Type().Kind(), fastreflect.Slice; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	if got, want := s.Type().Elem(), typ; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	if got, want := s.Len(), 5; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	if got, want := s.Cap(), 7; got != want {
		t.Errorf("got %v, want %v", got, want)
	}

	if got, want := s.Index(5).Int32(), int32(0); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	s.Index(5).SetInt32(8)
	if got, want := s.Index(5).Int32(), int32(8); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}
