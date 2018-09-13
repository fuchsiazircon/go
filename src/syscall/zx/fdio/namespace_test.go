// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package fdio_test

import (
	"testing"

	"syscall/zx"
	"syscall/zx/fdio"
)

func TestNewNSFromMap(t *testing.T) {
	m := map[string]zx.Handle{
		"/a": 1,
		"/b": 2,
		"/a/b": 3,
		"/a/b/c": 4,
	}
	ns, err := fdio.NewNSFromMap(m)
	if err != nil {
		t.Fatalf("NewNSFromMap error: %v", err)
	}
	m2, err := ns.ExportToMap()
	if err != nil {
		t.Fatalf("ns.ExportToMap error: %v", err)
	}
	if len(m) != len(m2) {
		t.Fatalf("The length of m (%v) and the length of m2 (%v) differ", m, m2)
	}
	for k, v := range m {
		v2 := m2[k]
		if v != v2 {
			t.Fatalf("The values of m (%v) and the values of m2 (%v) differ", m, m2)
		}
	}
}
