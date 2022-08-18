// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

<<<<<<< HEAD   (e058f3 [fuchsia] lookup profile gp from sp)
//go:build !aix && !darwin && !freebsd && !fuchsia && !openbsd && !plan9 && !solaris
// +build !aix,!darwin,!freebsd,!fuchsia,!openbsd,!plan9,!solaris
=======
//go:build !aix && !darwin && !freebsd && !openbsd && !plan9 && !solaris
>>>>>>> BRANCH (be5915 [release-branch.go1.18] go1.18.5)

package runtime

func nanotime1() int64
