// Copyright 2022 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !windows

package safefilepath

import "runtime"

func fromFS(path string) (string, error) {
	if runtime.GOOS == "plan9" {
		if len(path) > 0 && path[0] == '#' {
<<<<<<< HEAD   (989adf Merge tag 'go1.19.5' into HEAD)
			return path, errInvalidPath
=======
			return "", errInvalidPath
>>>>>>> BRANCH (de4748 [release-branch.go1.20] go1.20)
		}
	}
	for i := range path {
		if path[i] == 0 {
			return "", errInvalidPath
		}
	}
	return path, nil
}
