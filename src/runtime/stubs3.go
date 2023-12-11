// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

<<<<<<< HEAD   (171737 [go] Make netstack team owners)
//go:build !aix && !darwin && !freebsd && !fuchsia && !openbsd && !plan9 && !solaris
=======
//go:build !aix && !darwin && !freebsd && !openbsd && !plan9 && !solaris && !wasip1
>>>>>>> BRANCH (ed817f [release-branch.go1.21] go1.21.4)

package runtime

//go:wasmimport gojs runtime.nanotime1
func nanotime1() int64
