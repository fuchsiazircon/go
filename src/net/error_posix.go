// Copyright 2017 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

<<<<<<< HEAD   (84d157 [build] Copy over only if contents have changed)
//go:build unix || fuchsia || (js && wasm) || windows
=======
//go:build unix || (js && wasm) || wasip1 || windows
>>>>>>> BRANCH (ed817f [release-branch.go1.21] go1.21.4)

package net

import (
	"os"
	"syscall"
)

// wrapSyscallError takes an error and a syscall name. If the error is
// a syscall.Errno, it wraps it in an os.SyscallError using the syscall name.
func wrapSyscallError(name string, err error) error {
	if _, ok := err.(syscall.Errno); ok {
		err = os.NewSyscallError(name, err)
	}
	return err
}
