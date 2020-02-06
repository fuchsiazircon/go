// Copyright 2016 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build !windows

package testenv

import (
	"runtime"
)

func hasSymlink() (ok bool, reason string) {
	switch runtime.GOOS {
<<<<<<< HEAD   (9ad004 [zxwait] use an existing waitReason)
	case "android", "fuchsia", "nacl", "plan9":
=======
	case "android", "plan9":
>>>>>>> BRANCH (a06805 [release-branch.go1.14] go1.14rc1)
		return false, ""
	}

	return true, ""
}
