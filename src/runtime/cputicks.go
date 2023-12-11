// Copyright 2014 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

<<<<<<< HEAD   (84d157 [build] Copy over only if contents have changed)
//go:build !arm && !arm64 && !loong64 && !mips64 && !mips64le && !mips && !mipsle && !wasm && !fuchsia
=======
//go:build !arm && !arm64 && !mips64 && !mips64le && !mips && !mipsle && !wasm
>>>>>>> BRANCH (ed817f [release-branch.go1.21] go1.21.4)

package runtime

// careful: cputicks is not guaranteed to be monotonic! In particular, we have
// noticed drift between cpus on certain os/arch combinations. See issue 8976.
func cputicks() int64
