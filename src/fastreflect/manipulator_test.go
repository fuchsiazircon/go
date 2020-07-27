package fastreflect_test

import (
	"fastreflect"
	"reflect"
	"testing"
)

func TestBoolManipulatorGet(t *testing.T) {
	m := fastreflect.BoolManipulator{} 
	x := true
	if got, want := m.Get(fastreflect.ValueOf(&x)), x; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestBoolManipulatorSet(t *testing.T) {
	m := fastreflect.BoolManipulator{}
	x := true
	m.Set(fastreflect.ValueOf(&x), false)
	if got, want := x, false; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestInt8ManipulatorGet(t *testing.T) {
	m := fastreflect.Int8Manipulator{}
	var x int8 = 5
	if got, want := m.Get(fastreflect.ValueOf(&x)), x; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestInt8ManipulatorSet(t *testing.T) {
	m := fastreflect.Int8Manipulator{}
	var x int8 = 5
		m.Set(fastreflect.ValueOf(&x), 1)
	if got, want := x, int8(1); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestInt16ManipulatorGet(t *testing.T) {
	m := fastreflect.Int16Manipulator{}
	var x int16 = 5
	if got, want := m.Get(fastreflect.ValueOf(&x)), x; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestInt16ManipulatorSet(t *testing.T) {
	m := fastreflect.Int16Manipulator{}
	var x int16 = 5
		m.Set(fastreflect.ValueOf(&x), 1)
	if got, want := x, int16(1); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestInt32ManipulatorGet(t *testing.T) {
	m := fastreflect.Int32Manipulator{}
	var x int32 = 5
	if got, want := m.Get(fastreflect.ValueOf(&x)), x; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestInt32ManipulatorSet(t *testing.T) {
	m := fastreflect.Int32Manipulator{}
	var x int32 = 5
		m.Set(fastreflect.ValueOf(&x), 1)
	if got, want := x, int32(1); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestInt64ManipulatorGet(t *testing.T) {
	m := fastreflect.Int64Manipulator{}
	var x int64 = 5
	if got, want := m.Get(fastreflect.ValueOf(&x)), x; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestInt64ManipulatorSet(t *testing.T) {
	m := fastreflect.Int64Manipulator{}
	var x int64 = 5
		m.Set(fastreflect.ValueOf(&x), 1)
	if got, want := x, int64(1); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestUint8ManipulatorGet(t *testing.T) {
	m := fastreflect.Uint8Manipulator{}
	var x uint8 = 5
	if got, want := m.Get(fastreflect.ValueOf(&x)), x; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestUint8ManipulatorSet(t *testing.T) {
	m := fastreflect.Uint8Manipulator{}
	var x uint8 = 5
		m.Set(fastreflect.ValueOf(&x), 1)
	if got, want := x, uint8(1); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestUint16ManipulatorGet(t *testing.T) {
	m := fastreflect.Uint16Manipulator{}
	var x uint16 = 5
	if got, want := m.Get(fastreflect.ValueOf(&x)), x; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestUint16ManipulatorSet(t *testing.T) {
	m := fastreflect.Uint16Manipulator{}
	var x uint16 = 5
		m.Set(fastreflect.ValueOf(&x), 1)
	if got, want := x, uint16(1); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestUint32ManipulatorGet(t *testing.T) {
	m := fastreflect.Uint32Manipulator{}
	var x uint32 = 5
	if got, want := m.Get(fastreflect.ValueOf(&x)), x; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestUint32ManipulatorSet(t *testing.T) {
	m := fastreflect.Uint32Manipulator{}
	var x uint32 = 5
		m.Set(fastreflect.ValueOf(&x), 1)
	if got, want := x, uint32(1); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestUint64ManipulatorGet(t *testing.T) {
	m := fastreflect.Uint64Manipulator{}
	var x uint64 = 5
	if got, want := m.Get(fastreflect.ValueOf(&x)), x; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestUint64ManipulatorSet(t *testing.T) {
	m := fastreflect.Uint64Manipulator{}
	var x uint64 = 5
		m.Set(fastreflect.ValueOf(&x), 1)
	if got, want := x, uint64(1); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestArrayManipulatorIndex(t *testing.T) {
	x := [3]uint32{1, 2, 3}
	mUint32 := fastreflect.Uint32Manipulator{}
	m := fastreflect.NewArrayManipulator(reflect.TypeOf(&x).Elem())
	v := fastreflect.ValueOf(&x)

	if got, want := m.Index(v, 0), fastreflect.Value(&x[0]); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	if got, want := m.Index(v, 1), fastreflect.Value(&x[1]); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	if got, want := m.Index(v, 2), fastreflect.Value(&x[2]); got != want {
		t.Errorf("got %v, want %v", got, want)
	}

	if got, want := mUint32.Get(m.Index(v, 2)), uint32(3); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	mUint32.Set(m.Index(v, 1), 5)
	if got, want := x[1], uint32(5); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestPtrManipulatorIsNil(t *testing.T) {
	m := fastreflect.PtrManipulator{}

	var x uint32
	xptr := &x
	if got, want := m.IsNil(fastreflect.ValueOf(&xptr)), false; got != want {
		t.Errorf("got %v, want %v", got, want)
	}

	xptr = nil
	if got, want := m.IsNil(fastreflect.ValueOf(&xptr)), true; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestPtrManipulatorElem(t *testing.T) {
	mUint32 := fastreflect.Uint32Manipulator{}
	m := fastreflect.PtrManipulator{}

	var x uint32 = 5
	xptr := &x
	if got, want := m.Elem(fastreflect.ValueOf(&xptr)), fastreflect.ValueOf(xptr); got != want {
		t.Errorf("got %v, want %v", got, want)
	}

	if got, want := mUint32.Get(m.Elem(fastreflect.ValueOf(&xptr))), uint32(5); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestSliceManipulatorLenNil(t *testing.T) {
	var x []uint32
	m := fastreflect.NewSliceManipulator(reflect.TypeOf(x))
	if got, want := m.Len(fastreflect.ValueOf(&x)), 0; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestSliceManipulatorLenZero(t *testing.T) {
	x := []uint32{}
	m := fastreflect.NewSliceManipulator(reflect.TypeOf(x))
	if got, want := m.Len(fastreflect.ValueOf(&x)), 0; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestSliceManipulatorLenNonZero(t *testing.T) {
	x := []uint32{1, 2, 3}
	m := fastreflect.NewSliceManipulator(reflect.TypeOf(x))
	if got, want := m.Len(fastreflect.ValueOf(&x)), 3; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestSliceManipulatorIndex(t *testing.T) {
	x := []uint32{1, 2, 3}
	mUint32 := fastreflect.Uint32Manipulator{}
	m := fastreflect.NewSliceManipulator(reflect.TypeOf(x))
	v := fastreflect.ValueOf(&x)

	if got, want := m.Index(v, 0), fastreflect.Value(&x[0]); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	if got, want := m.Index(v, 1), fastreflect.Value(&x[1]); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	if got, want := m.Index(v, 2), fastreflect.Value(&x[2]); got != want {
		t.Errorf("got %v, want %v", got, want)
	}

	if got, want := mUint32.Get(m.Index(v, 2)), uint32(3); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	mUint32.Set(m.Index(v, 1), 5)
	if got, want := x[1], uint32(5); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestStringManipulatorGet(t *testing.T) {
	m := fastreflect.StringManipulator{} 
	x := "abcd"
	if got, want := m.Get(fastreflect.ValueOf(&x)), x; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestStringManipulatorSet(t *testing.T) {
	m := fastreflect.StringManipulator{}
	x := "abcd"
	m.Set(fastreflect.ValueOf(&x), "xyz")
	if got, want := x, "xyz"; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestStructManipulatorField(t *testing.T) {
	type TestStruct struct {
		_ struct{} // offset: 0, length: 0
		a int8 // offset: 0, length 1
		b int32 // offset: 4, length 4
		c int8 // offset: 8, length 1
	}
	x := TestStruct{a:1, b: 2, c: 3}
	m := fastreflect.NewStructManipulator(reflect.TypeOf(x))
	v := fastreflect.ValueOf(&x)

	if got, want := m.Field(v, 0), fastreflect.Value(&x); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	if got, want := m.Field(v, 1), fastreflect.Value(&x.a); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	if got, want := m.Field(v, 2), fastreflect.Value(&x.b); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	if got, want := m.Field(v, 3), fastreflect.Value(&x.c); got != want {
		t.Errorf("got %v, want %v", got, want)
	}

	mInt8 := fastreflect.Int8Manipulator{}
	if got, want := mInt8.Get(m.Field(v, 1)), x.a; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	mInt8.Set(m.Field(v, 3), 5)
	if got, want := x.c, int8(5); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}
