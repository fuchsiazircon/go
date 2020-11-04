// Copyright 2020 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

/*
Input to cgo.

GOARCH=amd64 go tool cgo -cdefs defs_fuchsia.go >defs_fuchsia_amd64.h
*/

package runtime

/*
#include <time.h>

// TIME_UTC is a preprocessor macro, assign it
// to a variable so that it is accessible to Go.
int __TIME_UTC = TIME_UTC;
*/
import "C"
import "unsafe"

type Timespec C.struct_timespec

func GetUtcTime() (Timespec, int) {
	var timespec Timespec
	if C.timespec_get(unsafe.Pointer(timespec), C.__TIME_UTC) != C.__TIME_UTC {
		return Timespec{}, 1
	}
	return timespec, 0
}
