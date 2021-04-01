// Copyright 2021 The Fuchsia Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// +build !fuchsia

package fidl_test

import (
	"fmt"
	"syscall/zx"
)

func handleEquals(h1, h2 zx.Handle) error {
	if h1 == zx.HandleInvalid || h2 == zx.HandleInvalid {
		// Invalid handles may have come from host-side handleReplace, which returns
		// zx.HandleInvalid because it can't handle.Replace() doesn't work on host.
		// Because of this, handles can't be compared on host if one is invalid.
		return nil
	}
	if h1 != h2 {
		return fmt.Errorf("handle value mismatch: %d vs %d", h1, h2)
	}
	return nil
}
