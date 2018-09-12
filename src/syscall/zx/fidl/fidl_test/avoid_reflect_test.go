// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package fidl_test

import (
	"reflect"
	"syscall/zx"
	"testing"

	. "syscall/zx/fidl"
	. "syscall/zx/fidl/bindingstest"
)

// copied from encoding_test, except we use the new marshal here
func testIdentityNew(t *testing.T, input Payload2, expectSize int, output Payload2) {
	var respb [zx.ChannelMaxMessageBytes]byte
	var resph [zx.ChannelMaxMessageHandles]zx.Handle
	nb, nh, err := MarshalNew(input, respb[:], resph[:])
	if err != nil {
		t.Fatalf("MarshalNew failed: %s", err)
	}
	if nb != expectSize {
		t.Fatalf("expected size %d but got %d: %v", expectSize, nb, respb[:nb])
	}
	if err := Unmarshal(respb[:nb], resph[:nh], output); err != nil {
		t.Fatalf("Unmarshal failed: %s", err)
	}
	if !reflect.DeepEqual(input, output) {
		t.Fatalf("expected: %v, got: %v", input, output)
	}
}

func TestExampleMarshalNoReflect(t *testing.T) {
	testIdentityNew(t, &TestAlignment1{X: -36, Y: -10, Z: 51}, 8, &TestAlignment1{})
}

func BenchmarkMarshal(b *testing.B) {
	var respb [zx.ChannelMaxMessageBytes]byte
	var resph [zx.ChannelMaxMessageHandles]zx.Handle
	message := &TestAlignment1{X: -36, Y: -10, Z: 51}
	for n := 0; n < b.N; n++ {
		if _, _, err := Marshal(message, respb[:], resph[:]); err != nil {
			b.Fail()
		}
	}
}

func BenchmarkMarshalNew(b *testing.B) {
	var respb [zx.ChannelMaxMessageBytes]byte
	var resph [zx.ChannelMaxMessageHandles]zx.Handle
	message := &TestAlignment1{X: -36, Y: -10, Z: 51}
	for n := 0; n < b.N; n++ {
		if _, _, err := MarshalNew(message, respb[:], resph[:]); err != nil {
			b.Fail()
		}
	}
}
