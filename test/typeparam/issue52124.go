// compile

// Copyright 2022 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package p

type Any any
<<<<<<< HEAD   (84d157 [build] Copy over only if contents have changed)

type I interface{ Any | int }
=======
type IntOrBool interface{ int | bool }

type I interface{ Any | IntOrBool }
>>>>>>> BRANCH (ed817f [release-branch.go1.21] go1.21.4)

var (
	X I = 42
	Y I = "xxx"
	Z I = true
)

type A interface{ *B | int }
type B interface{ A | any }
