// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package fdio

import (
	"syscall/zx"
	"syscall/zx/fidl"
	"syscall/zx/io"
)

// DirectoryWithCtx is a wrapper around a DirectoryAdminInterface which implements FDIO.
type DirectoryWithCtx struct {
	NodeWithCtx
}

func (d *DirectoryWithCtx) getToken() (zx.Handle, error) {
	status, token, err := d.DirectoryInterface().GetToken(fidl.Background())
	if err != nil {
		return zx.HandleInvalid, err
	} else if zx.Status(status) != zx.ErrOk {
		return zx.HandleInvalid, &zx.Error{Status: zx.Status(status), Text: "io.directory.getToken"}
	}
	return token, nil
}

// DirectoryInterface returns the underlying Directory FIDL interface.
// It lies a little, in the sense that it always returns a "DirectoryAdminInterface"
// for convenience.
func (d *DirectoryWithCtx) DirectoryInterface() *io.DirectoryAdminWithCtxInterface {
	return (*io.DirectoryAdminWithCtxInterface)(d.NodeWithCtx.NodeWithCtxInterface)
}

// Close closes the DirectoryWithCtx object.
func (d *DirectoryWithCtx) Close() error {
	defer ((*fidl.ChannelProxy)(d.NodeWithCtx.NodeWithCtxInterface)).Close()
	if status, err := d.NodeWithCtx.NodeWithCtxInterface.Close(fidl.Background()); err != nil {
		return err
	} else if zx.Status(status) != zx.ErrOk {
		return &zx.Error{Status: zx.Status(status), Text: "io.directory.Close"}
	}
	return nil
}

// Open opens an FDIO at path with the given flags and mode relative to this
// DirectoryWithCtx.
func (d *DirectoryWithCtx) Open(pathname string, flags uint32, mode uint32) (FDIO, error) {
	req, obj, err := io.NewNodeWithCtxInterfaceRequest()
	if err != nil {
		return nil, err
	}
	err = d.DirectoryInterface().Open(fidl.Background(), flags|io.OpenFlagDescribe, mode, pathname, req)
	if err != nil {
		((*fidl.ChannelProxy)(obj)).Close()
		return nil, err
	}
	status, info, err := obj.ExpectOnOpen(fidl.Background())
	if err != nil {
		((*fidl.ChannelProxy)(obj)).Close()
		return nil, err
	} else if zx.Status(status) != zx.ErrOk {
		((*fidl.ChannelProxy)(obj)).Close()
		return nil, &zx.Error{Status: zx.Status(status), Text: "io.directory.Open"}
	}
	return nodeWithCtxFromInfo(info, obj)
}

func (d *DirectoryWithCtx) openParent(pathname string) (FDIO, string, error) {
	dirpath, name := pathSplit(pathname)
	parent, err := d.Open(
		pathDir(dirpath),
		io.OpenRightReadable|io.OpenFlagDirectory|io.OpenFlagPosix,
		S_IFDIR)
	if err != nil {
		return nil, "", err
	}
	return parent, name, err
}

// Link creates a link between two paths under this DirectoryWithCtx.
func (d *DirectoryWithCtx) Link(oldpath, newpath string) error {
	oldparent, oldname, err := d.openParent(oldpath)
	if err != nil {
		return err
	}
	defer oldparent.Close()
	newparent, newname, err := d.openParent(newpath)
	if err != nil {
		return err
	}
	defer newparent.Close()
	olddir, ok := oldparent.(*DirectoryWithCtx)
	if !ok {
		return &zx.Error{Status: zx.ErrNotSupported, Text: "io.directory.Link"}
	}
	newdir, ok := newparent.(*DirectoryWithCtx)
	if !ok {
		return &zx.Error{Status: zx.ErrNotSupported, Text: "io.directory.Link"}
	}
	token, err := newdir.getToken()
	if err != nil {
		return err
	}
	status, err := olddir.DirectoryInterface().Link(fidl.Background(), oldname, token, newname)
	if err != nil {
		return err
	} else if zx.Status(status) != zx.ErrOk {
		return &zx.Error{Status: zx.Status(status), Text: "io.directory.Link"}
	}
	return nil
}

// Rename renames an object at one path to another under this DirectoryWithCtx.
func (d *DirectoryWithCtx) Rename(oldpath, newpath string) error {
	oldf, oldname, err := d.openParent(oldpath)
	if err != nil {
		return err
	}
	defer oldf.Close()
	newf, newname, err := d.openParent(newpath)
	if err != nil {
		return err
	}
	defer newf.Close()
	olddir, ok := oldf.(*DirectoryWithCtx)
	if !ok {
		return &zx.Error{Status: zx.ErrNotSupported, Text: "io.directory.Rename"}
	}
	newdir, ok := newf.(*DirectoryWithCtx)
	if !ok {
		return &zx.Error{Status: zx.ErrNotSupported, Text: "io.directory.Rename"}
	}
	token, err := newdir.getToken()
	if err != nil {
		return err
	}
	status, err := olddir.DirectoryInterface().Rename(fidl.Background(), oldname, token, newname)
	if err != nil {
		return err
	} else if zx.Status(status) != zx.ErrOk {
		return &zx.Error{Status: zx.Status(status), Text: "io.directory.Rename"}
	}
	return nil
}

// Unlink unlinks an object at a pauth under this DirectoryWithCtx.
func (d *DirectoryWithCtx) Unlink(pathname string) error {
	parent, name, err := d.openParent(pathname)
	if err != nil {
		return err
	}
	defer parent.Close()
	parentdir, ok := parent.(*DirectoryWithCtx)
	if !ok {
		return &zx.Error{Status: zx.ErrNotSupported, Text: "io.directory.Unlink"}
	}
	if status, err := parentdir.DirectoryInterface().Unlink(fidl.Background(), name); err != nil {
		return err
	} else if zx.Status(status) != zx.ErrOk {
		return &zx.Error{Status: zx.Status(status), Text: "io.directory.Unlink"}
	}
	return nil
}

// ReadDirents returns up to max-worth bytes of byte-encoded dirents which represent
// objects under this DirectoryWithCtx. Repeated calls to ReadDirents continues giving back
// objects.
func (d *DirectoryWithCtx) ReadDirents(max uint64) ([]byte, error) {
	status, dirents, err := d.DirectoryInterface().ReadDirents(fidl.Background(), max)
	if err != nil {
		return nil, err
	} else if zx.Status(status) != zx.ErrOk {
		return nil, &zx.Error{Status: zx.Status(status), Text: "io.file"}
	}
	return dirents, nil
}

// Rewind resets the ReadDirents' counter.
func (d *DirectoryWithCtx) Rewind() error {
	if status, err := d.DirectoryInterface().Rewind(fidl.Background()); err != nil {
		return err
	} else if zx.Status(status) != zx.ErrOk {
		return &zx.Error{Status: zx.Status(status), Text: "io.directory.Unlink"}
	}
	return nil
}

// Directory is a wrapper around a DirectoryAdminInterface which implements FDIO.
type Directory struct {
	Node
}

func (d *Directory) getToken() (zx.Handle, error) {
	status, token, err := d.DirectoryInterface().GetToken()
	if err != nil {
		return zx.HandleInvalid, err
	} else if zx.Status(status) != zx.ErrOk {
		return zx.HandleInvalid, &zx.Error{Status: zx.Status(status), Text: "io.directory.getToken"}
	}
	return token, nil
}

// DirectoryInterface returns the underlying Directory FIDL interface.
// It lies a little, in the sense that it always returns a "DirectoryAdminInterface"
// for convenience.
func (d *Directory) DirectoryInterface() *io.DirectoryAdminInterface {
	return (*io.DirectoryAdminInterface)(d.Node.NodeInterface)
}

// Close closes the Directory object.
func (d *Directory) Close() error {
	defer ((*fidl.ChannelProxy)(d.Node.NodeInterface)).Close()
	if status, err := d.Node.NodeInterface.Close(); err != nil {
		return err
	} else if zx.Status(status) != zx.ErrOk {
		return &zx.Error{Status: zx.Status(status), Text: "io.directory.Close"}
	}
	return nil
}

// Open opens an FDIO at path with the given flags and mode relative to this
// Directory.
func (d *Directory) Open(pathname string, flags uint32, mode uint32) (FDIO, error) {
	req, obj, err := io.NewNodeInterfaceRequest()
	if err != nil {
		return nil, err
	}
	err = d.DirectoryInterface().Open(flags|io.OpenFlagDescribe, mode, pathname, req)
	if err != nil {
		((*fidl.ChannelProxy)(obj)).Close()
		return nil, err
	}
	status, info, err := obj.ExpectOnOpen()
	if err != nil {
		((*fidl.ChannelProxy)(obj)).Close()
		return nil, err
	} else if zx.Status(status) != zx.ErrOk {
		((*fidl.ChannelProxy)(obj)).Close()
		return nil, &zx.Error{Status: zx.Status(status), Text: "io.directory.Open"}
	}
	return nodeFromInfo(info, obj)
}

func (d *Directory) openParent(pathname string) (FDIO, string, error) {
	dirpath, name := pathSplit(pathname)
	parent, err := d.Open(
		pathDir(dirpath),
		io.OpenRightReadable|io.OpenFlagDirectory|io.OpenFlagPosix,
		S_IFDIR)
	if err != nil {
		return nil, "", err
	}
	return parent, name, err
}

// Link creates a link between two paths under this Directory.
func (d *Directory) Link(oldpath, newpath string) error {
	oldparent, oldname, err := d.openParent(oldpath)
	if err != nil {
		return err
	}
	defer oldparent.Close()
	newparent, newname, err := d.openParent(newpath)
	if err != nil {
		return err
	}
	defer newparent.Close()
	olddir, ok := oldparent.(*Directory)
	if !ok {
		return &zx.Error{Status: zx.ErrNotSupported, Text: "io.directory.Link"}
	}
	newdir, ok := newparent.(*Directory)
	if !ok {
		return &zx.Error{Status: zx.ErrNotSupported, Text: "io.directory.Link"}
	}
	token, err := newdir.getToken()
	if err != nil {
		return err
	}
	status, err := olddir.DirectoryInterface().Link(oldname, token, newname)
	if err != nil {
		return err
	} else if zx.Status(status) != zx.ErrOk {
		return &zx.Error{Status: zx.Status(status), Text: "io.directory.Link"}
	}
	return nil
}

// Rename renames an object at one path to another under this Directory.
func (d *Directory) Rename(oldpath, newpath string) error {
	oldf, oldname, err := d.openParent(oldpath)
	if err != nil {
		return err
	}
	defer oldf.Close()
	newf, newname, err := d.openParent(newpath)
	if err != nil {
		return err
	}
	defer newf.Close()
	olddir, ok := oldf.(*Directory)
	if !ok {
		return &zx.Error{Status: zx.ErrNotSupported, Text: "io.directory.Rename"}
	}
	newdir, ok := newf.(*Directory)
	if !ok {
		return &zx.Error{Status: zx.ErrNotSupported, Text: "io.directory.Rename"}
	}
	token, err := newdir.getToken()
	if err != nil {
		return err
	}
	status, err := olddir.DirectoryInterface().Rename(oldname, token, newname)
	if err != nil {
		return err
	} else if zx.Status(status) != zx.ErrOk {
		return &zx.Error{Status: zx.Status(status), Text: "io.directory.Rename"}
	}
	return nil
}

// Unlink unlinks an object at a pauth under this Directory.
func (d *Directory) Unlink(pathname string) error {
	parent, name, err := d.openParent(pathname)
	if err != nil {
		return err
	}
	defer parent.Close()
	parentdir, ok := parent.(*Directory)
	if !ok {
		return &zx.Error{Status: zx.ErrNotSupported, Text: "io.directory.Unlink"}
	}
	if status, err := parentdir.DirectoryInterface().Unlink(name); err != nil {
		return err
	} else if zx.Status(status) != zx.ErrOk {
		return &zx.Error{Status: zx.Status(status), Text: "io.directory.Unlink"}
	}
	return nil
}

// ReadDirents returns up to max-worth bytes of byte-encoded dirents which represent
// objects under this Directory. Repeated calls to ReadDirents continues giving back
// objects.
func (d *Directory) ReadDirents(max uint64) ([]byte, error) {
	status, dirents, err := d.DirectoryInterface().ReadDirents(max)
	if err != nil {
		return nil, err
	} else if zx.Status(status) != zx.ErrOk {
		return nil, &zx.Error{Status: zx.Status(status), Text: "io.file"}
	}
	return dirents, nil
}

// Rewind resets the ReadDirents' counter.
func (d *Directory) Rewind() error {
	if status, err := d.DirectoryInterface().Rewind(); err != nil {
		return err
	} else if zx.Status(status) != zx.ErrOk {
		return &zx.Error{Status: zx.Status(status), Text: "io.directory.Unlink"}
	}
	return nil
}
