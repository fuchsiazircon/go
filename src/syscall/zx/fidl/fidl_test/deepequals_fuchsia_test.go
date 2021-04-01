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
	event, err := zx.NewEvent(0)
	if err != nil {
		t.Fatal(err)
	}
	defer event.Close()
	dupEvent, err := event.Duplicate(zx.RightSameRights)
	if err != nil {
		t.Fatal(err)
	}
	defer dupEvent.Close()
	type testCase struct {
		first  interface{}
		second interface{}
	}
	testCases := []testCase{
		{event, event},
		{*event.Handle(), *event.Handle()},
	}
	for _, testCase := range testCases {
		if err := decodedValueDeepEquals(testCase.first, testCase.second); err != nil {
			t.Errorf("equality failed on %v and %v: %s", testCase.first, testCase.second, err)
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
	restrictedEvent1, err := event1.Duplicate(zx.RightTransfer)
	if err != nil {
		t.Fatal(err)
	}
	defer restrictedEvent1.Close()
	type testCase struct {
		first  interface{}
		second interface{}
	}
	testCases := []testCase{
		{*event1.Handle(), *event2.Handle()},
		{event1, event2},
		{event1, restrictedEvent1},
	}
	for _, test := range testCases {
		if err := decodedValueDeepEquals(test.first, test.second); err == nil {
			t.Errorf("expected %v and %v to be unequal", test.first, test.second)
		}
	}
}
