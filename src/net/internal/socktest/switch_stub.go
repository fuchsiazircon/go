// Copyright 2015 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

<<<<<<< HEAD   (e058f3 [fuchsia] lookup profile gp from sp)
//go:build fuchsia || plan9
// +build fuchsia plan9
=======
//go:build plan9
>>>>>>> BRANCH (be5915 [release-branch.go1.18] go1.18.5)

package socktest

// Sockets maps a socket descriptor to the status of socket.
type Sockets map[int]Status

func familyString(family int) string { return "<nil>" }

func typeString(sotype int) string { return "<nil>" }

func protocolString(proto int) string { return "<nil>" }
