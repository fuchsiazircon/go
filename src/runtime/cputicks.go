// Copyright 2014 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

<<<<<<< HEAD   (e058f3 [fuchsia] lookup profile gp from sp)
//go:build !arm && !arm64 && !mips64 && !mips64le && !mips && !mipsle && !wasm && !fuchsia
// +build !arm,!arm64,!mips64,!mips64le,!mips,!mipsle,!wasm,!fuchsia
=======
//go:build !arm && !arm64 && !mips64 && !mips64le && !mips && !mipsle && !wasm
>>>>>>> BRANCH (be5915 [release-branch.go1.18] go1.18.5)

package runtime

// careful: cputicks is not guaranteed to be monotonic! In particular, we have
// noticed drift between cpus on certain os/arch combinations. See issue 8976.
func cputicks() int64
