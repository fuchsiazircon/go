// Copyright 2020 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This file provides implementations of functionality involving syscalls for
// fuchsia. This is needed because the syscalls don't work in host tests and
// are faked out.

package fidl

import (
	"syscall/zx"
	"syscall/zx/zxwait"
)

var handleClose = (*zx.Handle).Close
var handleReplace = zx.Handle.Replace

var newChannel = zx.NewChannel
var channelClose = (*zx.Channel).Close
var channelReadEtc = (*zx.Channel).ReadEtc
var channelWriteEtc = (*zx.Channel).WriteEtc

var withRetry = zxwait.WithRetry
