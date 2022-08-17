// Copyright 2017 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Declarations for operating systems implementing time.now
// indirectly, in terms of walltime and nanotime assembly.

<<<<<<< HEAD   (e058f3 [fuchsia] lookup profile gp from sp)
//go:build !faketime && !fuchsia && !windows && !(linux && amd64)
// +build !faketime
// +build !fuchsia
// +build !windows
// +build !linux !amd64
=======
//go:build !faketime && !windows && !(linux && amd64)
>>>>>>> BRANCH (be5915 [release-branch.go1.18] go1.18.5)

package runtime

import _ "unsafe" // for go:linkname

//go:linkname time_now time.now
func time_now() (sec int64, nsec int32, mono int64) {
	sec, nsec = walltime()
	return sec, nsec, nanotime()
}
