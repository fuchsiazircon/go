// Copyright 2021 The Fuchsia Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// +build !fuchsia

package fidl_test

import "syscall/zx"

func handleEquals(h1, h2 zx.Handle) error {
	// The left and right handles may come from different sources so their
	// values cannot be compared.
	return nil
}
