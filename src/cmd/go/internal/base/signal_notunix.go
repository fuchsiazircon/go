// Copyright 2012 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

<<<<<<< HEAD   (e058f3 [fuchsia] lookup profile gp from sp)
//go:build plan9 || fuchsia || windows
// +build plan9 fuchsia windows
=======
//go:build plan9 || windows
>>>>>>> BRANCH (be5915 [release-branch.go1.18] go1.18.5)

package base

import (
	"os"
)

var signalsToIgnore = []os.Signal{os.Interrupt}

// SignalTrace is the signal to send to make a Go program
// crash with a stack trace (no such signal in this case).
var SignalTrace os.Signal = nil
