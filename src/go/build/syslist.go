// Copyright 2011 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package build

// List of past, present, and future known GOOS and GOARCH values.
// Do not remove from this list, as these are used for go/build filename matching.

<<<<<<< HEAD   (60967a [fidl][go] Add support for recursive types in go. [1/2])
const goosList = "aix android darwin dragonfly freebsd fuchsia hurd illumos js linux nacl netbsd openbsd plan9 solaris windows zos "
=======
const goosList = "aix android darwin dragonfly freebsd hurd illumos ios js linux nacl netbsd openbsd plan9 solaris windows zos "
>>>>>>> BRANCH (2ff33f api: promote next to go1.16)
const goarchList = "386 amd64 amd64p32 arm armbe arm64 arm64be ppc64 ppc64le mips mipsle mips64 mips64le mips64p32 mips64p32le ppc riscv riscv64 s390 s390x sparc sparc64 wasm "
