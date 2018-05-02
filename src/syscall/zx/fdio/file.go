// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package fdio

import (
	"syscall/zx"
	"syscall/zx/io"
)

// File is a wrapper around a FileInterface which implements FDIO.
type File struct {
	Node
	Event zx.Event
}

// FileInterface returns the underlying File FIDL interface.
func (f *File) FileInterface() (*io.FileInterface) {
	return (*io.FileInterface)(f.Node.Object.ObjectInterface)
}

// Handles returns all the underlying handles for this file,
// which is the control channel and an event.
func (f *File) Handles() []zx.Handle {
	return append(f.Node.Handles(), zx.Handle(f.Event))
}

// Clone makes a clone of the File object.
func (f *File) Clone() (FDIO, error) {
	newObj, err := cloneObject(&f.Node.Object)
	if err != nil {
		return nil, err
	}
	return &File{Node: Node{Object: Object{ObjectInterface: newObj}}}, nil
}

// Close closes all the control channel and event associated with the file
// object.
func (f *File) Close() error {
	defer f.Event.Close()
	return f.Node.Close()
}

// Read reads data from the internally held offset in the File.
func (f *File) Read(data []byte) (int, error) {
	status, out, err := f.FileInterface().Read(uint64(len(data)))
	if err != nil {
		return -1, err
	} else if status != zx.ErrOk {
		return -1, zx.Error{Status: status, Text: "io.file"}
	}
	return copy(data, out), nil
}

// ReadAt reads data at an offset in a File.
func (f *File) ReadAt(data []byte, off int64) (int, error) {
	status, out, err := f.FileInterface().ReadAt(uint64(len(data)), uint64(off))
	if err != nil {
		return -1, err
	} else if status != zx.ErrOk {
		return -1, zx.Error{Status: status, Text: "io.file"}
	}
	return copy(data, out), nil
}

// Write writes data at the internally held offset in the File.
func (f *File) Write(data []byte) (int, error) {
	status, written, err := f.FileInterface().Write(data)
	if err != nil {
		return -1, err
	} else if status != zx.ErrOk {
		return -1, zx.Error{Status: status, Text: "io.file"}
	}
	return int(written), nil
}

// WriteAt writes data at an offset in a File.
func (f *File) WriteAt(data []byte, off int64) (int, error) {
	status, written, err := f.FileInterface().WriteAt(data, uint64(off))
	if err != nil {
		return -1, err
	} else if status != zx.ErrOk {
		return -1, zx.Error{Status: status, Text: "io.file"}
	}
	return int(written), nil
}

// Seek moves the read/write head offset of the File.
func (f *File) Seek(offset int64, whence int) (int64, error) {
	status, off, err := f.FileInterface().Seek(offset, io.SeekOrigin(whence))
	if err != nil {
		return -1, err
	} else if status != zx.ErrOk {
		return -1, zx.Error{Status: status, Text: "io.file"}
	}
	return int64(off), nil
}

// Truncate truncates a File.
func (f *File) Truncate(length uint64) error {
	status, err := f.FileInterface().Truncate(length)
	if err != nil {
		return err
	} else if status != zx.ErrOk {
		return zx.Error{Status: status, Text: "io.file"}
	}
	return nil
}

