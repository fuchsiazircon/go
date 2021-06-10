// Copyright 2014 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

<<<<<<< HEAD   (4edc1c [zxsocket] Remove Signal...{Reset,Refused})
// +build !arm
// +build !arm64
// +build !mips64
// +build !mips64le
// +build !mips
// +build !mipsle
// +build !wasm
// +build !fuchsia
=======
//go:build !arm && !arm64 && !mips64 && !mips64le && !mips && !mipsle && !wasm
// +build !arm,!arm64,!mips64,!mips64le,!mips,!mipsle,!wasm
>>>>>>> BRANCH (dc00dc crypto/tls: let HTTP/1.1 clients connect to servers with Nex)

package runtime

// careful: cputicks is not guaranteed to be monotonic! In particular, we have
// noticed drift between cpus on certain os/arch combinations. See issue 8976.
func cputicks() int64
