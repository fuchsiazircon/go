// Copyright 2019 The Fuchsia Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
//
// GENERATED FILE: Do not edit!
//
// To rebuild this file, invoke tools/fidl/gidl-conformance-suite/regen.sh.

// +build fuchsia

package fidl_test

import (
	"testing"

	"syscall/zx/fidl/conformance"
)

func TestAllSuccessCases(t *testing.T) {
	{
		var v1 conformance.Empty

		successCase{
			name:  "Empty",
			input: &v1,
			bytes: []byte{
				0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
			},
		}.check(t)
	}

	{
		var v1 conformance.Uint8Uint16Uint32Uint64
		var v2 uint8 = 1
		v1.F1 = v2
		var v3 uint16 = 515
		v1.F2 = v3
		var v4 uint32 = 67438087
		v1.F3 = v4
		var v5 uint64 = 579005069656919567
		v1.F4 = v5

		successCase{
			name:  "Uint8Uint16Uint32Uint64",
			input: &v1,
			bytes: []byte{
				0x01, 0x00, 0x03, 0x02, 0x07, 0x06, 0x05, 0x04,
				0x0f, 0x0e, 0x0d, 0x0c, 0x0b, 0x0a, 0x09, 0x08,
			},
		}.check(t)
	}
}
