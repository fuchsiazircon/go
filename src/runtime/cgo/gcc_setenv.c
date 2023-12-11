// Copyright 2011 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

<<<<<<< HEAD   (84d157 [build] Copy over only if contents have changed)
// +build cgo
// +build aix darwin dragonfly freebsd fuchsia linux netbsd openbsd solaris
=======
//go:build unix
>>>>>>> BRANCH (ed817f [release-branch.go1.21] go1.21.4)

#include "libcgo.h"

#include <stdlib.h>

/* Stub for calling setenv */
void
x_cgo_setenv(char **arg)
{
	_cgo_tsan_acquire();
	setenv(arg[0], arg[1], 1);
	_cgo_tsan_release();
}

/* Stub for calling unsetenv */
void
x_cgo_unsetenv(char **arg)
{
	_cgo_tsan_acquire();
	unsetenv(arg[0]);
	_cgo_tsan_release();
}
