// Copyright 2016 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

import "syscall/zx"

//go:nosplit
func cputicks() int64 {
	return int64(zx.Sys_ticks_get())
}
