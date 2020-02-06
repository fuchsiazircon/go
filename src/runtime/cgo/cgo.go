// Copyright 2010 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

/*
Package cgo contains runtime support for code generated
by the cgo tool.  See the documentation for the cgo command
for details on using cgo.
*/
package cgo

/*

#cgo darwin,!arm,!arm64 LDFLAGS: -lpthread
#cgo darwin,arm LDFLAGS: -framework CoreFoundation
#cgo darwin,arm64 LDFLAGS: -framework CoreFoundation
#cgo dragonfly LDFLAGS: -lpthread
#cgo freebsd LDFLAGS: -lpthread
#cgo fuchsia LDFLAGS: -lpthread -lfdio
#cgo android LDFLAGS: -llog
#cgo !android,linux LDFLAGS: -lpthread
#cgo netbsd LDFLAGS: -lpthread
#cgo openbsd LDFLAGS: -lpthread
#cgo aix LDFLAGS: -Wl,-berok
#cgo solaris LDFLAGS: -lxnet

<<<<<<< HEAD   (9ad004 [zxwait] use an existing waitReason)
#cgo !darwin CFLAGS: -Wall -Werror
#cgo darwin CFLAGS: -Wall -Wno-unused-command-line-argument -Werror
=======
// Issue 35247.
#cgo darwin CFLAGS: -Wno-nullability-completeness

#cgo CFLAGS: -Wall -Werror
>>>>>>> BRANCH (a06805 [release-branch.go1.14] go1.14rc1)

#cgo solaris CPPFLAGS: -D_POSIX_PTHREAD_SEMANTICS

*/
import "C"

// TODO(INTK-705): Remove darwin CFLAGS hack when we figure out the cause of these failures on Mac
