// Copyright 2016 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package net

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"syscall"
	"syscall/mx/mxio/rio"
)

func probeIPv4Stack() bool {
	return false
}

func probeIPv6Stack() (supportsIPv6, supportsIPv4map bool) {
	return false, false
}

// A sockaddr represents a TCP, UDP, IP or Unix network endpoint
// address that can be converted into an mxio sockaddr message.
type sockaddr interface {
	Addr

	encode() ([]byte, error)
}

func dialFuchsia(ctx context.Context, net string, laddr, raddr sockaddr) (fd *netFD, err error) {
	domain := syscall.AF_INET6
	if net[len(net)-1] == '4' {
		domain = syscall.AF_INET
	}

	sotype := syscall.SOCK_STREAM
	if len(net) >= 3 && net[:3] == "udp" {
		sotype = syscall.SOCK_DGRAM
	}
	proto := syscall.IPPROTO_IP
	path := "/dev/socket/socket/" + strconv.Itoa(domain) + "/" + strconv.Itoa(sotype) + "/" + strconv.Itoa(proto)
	fmt.Printf("net: opening path %q\n", path)
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	m := syscall.MXIOForFD(int(f.Fd()))
	if sotype == syscall.SOCK_DGRAM {
		rio.SetDgram(m)
	}

	fd = &netFD{
		hsrc:  f,
		m:     m,
		net:   net,
		laddr: laddr,
		raddr: raddr,
	}
	if laddr != nil && raddr == nil {
		// TODO: listen
		fmt.Printf("net: TODO listen\n")
		switch sotype {
		case syscall.SOCK_STREAM:
		case syscall.SOCK_DGRAM:
		}
		return nil, errors.New("net: TODO listen")
	}
	if laddr != nil {
		// TODO: bind
		fmt.Printf("net: TODO bind laddr=%v\n", laddr)
	}
	if raddr != nil {
		// Misc(op uint32, off int64, in, out []byte) (n int, err error)
		in, err := raddr.encode()
		if err != nil {
			return nil, err
		}
		if err := rio.Connect(fd.m); err != nil {
			return nil, err
		}
		fd.isConnected = true
	}
	// TODO: setAddr

	return fd, nil
}
