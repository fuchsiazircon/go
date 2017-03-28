// Copyright 2016 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package net

import (
	"errors"
	"log"
	"os"
	"syscall"
	"syscall/mx"
	"syscall/mx/mxio"
	"time"
)

func mxStatus(err error) mx.Status {
	if err == nil {
		return mx.ErrOk
	}
	if status, ok := err.(mx.Error); ok {
		return status.Status
	}
	return mx.ErrInternal
}

// Network file descriptor.
type netFD struct {
	// locking/lifetime of sysfd + serialize access to Read and Write methods
	fdmu fdMutex
	hsrc *os.File
	m    mxio.MXIO

	isConnected bool

	// immutable until Close
	net          string
	laddr, raddr Addr
}

func (fd *netFD) destroy() {
	panic("TODO")
}

func sysInit() {
}

func (fd *netFD) isTCP() bool {
	return len(fd.net) >= 3 && fd.net[:3] == "tcp"
}

func (fd *netFD) Read(b []byte) (n int, err error) {
	return fd.m.Read(b)
}

func (fd *netFD) Write(b []byte) (n int, err error) {
	return fd.m.Write(b)
}

func (fd *netFD) closeRead() error {
	log.Printf("netFD.closeRead TODO")
	return errors.New("closeRead not implemented")
}

func (fd *netFD) closeWrite() error {
	log.Printf("netFD.closeWrite TODO")
	return errors.New("closeWrite not implemented")
}

func (fd *netFD) Close() error {
	return fd.hsrc.Close()
}

func (fd *netFD) dup() (*os.File, error) {
	panic("TODO")
}

func (fd *netFD) setDeadline(t time.Time) error {
	return syscall.EFUCHSIA
}

func (fd *netFD) setReadDeadline(t time.Time) error {
	return syscall.EFUCHSIA
}

func (fd *netFD) setWriteDeadline(t time.Time) error {
	return syscall.EFUCHSIA
}
