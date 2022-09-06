// Copyright 2022 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !fuchsia && (unix || (js && wasm))

package time

import (
	"runtime"
	"syscall"
)

func goroot() string {
	return runtime.GOROOT()
}

// for testing: whatever interrupts a sleep
func interrupt() {
	syscall.Kill(syscall.Getpid(), syscall.SIGCHLD)
}
