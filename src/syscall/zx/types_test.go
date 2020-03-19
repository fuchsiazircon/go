package zx_test

import (
	"syscall/zx"
	"testing"
)

func TestRightsSubtract(t *testing.T) {
	var minuend zx.Rights = 0b0011
	var subrahend zx.Rights = 0b0101
	var expectedDifference zx.Rights = 0b0010
	if minuend.Subtract(subrahend) != expectedDifference {
		t.Fatalf("unexpected rights subtraction result %d - %d = %d not %d",
			minuend, subrahend, minuend.Subtract(subrahend), expectedDifference)
	}
}

func TestSupersetSubset(t *testing.T) {
	type testCase struct {
		leftOperand      zx.Rights
		rightOperand     zx.Rights
		isStrictSubset   bool
		isSubset         bool
		isStrictSuperset bool
		isSuperset       bool
	}
	testCases := []testCase{
		{
			leftOperand:      0b0,
			rightOperand:     0b0,
			isStrictSubset:   false,
			isSubset:         true,
			isStrictSuperset: false,
			isSuperset:       true,
		},
		{
			leftOperand:      0b1,
			rightOperand:     0b1,
			isStrictSubset:   false,
			isSubset:         true,
			isStrictSuperset: false,
			isSuperset:       true,
		},
		{
			leftOperand:      0b11,
			rightOperand:     0b01,
			isStrictSubset:   false,
			isSubset:         false,
			isStrictSuperset: true,
			isSuperset:       true,
		},
		{
			leftOperand:      0b01,
			rightOperand:     0b11,
			isStrictSubset:   true,
			isSubset:         true,
			isStrictSuperset: false,
			isSuperset:       false,
		},
		{
			leftOperand:      0b10,
			rightOperand:     0b01,
			isStrictSubset:   false,
			isSubset:         false,
			isStrictSuperset: false,
			isSuperset:       false,
		},
	}
	for _, testCase := range testCases {
		if testCase.leftOperand.isStrictSubset(testCase.rightOperand) != testCase.isStrictSubset {
			t.Errorf("(%d).IsStrictSubsetOf(%d) was %v, wanted %v")
		}
		if testCase.leftOperand.isSubset(testCase.rightOperand) != testCase.isSubset {
			t.Errorf("(%d).IsSubsetOf(%d) was %v, wanted %v")
		}
		if testCase.leftOperand.isStrictSuperset(testCase.rightOperand) != testCase.isStrictSuperset {
			t.Errorf("(%d).IsStrictSupersetOf(%d) was %v, wanted %v")
		}
		if testCase.leftOperand.isSubset(testCase.rightOperand) != testCase.isSubset {
			t.Errorf("(%d).IsSupersetOf(%d) was %v, wanted %v")
		}
	}
}
