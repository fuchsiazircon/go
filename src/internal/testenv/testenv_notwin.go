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
<<<<<<< HEAD   (8c9739 Merge tag 'go1.14' into HEAD)
	case "android", "fuchsia", "plan9":
=======
	case "android", "plan9":
>>>>>>> BRANCH (20a838 [release-branch.go1.14] go1.14)
		return false, ""
	}

	return true, ""
}
