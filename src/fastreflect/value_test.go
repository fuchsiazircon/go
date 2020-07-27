package fastreflect_test

import (
	"testing"
	"fastreflect"
)

func TestValueOfUntypedNil(t *testing.T) {
	if got, want := fastreflect.ValueOf(nil), fastreflect.Value(nil); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestValueOfTypedNil(t *testing.T) {
	if got, want := fastreflect.ValueOf((*bool)(nil)), fastreflect.Value(nil); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestValueOfPointer(t *testing.T) {
	var x uint16
	if got, want := fastreflect.ValueOf(&x), fastreflect.Value(&x); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestValueOfNonPointer(t *testing.T) {
	var x uint16 = 10
	if got, want := fastreflect.ValueOf(x), fastreflect.Value(&x); got == want {
		t.Errorf("got %v, want %v", got, want)
	}
	if got, want := *(*uint16)(fastreflect.ValueOf(x)), x; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}
