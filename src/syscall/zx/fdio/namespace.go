// Copyright 2017 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package fdio

import (
	"path"
	"strings"
	"syscall/zx"
)

type NS struct {
	m map[string]zx.Handle
}

func NewNS() *NS {
	return &NS{m: make(map[string]zx.Handle)}
}

func NewNSFromMap(m map[string]zx.Handle) (*NS, error) {
	if m == nil {
		return nil, zx.Error{Status: zx.ErrInvalidArgs, Text: "namespace.NewFromNSMAP"}
	}
	return &NS{m: m}, nil
}

func (ns *NS) Bind(p string, h zx.Handle) {
	ns.m[p] = h
}

func (ns *NS) Connect(p string, h zx.Handle) error {
	if p[0] != '/' {
		return zx.Error{Status: zx.ErrNotFound, Text: "namespace.Connect"}
	}
	node := p
	for {
		svcHandle := ns.m[node]
		if svcHandle.IsValid() {
			rest := strings.TrimPrefix(p, node)
			rest = strings.TrimPrefix(rest, "/")
			return ServiceConnectAt(svcHandle, rest, h)
		}
		if node == "/" {
			break
		}
		node = path.Dir(node)
	}
	return zx.Error{Status: zx.ErrNotFound, Text: "namespace.Connect"}
}

type vnode struct {
	child  *vnode
	parent *vnode
	next   *vnode
	r      zx.Handle
	name   string
}

type dir struct {
	rio RemoteIO
	vn  *nsVnode
    ns  *NS
}

func (d *dir) Read(data []byte) (int, error) {
	return 0, zx.Error{Status: zx.ErrNotSupported, Text: "fdio.dir"}
}

func (d *dir) ReadAt(data []byte, off int64) (int, error) {
	return 0, zx.Error{Status: zx.ErrNotSupported, Text: "fdio.dir"}
}

func (d *dir) Write(data []byte) (n int, err error) {
	return 0, zx.Error{Status: zx.ErrNotSupported, Text: "fdio.dir"}
}

func (d *dir) WriteAt(data []byte, off int64) (int, error) {
	return 0, zx.Error{Status: zx.ErrNotSupported, Text: "fdio.dir"}
}

func (d *dir) Seek(offset int64, whence int) (int64, error) {
	return 0, zx.Error{Status: zx.ErrNotSupported, Text: "fdio.dir"}
}

func (d *dir) Close() error {
	d.rio.h.Close()
	d.vn = nil
	d.ns = nil
	return nil
}

func (d *dir) Open(path string, flags int32, mode uint32) (FDIO, error) {
	return nil, zx.Error{Status: zx.ErrNotSupported, Text: "fdio.dir"}
}

func (d *dir) Clone() ([]zx.Handle, error) {
	h, err := zx.Handle(f.s).Duplicate(zx.RightSameRights)
	if err != nil {
		return nil, err
	}
	return []zx.Handle{h}, nil
}

func (d *dir) Ioctl(op uint32, in, out []byte) ([]zx.Handle, error) {
	return d.rio.Ioctl(op, out)
}
func (d *dir) IoctlSetHandle(op uint32, in zx.Handle) error {
	return d.rio.IoctlSetHandle(op, in)
}

func (d *dir) Misc(op uint32, off int64, in, out []byte, handles []zx.Handle) (n int, err error) {
	return 0, zx.Error{Status: zx.ErrNotSupported, Text: "fdio.dir"}
}
