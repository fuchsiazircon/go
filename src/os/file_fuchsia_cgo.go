// Copyright 2017 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package os

// #cgo fuchsia LDFLAGS: -lmxio
// #include <magenta/types.h>
// #include <magenta/syscalls.h>
// #include <stdlib.h>
// #include <mxio/util.h>
import "C"
import (
	"syscall/mx"
	"syscall/mx/mxio"
	"syscall/mx/mxio/pipe"
	"syscall/mx/mxio/rio"
)

func transferMXIOFromCFD(fd int) mxio.MXIO {
	handlesC := make([]C.mx_handle_t, mxio.MaxHandles)
	typesC := make([]C.uint32_t, mxio.MaxHandles)
	status := C.mxio_transfer_fd(C.int(fd), 0, (*C.mx_handle_t)(&handlesC[0]), (*C.uint32_t)(&typesC[0]))
	if status <= 0 || mxio.MaxHandles < status {
		return nil
	}
	handles := make([]mx.Handle, int(status))
	for i := 0; i < int(status); i++ {
		handles[i] = mx.Handle(handlesC[i])
	}
	switch typesC[0] {
	case mxio.HandleTypeRemote:
		m, _ := rio.New(handles)
		return m
	case mxio.HandleTypePipe:
		m, _ := pipe.New(handles)
		return m
	default:
		return nil
	}
}
