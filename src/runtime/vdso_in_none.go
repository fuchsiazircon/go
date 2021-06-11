// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

<<<<<<< HEAD   (b20679 Skip TestRlimit on macOS bots)
// +build linux,!386,!amd64,!arm,!arm64,!mips64,!mips64le,!ppc64,!ppc64le !fuchsia,!linux
=======
//go:build (linux && !386 && !amd64 && !arm && !arm64 && !mips64 && !mips64le && !ppc64 && !ppc64le) || !linux
// +build linux,!386,!amd64,!arm,!arm64,!mips64,!mips64le,!ppc64,!ppc64le !linux
>>>>>>> BRANCH (dc00dc crypto/tls: let HTTP/1.1 clients connect to servers with Nex)

package runtime

// A dummy version of inVDSOPage for targets that don't use a VDSO.

func inVDSOPage(pc uintptr) bool {
	return false
}
