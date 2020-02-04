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

var _ FDIO = (*DirectoryWithCtx)(nil)

// DirectoryWithCtx is a wrapper around a NodeWithCtx which implements FDIO.
type DirectoryWithCtx struct {
	NodeWithCtx
}

func (d *DirectoryWithCtx) getToken() (zx.Handle, error) {
	status, token, err := d.DirectoryInterface().GetToken(fidl.Background())
	if err := zxStatusToError(status, err, "io.directory.getToken"); err != nil {
		return zx.HandleInvalid, err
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
	status, err := d.NodeWithCtx.NodeWithCtxInterface.Close(fidl.Background())
	channelErr := ((*fidl.ChannelProxy)(d.NodeWithCtx.NodeWithCtxInterface)).Close()
	return newMultiError(zxStatusToError(status, err, "io.directory.Close"), "fidlErr", channelErr, "channelErr")
}

// Open opens an FDIO at path with the given flags and mode relative to this
// DirectoryWithCtx.
func (d *DirectoryWithCtx) Open(pathname string, flags uint32, mode uint32) (FDIO, error) {
	req, obj, err := io.NewNodeWithCtxInterfaceRequest()
	if err != nil {
		return nil, err
	}
	fdio, err := func() (FDIO, error) {
		if err := d.DirectoryInterface().Open(fidl.Background(), flags|io.OpenFlagDescribe, mode, pathname, req); err != nil {
			return nil, err
		}
		status, info, err := obj.ExpectOnOpen(fidl.Background())
		if err := zxStatusToError(status, err, "io.directory.Open"); err != nil {
			return nil, err
		}
		return nodeWithCtxFromInfo(info, obj)
	}()
	if err != nil {
		return nil, newMultiError(((*fidl.ChannelProxy)(obj)).Close(), "closeErr", err, "innerErr")
	}
	return fdio, err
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
	err = func () error {
		newparent, newname, err := d.openParent(newpath)
		if err != nil {
			return err
		}
		err = func () error {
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
			return zxStatusToError(status, err, "io.directory.Link")
		}()
		return newMultiError(newparent.Close(), "newCloseErr", err, "innerErr")
	}()
	return newMultiError(oldparent.Close(), "oldCloseErr", err, "innerErr")
}

// Rename renames an object at one path to another under this DirectoryWithCtx.
func (d *DirectoryWithCtx) Rename(oldpath, newpath string) error {
	oldf, oldname, err := d.openParent(oldpath)
	if err != nil {
		return err
	}
	err = func() error {
		newf, newname, err := d.openParent(newpath)
		if err != nil {
			return err
		}
		err = func() error {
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
			return zxStatusToError(status, err, "io.directory.Rename")
		}()
		return newMultiError(newf.Close(), "newCloseErr", err, "innerErr")
	}()
	return newMultiError(oldf.Close(), "oldCloseErr", err, "innerErr")
}

// Unlink unlinks an object at a pauth under this DirectoryWithCtx.
func (d *DirectoryWithCtx) Unlink(pathname string) error {
	parent, name, err := d.openParent(pathname)
	if err != nil {
		return err
	}
	err = func () error {
		parentdir, ok := parent.(*DirectoryWithCtx)
		if !ok {
			return &zx.Error{Status: zx.ErrNotSupported, Text: "io.directory.Unlink"}
		}
		status, err := parentdir.DirectoryInterface().Unlink(fidl.Background(), name)
		return zxStatusToError(status, err, "io.directory.Unlink")
	}()
	return newMultiError(parent.Close(), "closeErr", err, "innerErr")
}

// ReadDirents returns up to max-worth bytes of byte-encoded dirents which represent
// objects under this DirectoryWithCtx. Repeated calls to ReadDirents continues giving back
// objects.
func (d *DirectoryWithCtx) ReadDirents(max uint64) ([]byte, error) {
	status, dirents, err := d.DirectoryInterface().ReadDirents(fidl.Background(), max)
	if err := zxStatusToError(status, err, "io.file.ReadDirents"); err != nil {
		return nil, err
	}
	return dirents, nil
}

// Rewind resets the ReadDirents' counter.
func (d *DirectoryWithCtx) Rewind() error {
	status, err := d.DirectoryInterface().Rewind(fidl.Background())
	return zxStatusToError(status, err, "io.directory.Rewind")
}
