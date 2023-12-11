// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

<<<<<<< HEAD   (84d157 [build] Copy over only if contents have changed)
//go:build aix || fuchsia || (js && wasm) || solaris
=======
//go:build aix || (js && wasm) || solaris || wasip1
>>>>>>> BRANCH (ed817f [release-branch.go1.21] go1.21.4)

package net

import "syscall"

func maxListenerBacklog() int {
	// TODO: Implement this
	// NOTE: Never return a number bigger than 1<<16 - 1. See issue 5030.
	return syscall.SOMAXCONN
}
