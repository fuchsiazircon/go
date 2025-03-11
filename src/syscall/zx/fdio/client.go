// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Go's distribution tools attempt to compile everything; this file
// depends on types that don't compile in not-Fuchsia.
//go:build fuchsia

package fdio

import (
	"syscall/zx"
	"syscall/zx/fidl"
	"syscall/zx/internal/context"
	"syscall/zx/io"
)

func OpenNode(path string, flags uint64, h zx.Handle) error {
	// Attempt to open `path` in the root namespace.
	ns, err := NewNSFromMap(zx.RootNSMap)
	if err == nil {
		return ns.Open(path, flags, h)
	}
	h.Close()
	return &zx.Error{Status: zx.ErrNotFound, Text: "fdio.OpenNode"}
}

func OpenNodeAt(dir zx.Handle, path string, flags uint64, h zx.Handle) error {
	if !dir.IsValid() || !h.IsValid() {
		return &zx.Error{Status: zx.ErrInvalidArgs, Text: "fdio.OpenNodeAt"}
	}
	// Open the path on the remote using fuchsia.io/Directory.Open.
	iface := (*io.DirectoryWithCtxInterface)(&fidl.ChannelProxy{Channel: zx.Channel(dir)})
	if err := iface.Open(context.Background(), path, io.Flags(flags), io.Options{}, zx.Channel(h)); err != nil {
		h.Close()
		return err
	}
	return nil
}

func ServiceConnect(svcpath string, h zx.Handle) error {
	// Attempt to connect to `svcpath` in the root namespace.
	ns, err := NewNSFromMap(zx.RootNSMap)
	if err == nil {
		return ns.Connect(svcpath, h)
	}
	h.Close()
	return &zx.Error{Status: zx.ErrNotFound, Text: "fdio.ServiceConnect"}
}

func ServiceConnectAt(dir zx.Handle, path string, h zx.Handle) error {
	if !dir.IsValid() || !h.IsValid() {
		return &zx.Error{Status: zx.ErrInvalidArgs, Text: "fdio.ServiceConnectAt"}
	}
	// Open the path on the remote using fuchsia.io/Directory.DeprecatedOpen.
	// TODO(https://fxbug.dev/400784122): Make this call Open when we no longer have callers
	// using this function to open directories without rights.
	iface := (*io.DirectoryWithCtxInterface)(&fidl.ChannelProxy{Channel: zx.Channel(dir)})
	req := io.NodeWithCtxInterfaceRequest(fidl.InterfaceRequest{Channel: zx.Channel(h)})
	if err := iface.DeprecatedOpen(context.Background(), io.OpenFlags(0), io.ModeType(0), path, req); err != nil {
		h.Close()
		return err
	}
	return nil
}
