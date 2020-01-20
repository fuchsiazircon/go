// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

<<<<<<< HEAD   (69dc6e [fidl] Write explicit ordinals for xunions)
// +build aix nacl js,wasm solaris fuchsia
=======
// +build aix js,wasm solaris
>>>>>>> BRANCH (a5bfd9 go/build: rename WorkingDir to Dir)

package net

import "syscall"

func maxListenerBacklog() int {
	// TODO: Implement this
	// NOTE: Never return a number bigger than 1<<16 - 1. See issue 5030.
	return syscall.SOMAXCONN
}
