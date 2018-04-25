// Copyright 2016 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package fdio

import (
	"syscall/zx"
	"syscall/zx/fidl"
	"syscall/zx/io"
)

func ServiceConnect(svcpath string, h zx.Handle) error {
	// Otherwise attempt to connect through the root namespace.
	ns, err := NewNSFromMap(zx.RootNSMap)
	if err == nil {
		return ns.Connect(svcpath, h)
	}
	h.Close()
	return zx.Error{Status: zx.ErrNotFound, Text: "RemoteIO.ServiceConnect"}
}

func ServiceConnectAt(dir zx.Handle, path string, h zx.Handle) error {
	if !dir.IsValid() || !h.IsValid() {
		return zx.Error{Status: zx.ErrInvalidArgs, Text: "RemoteIO.ServiceConnectAt"}
	}
	return connect(dir, h, OpOpen, path)
}
