// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build !plan9
// +build !solaris
// +build !windows
// +build !nacl
// +build !freebsd
// +build !darwin
<<<<<<< HEAD   (d7e4f4 Update generated code for fuchsia.io)
// +build !fuchsia
=======
// +build !aix
>>>>>>> BRANCH (4b3f04 runtime: make mTreap iterator bidirectional)

package runtime

func nanotime() int64
