// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

<<<<<<< HEAD   (4edc1c [zxsocket] Remove Signal...{Reset,Refused})
// +build aix fuchsia js,wasm solaris
=======
//go:build aix || (js && wasm) || solaris
// +build aix js,wasm solaris
>>>>>>> BRANCH (dc00dc crypto/tls: let HTTP/1.1 clients connect to servers with Nex)

package net

import "syscall"

func maxListenerBacklog() int {
	// TODO: Implement this
	// NOTE: Never return a number bigger than 1<<16 - 1. See issue 5030.
	return syscall.SOMAXCONN
}
