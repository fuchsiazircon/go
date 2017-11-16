// Copyright 2016 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// TODO: move to using fd_unix for fuchsia?

package net

import (
	"errors"
	"internal/poll"
	"os"
	"runtime"
	"syscall"
	"syscall/zx"
	"syscall/zx/fdio"
	"syscall/zx/mxnet"
	"time"
)

func mxStatus(err error) zx.Status {
	if err == nil {
		return zx.ErrOk
	}
	if status, ok := err.(zx.Error); ok {
		return status.Status
	}
	return zx.ErrInternal
}

// Network file descriptor.
type netFD struct {
	pfd poll.FD

	// immutable until Close
	net         string
	family      int
	sotype      int
	isStream    bool
	isConnected bool
	laddr       Addr
	raddr       Addr
}

func newFD(handle fdio.FDIO, family, sotype int, net string) *netFD {
	netfd := &netFD{
		pfd: poll.FD{
			Sysfd: syscall.OpenFDIO(handle),
			FDIO:  handle,
		},
		family: family,
		sotype: sotype,
		net:    net,
	}
	return netfd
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
	n, err = fd.pfd.Read(b)
	runtime.KeepAlive(fd)
	return n, err
}

func (fd *netFD) Write(b []byte) (n int, err error) {
	n, err = fd.pfd.Write(b)
	runtime.KeepAlive(fd)
	return n, err
}

func (fd *netFD) readMsg(b []byte) (n, flags int, addr string, port uint16, err error) {
	// TODO: move call to pfd
	data, flags, addr, port, err := fd.pfd.FDIO.(*fdio.Socket).RecvMsg(len(b))
	runtime.KeepAlive(fd)
	n = copy(b, data)
	return n, flags, addr, port, err
}

func (fd *netFD) sendMsg(b []byte, addr string, port uint16) (n int, err error) {
	// TODO: move call to pfd
	n, err = fd.pfd.FDIO.(*fdio.Socket).SendMsg(b, addr, port)
	runtime.KeepAlive(fd)
	return n, err
}

func (fd *netFD) closeRead() error {
	return errors.New("net: closeRead not implemented on fuchsia")
}

func (fd *netFD) closeWrite() error {
	return errors.New("net: closeWrite not implemented on fuchsia")
}

func (fd *netFD) Close() error {
	return fd.pfd.Close()
}

func (fd *netFD) dup() (*os.File, error) {
	return nil, errors.New("net: dup not implemented on fuchsia")
}

func (fd *netFD) setDeadline(t time.Time) error {
	return errors.New("net: setDeadline not implemented on fuchsia")
}

func (fd *netFD) setReadDeadline(t time.Time) error {
	return errors.New("net: setReadDeadline not implemented on fuchsia")
}

func (fd *netFD) setWriteDeadline(t time.Time) error {
	return errors.New("net: setWriteDeadline not implemented on fuchsia")
}

func (fd *netFD) accept() (netfd *netFD, err error) {
	newm, err := fd.pfd.Accept()
	if err != nil {
		return nil, err
	}
	netfd = newFD(newm, fd.family, fd.sotype, fd.net)
	netfd.setAddr()
	return netfd, nil
}

func (fd *netFD) asAddr(ipAddr mxnet.Addr, port uint16, err error) sockaddr {
	if err != nil {
		return nil
	}
	ip := IP(ipAddr)
	if isZeros(ip) && port == 0 {
		return nil
	}
	switch fd.sotype {
	case syscall.SOCK_STREAM:
		return &TCPAddr{IP: ip, Port: int(port)}
	case syscall.SOCK_DGRAM:
		return &UDPAddr{IP: ip, Port: int(port)}
	}
	return nil
}

func (fd *netFD) setAddr() {
	fd.laddr = fd.asAddr(fdio.GetSockName(fd.pfd.FDIO))
	fd.raddr = fd.asAddr(fdio.GetPeerName(fd.pfd.FDIO))
	runtime.SetFinalizer(fd, (*netFD).Close)
}
