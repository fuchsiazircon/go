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
<<<<<<< HEAD   (69dc6e [fidl] Write explicit ordinals for xunions)
	case "android", "nacl", "plan9", "fuchsia":
=======
	case "android", "plan9":
>>>>>>> BRANCH (a5bfd9 go/build: rename WorkingDir to Dir)
		return false, ""
	}

	return true, ""
}
