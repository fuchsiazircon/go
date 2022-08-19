// Copyright 2014 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

<<<<<<< HEAD   (5ca02e Merge tag 'go1.18.5' into HEAD)
//go:build !arm && !arm64 && !mips64 && !mips64le && !mips && !mipsle && !wasm && !fuchsia
=======
//go:build !arm && !arm64 && !loong64 && !mips64 && !mips64le && !mips && !mipsle && !wasm
>>>>>>> BRANCH (434562 [release-branch.go1.19] go1.19)

package runtime

// careful: cputicks is not guaranteed to be monotonic! In particular, we have
// noticed drift between cpus on certain os/arch combinations. See issue 8976.
func cputicks() int64
