// Copyright 2023 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package unix

const (
	// UTIME_OMIT is used to allow os.Chtimes to not change either the access
	// time or the modification time if the zero value is passed, but Fuchsia
	// doesn't have access time, so this constant is defined here but isn't
	// used for anything.
	UTIME_OMIT = -0x1
)
