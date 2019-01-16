// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

<<<<<<< HEAD   (d7e4f4 Update generated code for fuchsia.io)
// +build linux,!386,!amd64,!arm,!arm64 !linux,!fuchsia
=======
// +build linux,!386,!amd64,!arm,!arm64,!ppc64,!ppc64le !linux
>>>>>>> BRANCH (4b3f04 runtime: make mTreap iterator bidirectional)

package runtime

// A dummy version of inVDSO for targets that don't use a VDSO.

func inVDSO(pc uintptr) bool {
	return false
}
