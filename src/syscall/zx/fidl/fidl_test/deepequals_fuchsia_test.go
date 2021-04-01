// Copyright 2021 The Fuchsia Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package fidl_test

import (
	"fmt"
	"syscall/zx"
	"testing"
)

// Handle can be replaced during decode, so the handle value can't directly be compared.
// Instead fetch the kernel's koid, rights and type information and compare that.
func handleEquals(h1, h2 zx.Handle) error {
	info1, err := h1.GetInfoHandleBasic()
	if err != nil {
		return err
	}
	info2, err := h2.GetInfoHandleBasic()
	if err != nil {
		return err
	}
	if info1.Koid != info2.Koid {
		return fmt.Errorf("handle koid mismatch: %d vs %d", info1.Koid, info2.Koid)
	}
	if info1.Type != info2.Type {
		return fmt.Errorf("handle type mismatch: %d vs %d", info1.Type, info2.Type)
	}
	if info1.Rights != info2.Rights {
		return fmt.Errorf("handle rights mismatch: %d vs %d", info1.Rights, info2.Rights)
	}
	return nil
}

func TestDecodedValueDeepEqualsFuchsiaTrue(t *testing.T) {
	event1, err := zx.NewEvent(0)
	if err != nil {
		t.Fatal(err)
	}
	defer event1.Close()
	vals := []interface{}{
		event1,
		*event1.Handle(),
	}
	for _, val := range vals {
		if err := decodedValueDeepEquals(val, val); err != nil {
			t.Errorf("equality failed on %v: %s", val, err)
		}
	}
}

func TestDecodedValueDeepEqualsFuchsiaFalse(t *testing.T) {
	event1, err := zx.NewEvent(0)
	if err != nil {
		t.Fatal(err)
	}
	event2, err := zx.NewEvent(0)
	if err != nil {
		t.Fatal(err)
	}
	defer event1.Close()
	defer event2.Close()
	type testCase struct {
		first  interface{}
		second interface{}
	}
	testCases := []testCase{
		{*event1.Handle(), *event2.Handle()},
		{event1, event2},
	}
	for _, test := range testCases {
		if err := decodedValueDeepEquals(test.first, test.second); err == nil {
			t.Errorf("expected %v and %v to be unequal", test.first, test.second)
		}
	}
}
