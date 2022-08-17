// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

<<<<<<< HEAD   (e058f3 [fuchsia] lookup profile gp from sp)
//go:build aix || dragonfly || freebsd || fuchsia || (js && wasm) || linux || netbsd || openbsd || solaris
// +build aix dragonfly freebsd fuchsia js,wasm linux netbsd openbsd solaris
=======
//go:build aix || dragonfly || freebsd || (js && wasm) || linux || netbsd || openbsd || solaris
>>>>>>> BRANCH (be5915 [release-branch.go1.18] go1.18.5)

package poll

import "syscall"

// Fsync wraps syscall.Fsync.
func (fd *FD) Fsync() error {
	if err := fd.incref(); err != nil {
		return err
	}
	defer fd.decref()
	return ignoringEINTR(func() error {
		return syscall.Fsync(fd.Sysfd)
	})
}
