// Copyright 2016 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package os

import (
	"runtime"
	"sync"
	"time"

	"internal/syscall/fuchsia"
	"internal/syscall/fuchsia/mxio"
)

const (
	maxMxioFd = 256
)

// Fsys represents a filesystem. Since the idea of 'file descriptors' is manufactured by handles
// existing in userspace, the mapping of fds to mxio object must be managed outside the kernel.
type Fsys struct {
	sync.Mutex
	root    mxio.MXIO
	cwd     mxio.MXIO
	cwdPath string
	fdtab   [maxMxioFd]mxio.MXIO
}

var ProcessFS *Fsys

func fsysInit(handles []fuchsia.Handle) *Fsys {
	// TODO(smklein): Implement this function
	for _ = range handles {

	}
	// TODO(smklein): Initialize root / cwd
	return nil
}

// Convert a file descriptor to an MXIO object
func (fs *Fsys) fdToIo(fd int, lock bool) (mxio.MXIO, error) {
	if fd < 0 || fd > maxMxioFd {
		return nil, fuchsia.ErrBadHandle
	}
	if lock {
		fs.Lock()
		defer fs.Unlock()
	}
	io := fs.fdtab[fd]
	if io == nil {
		return nil, fuchsia.ErrBadHandle
	}
	return io, nil
}

// Binds an MXIO to a file descriptor.
// If fd is negative, then any desciptor may be used.
// If fd is non-negative, it may replace (and close) an MXIO using that fd.
func (fs *Fsys) fdBind(io mxio.MXIO, fd int) (int, error) {
	var ioToReplace mxio.MXIO

	fs.Lock()
	if fd < 0 {
		// Negative fd; use any free fd
		for fd = range fs.fdtab {
			if fs.fdtab[fd] == nil {
				break
			}
		}
		if fd < 0 {
			// No free fd found
			fs.Unlock()
			return -1, fuchsia.ErrNoResources
		}
	} else if fd >= maxMxioFd {
		// Fd too large
		fs.Unlock()
		return -1, ErrInvalid
	} else {
		// Valid fd range; may require replacing another MXIO object
		ioToReplace = fs.fdtab[fd]
		if ioToReplace != nil && ioToReplace.Release() {
			// Wait until the filesystem is unlocked to close the MXIO object
			defer ioToReplace.Close()
		}
	}
	// At this point, fd points to an index which we can use for io
	io.Acquire()
	fs.fdtab[fd] = io
	fs.Unlock()
	return fd, nil
}

// internal open, which opens an MXIO object within the filesystem, but does not bind it to an fd
func (fs *Fsys) open(name string, flags int, mode uint32) (mxio.MXIO, error) {
	if len(name) == 0 {
		return nil, fuchsia.ErrInvalidArgs
	}
	var iodir mxio.MXIO

	fs.Lock()
	if name[0] == '/' {
		// Absolute path
		iodir = fs.root
		// Move beyond '/' character
		if len(name) == 1 {
			name = "."
		} else {
			name = name[1:]
		}
	} else { // Relative path
		iodir = fs.cwd
	}
	fs.Unlock()

	io, err := iodir.Open(name, int32(flags), mode)
	if err != nil {
		return nil, err
	}
	return io, nil
}

type File struct {
	*file
}

type file struct {
	fd      int
	name    string
	dirinfo *dirInfo // nil unless directory being read
}

func (f *File) Fd() uintptr {
	if f == nil {
		return ^(uintptr(0))
	}
	return uintptr(f.fd)
}

func (f *File) readdirnames(n int) (names []string, err error) {
	panic("TODO os.readdirnames")
}

func (f *File) readdir(n int) (fi []FileInfo, err error) {
	panic("TODO os.readdir")
}

func (f *File) read(b []byte) (n int, err error) {
	if len(b) == 0 {
		return 0, ErrInvalid
	}
	io, err := ProcessFS.fdToIo(f.fd, true)
	if err != nil {
		return 0, err
	}
	return io.Read(b)
}

func (f *File) pread(b []byte, off int64) (n int, err error) {
	if len(b) == 0 || off < 0 {
		return 0, ErrInvalid
	}
	io, err := ProcessFS.fdToIo(f.fd, true)
	if err != nil {
		return 0, err
	}
	return io.ReadAt(b, off)
}

func (f *File) write(b []byte) (n int, err error) {
	if len(b) == 0 {
		return 0, fuchsia.ErrInvalidArgs
	}
	io, err := ProcessFS.fdToIo(f.fd, true)
	if err != nil {
		return 0, err
	}
	return io.Write(b)
}

func (f *File) pwrite(b []byte, off int64) (n int, err error) {
	if len(b) == 0 || off < 0 {
		return 0, fuchsia.ErrInvalidArgs
	}
	io, err := ProcessFS.fdToIo(f.fd, true)
	if err != nil {
		return 0, err
	}
	return io.WriteAt(b, off)
}

func (f *File) seek(offset int64, whence int) (ret int64, err error) {
	if whence < 0 || 2 < whence {
		return 0, fuchsia.ErrInvalidArgs
	}
	io, err := ProcessFS.fdToIo(f.fd, true)
	if err != nil {
		return 0, err
	}
	return io.Seek(offset, whence)
}

func (f *File) Chmod(mode FileMode) error {
	panic("TODO os.Chmod")
}

func (f *File) Chown(uid, gid int) error {
	panic("TODO os.Chown")
}

func (f *File) Truncate(size int64) error {
	panic("TODO os.Truncate")
}

func (f *File) Sync() error {
	panic("TODO os.Sync")
}

func (f *File) Close() error {
	if f == nil {
		return ErrInvalid
	}
	return f.file.close()
}

func (file *file) close() error {
	ProcessFS.Lock()
	io, err := ProcessFS.fdToIo(file.fd, false)
	if err != nil {
		ProcessFS.Unlock()
		return err
	}
	ProcessFS.fdtab[file.fd] = nil
	close := io.Release()
	ProcessFS.Unlock()

	if close {
		return io.Close()
	}
	return nil
}

func (f *File) Stat() (FileInfo, error) {
	panic("TODO os.Stat")
}

func NewFile(fd uintptr, name string) *File {
	fdi := int(fd)
	if fdi < 0 {
		return nil
	}
	f := &File{&file{fd: fdi, name: name}}
	runtime.SetFinalizer(f.file, (*file).close)
	return f
}

func OpenFile(name string, flag int, perm FileMode) (*File, error) {
	io, err := ProcessFS.open(name, flag, syscallMode(perm))
	if err != nil {
		return nil, err
	}
	fd, err := ProcessFS.fdBind(io, -1)
	if err != nil {
		io.Close()
		return nil, err
	}
	return NewFile(uintptr(fd), name), nil
}

type dirInfo struct {
}

func sameFile(fs1, fs2 *fileStat) bool {
	panic("TODO os.sameFile")
}

func rename(oldname, newname string) error {
	panic("TODO os.rename")
}

func epipecheck(file *File, e error) {
	panic("TODO os.epipecheck")
}

func syscallMode(i FileMode) (o uint32) {
	o |= uint32(i.Perm())
	// TODO(smklein): Which other bits are necessary?
	return
}

func Remove(name string) error {
	panic("TODO os.Remove")
}

func Chmod(name string, mode FileMode) error {
	panic("TODO os.Chmod")
}

func Chown(name string, uid, gid int) error {
	panic("TODO os.Chown")
}

func Chtimes(name string, atime time.Time, mtime time.Time) error {
	panic("TODO os.Chtimes")
}

func Stat(name string) (FileInfo, error) {
	panic("TODO os.Stat")
}

func Readlink(name string) (string, error) {
	panic("TODO os.Readlink")
}

func TempDir() string {
	panic("TODO os.TempDir")
}

func Pipe() (r *File, w *File, err error) {
	panic("TODO os.Pipe")
}

const DevNull = "/dev/null" // TODO
