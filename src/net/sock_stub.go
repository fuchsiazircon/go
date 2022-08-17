// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

<<<<<<< HEAD   (e058f3 [fuchsia] lookup profile gp from sp)
//go:build aix || fuchsia || (js && wasm) || solaris
// +build aix fuchsia js,wasm solaris
=======
//go:build aix || (js && wasm) || solaris
>>>>>>> BRANCH (be5915 [release-branch.go1.18] go1.18.5)

package net

import "syscall"

func maxListenerBacklog() int {
	// TODO: Implement this
	// NOTE: Never return a number bigger than 1<<16 - 1. See issue 5030.
	return syscall.SOMAXCONN
}
