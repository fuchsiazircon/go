// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

<<<<<<< HEAD   (9ad004 [zxwait] use an existing waitReason)
// +build linux,!386,!amd64,!arm,!arm64,!ppc64,!ppc64le !fuchsia,!linux
=======
// +build linux,!386,!amd64,!arm,!arm64,!mips64,!mips64le,!ppc64,!ppc64le !linux
>>>>>>> BRANCH (a06805 [release-branch.go1.14] go1.14rc1)

package runtime

// A dummy version of inVDSOPage for targets that don't use a VDSO.

func inVDSOPage(pc uintptr) bool {
	return false
}
