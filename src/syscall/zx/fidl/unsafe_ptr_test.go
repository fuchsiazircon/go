package fidl_test

import (
	"testing"
	"unsafe"
	"reflect"
)

func TestPtrFromInterface(t *testing.T) {
	var x uint32
	if got, want := uintptr(ptrFromInterface(&x).raw()), uintptr(unsafe.Pointer(&x)); got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}

func TestPointerNil(t *testing.T) {
	var x *uint32
	if !ptrFromInterface(&x).pointerIsNil() {
		t.Errorf("pointerIsNil unexpectedly false")
	}
	var y uint32
	x = &y
	if ptrFromInterface(&x).pointerIsNil() {
		t.Errorf("pointerIsNil unexpectedly true")
	}
	ptrFromInterface(&x).pointerSetNil()
	if !ptrFromInterface(&x).pointerIsNil() {
		t.Errorf("pointerIsNil unexpectedly false")
	}
}

func TestPointerDeref(t *testing.T) {
	var x uint32 = 5
	var y *uint32 = &x
	var z **uint32 = &y
	zptr := ptrFromInterface(&z)
	if zptr.pointerIsNil() {
		t.Fatal("pointerIsNil unexpectedly true")
	}
	yptr := zptr.pointerDeref()
	if yptr.pointerIsNil() {
		t.Fatal("pointerIsNil unexpectedly true")
	}
	xptr := yptr.pointerDeref()
	if got, want := xptr.uint32(), x; got != want {
		t.Errorf("got %d, want %d", got, want)
	}
	var newVal uint32 = 7
	xptr.setUint32(newVal)
	if got, want := **z, newVal; got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}

func TestStructFields(t *testing.T) {
	type TestStruct struct {
		A uint8
		B uint32
	}
	typ := reflect.TypeOf(TestStruct{})
	x := TestStruct{1, 2}
	ptr := ptrFromInterface(&x)

	if got, want := uintptr(ptr.field(typ, 0).p), uintptr(ptr.p); got != want {
		t.Errorf("got %d, want %d", got, want)
	}
	if got, want := ptr.field(typ, 0).uint8(), x.A; got != want {
		t.Errorf("got %d, want %d", got, want)
	}

	if got, want := uintptr(ptr.field(typ, 1).p), uintptr(ptr.p) + 4; got != want {
		t.Errorf("got %d, want %d", got, want)
	}
	if got, want := ptr.field(typ, 1).uint32(), x.B; got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}

func TestArray(t *testing.T) {
	x := [3]uint16{1, 2, 3}
	elemSize := 2
	ptr := ptrFromInterface(&x)
	for i := 0; i < 3; i++ {
		if got, want := uintptr(ptr.arrayIndex(elemSize, i).p), uintptr(ptr.p) + 2*uintptr(i); got != want {
			t.Errorf("got %d, want %d", got, want)
		}
		if got, want := ptr.arrayIndex(elemSize, i).uint16(), x[i]; got != want {
			t.Errorf("got %d, want %d", got, want)
		}
	}
}

func TestSlice(t *testing.T) {
	x := []uint16{1, 2, 3}
	elemSize := 2
	ptr := ptrFromInterface(&x)
	if got, want := ptr.sliceLen(), 3; got != want {
		t.Fatalf("got %d, want %d", got, want)
	}
	baseSlicePtr := ptr.sliceIndex(elemSize, 0)
	for i := 0; i < 3; i++ {
		if got, want := uintptr(ptr.sliceIndex(elemSize, i).p), uintptr(baseSlicePtr.p) + 2*uintptr(i); got != want {
			t.Errorf("got %d, want %d", got, want)
		}
		if got, want := ptr.sliceIndex(elemSize, i).uint16(), x[i]; got != want {
			t.Errorf("got %d, want %d", got, want)
		}
	}
}

func TestNilSlice(t *testing.T) {
	var x []int16
	if got, want := ptrFromInterface(&x).sliceLen(), 0; got != want {
		t.Fatalf("got %d, want %d", got, want)
	}
}

func TestByteSlice(t *testing.T) {
	var x []byte
	newVal := []byte{1, 2, 3}
	ptrFromInterface(&x).setSliceBytes(newVal)
	if !reflect.DeepEqual(x, newVal) {
		t.Errorf("got %v, want %v", x, newVal)
	}
}

func TestMetadataStructField(t *testing.T) {
	type TestStruct struct {
		_ struct{}
		A uint8
	}
	typ := reflect.TypeOf(TestStruct{})
	x := TestStruct{A:1}
	ptr := ptrFromInterface(&x)
	if got, want := uintptr(ptr.field(typ, 0).p), uintptr(ptr.p); got != want {
		t.Errorf("got %d, want %d", got, want)
	}
	if got, want := uintptr(ptr.field(typ, 1).p), uintptr(ptr.p); got != want {
		t.Errorf("got %d, want %d", got, want)
	}
	if got, want := ptr.field(typ, 1).uint8(), x.A; got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}

func TestUint64(t *testing.T) {
	var x uint64 = 5
	if got, want := ptrFromInterface(&x).uint64(), x; got != want {
		t.Errorf("got %d, want %d", got, want)
	}
	var newVal uint64 = 7
	ptrFromInterface(&x).setUint64(newVal)
	if got, want := ptrFromInterface(&x).uint64(), newVal; got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}

func TestUint32(t *testing.T) {
	var x uint32 = 5
	if got, want := ptrFromInterface(&x).uint32(), x; got != want {
		t.Errorf("got %d, want %d", got, want)
	}
	var newVal uint32 = 7
	ptrFromInterface(&x).setUint32(newVal)
	if got, want := ptrFromInterface(&x).uint32(), newVal; got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}

func TestUint16(t *testing.T) {
	var x uint16 = 5
	if got, want := ptrFromInterface(&x).uint16(), x; got != want {
		t.Errorf("got %d, want %d", got, want)
	}
	var newVal uint16 = 7
	ptrFromInterface(&x).setUint16(newVal)
	if got, want := ptrFromInterface(&x).uint16(), newVal; got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}

func TestUint8(t *testing.T) {
	var x uint8 = 5
	if got, want := ptrFromInterface(&x).uint8(), x; got != want {
		t.Errorf("got %d, want %d", got, want)
	}
	var newVal uint8 = 7
	ptrFromInterface(&x).setUint8(newVal)
	if got, want := ptrFromInterface(&x).uint8(), newVal; got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}

func TestFloat32(t *testing.T) {
	var x float32 = 5.0
	if got, want := ptrFromInterface(&x).float32(), x; got != want {
		t.Errorf("got %f, want %f", got, want)
	}
	var newVal float32 = 7.0
	ptrFromInterface(&x).setFloat32(newVal)
	if got, want := ptrFromInterface(&x).float32(), newVal; got != want {
		t.Errorf("got %f, want %f", got, want)
	}
}

func TestFloat64(t *testing.T) {
	var x float64 = 5.0
	if got, want := ptrFromInterface(&x).float64(), x; got != want {
		t.Errorf("got %f, want %f", got, want)
	}
	var newVal float64 = 7.0
	ptrFromInterface(&x).setFloat64(newVal)
	if got, want := ptrFromInterface(&x).float64(), newVal; got != want {
		t.Errorf("got %f, want %f", got, want)
	}
}

func TestBool(t *testing.T) {
	x := true
	if got, want := ptrFromInterface(&x).bool(), x; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	newVal := false
	ptrFromInterface(&x).setBool(newVal)
	if got, want := ptrFromInterface(&x).bool(), newVal; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestString(t *testing.T) {
	var x string
	if got, want := ptrFromInterface(&x).string(), x; got != want {
		t.Errorf("got %s, want %s", got, want)
	}

	x = "abc"
	if got, want := ptrFromInterface(&x).string(), x; got != want {
		t.Errorf("got %s, want %s", got, want)
	}

	var newVal string = "wxyz"
	ptrFromInterface(&x).setString(newVal)
	if got, want := ptrFromInterface(&x).string(), x; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
	if x != newVal {
		t.Errorf("got %s, want %s", x, newVal)
	}
}

func TestSetNewEmptyType(t *testing.T) {
	var x *string
	ptr := ptrFromInterface(&x)
	if !ptr.pointerIsNil() {
		t.Errorf("pointerIsNil unexpectedly false")
	}
	ptr.setNewEmptyType(reflect.TypeOf(""))
	if ptr.pointerIsNil() {
		t.Fatal("pointerIsNil unexpectedly true")
	}
	if got, want := *x, ""; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
	newVal := "abc"
	ptr.pointerDeref().setString(newVal)
	if got, want := *x, newVal; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestMakeSlice(t *testing.T) {
	var x *[]uint16
	ptr := ptrFromInterface(&x)
	if !ptr.pointerIsNil() {
		t.Errorf("pointerIsNil unexpectedly false")
	}
	newLen := 2
	newCap := 4
	ptr.setMakeSlice(reflect.TypeOf([]uint16(nil)), 2, 4)
	if ptr.pointerIsNil() {
		t.Fatalf("pointerIsNil unexpectedly true")
	}
	slicePtr := ptr.pointerDeref()
	if got, want := slicePtr.sliceLen(), newLen; got != want {
		t.Errorf("got %d, want %d", got, want)
	}
	if got, want := slicePtr.sliceIndex(2, 0).uint16(), uint16(0); got != want {
		t.Errorf("got %d, want %d", got, want)
	}
	if got, want := slicePtr.sliceIndex(2, 1).uint16(), uint16(0); got != want {
		t.Errorf("got %d, want %d", got, want)
	}
	var newUint16Val uint16 = 3
	slicePtr.sliceIndex(2, 0).setUint16(newUint16Val)
	if got, want := slicePtr.sliceIndex(2, 0).uint16(), newUint16Val; got != want {
		t.Errorf("got %d, want %d", got, want)
	}
	if got, want := len(*x), newLen; got != want {
		t.Errorf("got %d, want %d", got, want)
	}
	if got, want := cap(*x), newCap; got != want {
		t.Errorf("got %d, want %d", got, want)
	}
	if got, want := (*x)[0], newUint16Val; got != want {
		t.Errorf("got %d, want %d", got, want)
	}
	if got, want := (*x)[1], uint16(0); got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}