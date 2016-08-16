// Copyright 2016 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package mxio

import (
	"internal/syscall/fuchsia"
)

// MXIO provides classic unix-style IO over various transports
type Mxio interface {
	Read(data []byte) (int, fuchsia.Status)
	Write(data []byte) (int, fuchsia.Status)
	Seek(offset int64, whence int) (int64, fuchsia.Status)
	Misc() fuchsia.Status
	Close() fuchsia.Status
	Open(path string, flags int32, mode uint32) (Mxio, fuchsia.Status)
	Clone() ([]fuchsia.Handle, fuchsia.Status)
	Wait(events uint32, timeout fuchsia.Time) (uint32, fuchsia.Status)
	Ioctl(op uint32, in []byte) ([]byte, fuchsia.Status)
}
