// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

<<<<<<< HEAD   (4edc1c [zxsocket] Remove Signal...{Reset,Refused})
// +build !aix
// +build !darwin
// +build !freebsd
// +build !openbsd
// +build !plan9
// +build !solaris
// +build !fuchsia
=======
//go:build !aix && !darwin && !freebsd && !openbsd && !plan9 && !solaris
// +build !aix,!darwin,!freebsd,!openbsd,!plan9,!solaris
>>>>>>> BRANCH (dc00dc crypto/tls: let HTTP/1.1 clients connect to servers with Nex)

package runtime

func nanotime1() int64
