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

// Directory is a wrapper around a DirectoryInterface which implements FDIO.
type Directory struct {
	Node
	token zx.Handle
}

func (d *Directory) getToken() (zx.Handle, error) {
	if d.token == zx.HandleInvalid {
		status, token, err := d.DirectoryInterface().GetToken()
		if err != nil {
			return zx.HandleInvalid, err
		} else if status != zx.ErrOk {
			return zx.HandleInvalid, zx.Error{Status: status, Text: "io.directory"}
		}
		d.token = token
	}
	return d.token, nil
}

// DirectoryInterface returns the underlying Directory FIDL interface.
func (d *Directory) DirectoryInterface() (*io.DirectoryInterface) {
	return (*io.DirectoryInterface)(d.Node.Object.ObjectInterface)
}

// Clone makes a clone of the Directory object.
func (d *Directory) Clone() (FDIO, error) {
	newObj, err := cloneObject(&d.Node.Object)
	if err != nil {
		return nil, err
	}
	return &Directory{Node: Node{Object: Object{ObjectInterface: newObj}}}, nil
}

// Close closes the Directory object.
func (d *Directory) Close() error {
	defer d.token.Close()
	defer ((*fidl.Proxy)(d.Node.Object.ObjectInterface)).Close()
	if status, err := d.Node.Object.ObjectInterface.Close(); err != nil {
		return err
	} else if status != zx.ErrOk {
		return zx.Error{Status: status, Text: "io.directory"}
	}
	return nil
}

// Open opens an FDIO at path with the given flags and mode relative to this
// Directory.
func (d *Directory) Open(path string, flags uint32, mode uint32) (FDIO, error) {
	req, obj, err := io.NewObjectInterfaceRequest()
	if err != nil {
		return nil, err
	}
	err = d.DirectoryInterface().Open(flags|io.KOpenFlagDescribe, mode, path, req)
	if err != nil {
		return nil, err
	}
	status, info, err := obj.ExpectOnOpen()
	if err != nil {
		return nil, err
	} else if status != zx.ErrOk {
		return nil, zx.Error{Status: status, Text: "io.directory"}
	}
	var result FDIO
	switch info.ObjectInfoTag {
	case io.ObjectInfoService:
		// TODO(mknyszek): Figure out the correct type to return here.
		result = &Object{ObjectInterface: obj}
	case io.ObjectInfoFile:
		result = &File{
			Node: Node{Object: Object{ObjectInterface: obj}},
			Event: info.File.Event,
		}
	case io.ObjectInfoDevice:
		result = &File{
			Node: Node{Object: Object{ObjectInterface: obj}},
			Event: info.Device.Event,
		}
	case io.ObjectInfoDirectory:
		result = &Directory{Node: Node{Object: Object{ObjectInterface: obj}}}
	case io.ObjectInfoPipe:
		result = NewPipe(info.Pipe.Socket)
	case io.ObjectInfoVmofile:
		result, err = NewVMOFile(
			info.Vmofile.Vmo,
			info.Vmofile.Offset,
			info.Vmofile.Length,
		)
		if err != nil {
			return nil, err
		}
	default:
		panic("unexpected object info tag")
	}
	return result, nil
}

// Link creates a link between two paths under this Directory.
func (d *Directory) Link(oldpath, newpath string) error {
	token, err := d.getToken()
	if err != nil {
		return err
	}
	status, err := d.DirectoryInterface().Link(oldpath, token, newpath)
	if err != nil {
		return err
	} else if status != zx.ErrOk {
		return zx.Error{Status: status, Text: "io.directory"}
	}
	return nil
}

// Rename renames an object at one path to another under this Directory.
func (d *Directory) Rename(oldpath, newpath string) error {
	token, err := d.getToken()
	if err != nil {
		return err
	}
	status, err := d.DirectoryInterface().Rename(oldpath, token, newpath)
	if err != nil {
		return err
	} else if status != zx.ErrOk {
		return zx.Error{Status: status, Text: "io.directory"}
	}
	return nil
}

// Unlink unlinks an object at a pauth under this Directory.
func (d *Directory) Unlink(path string) error {
	if status, err := d.DirectoryInterface().Unlink(path); err != nil {
		return err
	} else if status != zx.ErrOk {
		return zx.Error{Status: status, Text: "io.directory"}
	}
	return nil
}

// ReadDirents returns up to max byte-encoded dirents which represent objects
// under this Directory. Repeated calls to ReadDirents continues giving back objects.
func (d *Directory) ReadDirents(max uint64) ([]byte, error) {
	status, dirents, err := d.DirectoryInterface().ReadDirents(max)
	if err != nil {
		return nil, err
	} else if status != zx.ErrOk {
		return nil, zx.Error{Status: status, Text: "io.file"}
	}
	return dirents, nil
}

// Rewind resets the ReadDirents' counter.
func (d *Directory) Rewind() error {
	if status, err := d.DirectoryInterface().Rewind(); err != nil {
		return err
	} else if status != zx.ErrOk {
		return zx.Error{Status: status, Text: "io.directory"}
	}
	return nil
}
