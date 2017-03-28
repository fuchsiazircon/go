// Copyright 2017 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package mxnet

import (
	"log"
	"syscall/mx"
	"unsafe"
)

const MX_SOCKET_HALF_CLOSE = 1
const MX_SOCKET_READABLE = mx.SignalObject0
const MX_SOCKET_WRITABLE = mx.SignalObject1
const MX_SOCKET_PEER_CLOSED = mx.SignalObject2
const MXSIO_SIGNAL_INCOMING = mx.SignalUser0
const MXSIO_SIGNAL_CONNECTED = mx.SignalUser3
const MXSIO_SIGNAL_HALFCLOSED = mx.SignalUser4

// Addr is an IP address.
// It has either len == 4 (if it is IPv4) or len == 16 (IPv6).
type Addr string

const SockaddrLen = c_sockaddr_in6_len
const SockmsgLen = c_mxio_socket_msg_hdr_len

func EncodeSockaddr(dst []byte, addr Addr, port uint16) (int, error) {
	log.Printf("EncodeSockaddr, len(addr)=%d", len(addr))
	switch len(addr) {
	case 0, 4:
		if len(dst) < c_sockaddr_in_len {
			return 0, errString("mxnet: dst too small for c_sockaddr_in")
		}
		sockaddr := c_sockaddr_in{sin_family: AF_INET}
		sockaddr.sin_port.setPort(port)
		copy(sockaddr.sin_addr[:], addr)
		srcb := (*[unsafe.Sizeof(sockaddr)]byte)(unsafe.Pointer(&sockaddr))[:]
		return copy(dst, srcb), nil
	case 16:
		if len(dst) < c_sockaddr_in_len {
			return 0, errString("mxnet: dst too small for c_sockaddr_in6")
		}
		sockaddr := c_sockaddr_in6{sin6_family: AF_INET6}
		sockaddr.sin6_port.setPort(port)
		copy(sockaddr.sin6_addr[:], addr)
		srcb := (*[unsafe.Sizeof(sockaddr)]byte)(unsafe.Pointer(&sockaddr))[:]
		return copy(dst, srcb), nil
	default:
		return 0, errString("mxnet: bad address length")
	}
}

type errString string

func (err errString) Error() string { return string(err) }

const (
	c_sockaddr_in_len         = int(unsafe.Sizeof(c_sockaddr_in{}))
	c_sockaddr_in6_len        = int(unsafe.Sizeof(c_sockaddr_in6{}))
	c_mxio_socket_msg_hdr_len = int(unsafe.Sizeof(c_mxio_socket_msg_hdr))
)

func (v c_in_port) port() uint16 {
	return uint16(v[0])<<8 | uint16(v[1])
}

func (v *c_in_port) setPort(port uint16) {
	v[0] = uint8(port >> 8)
	v[1] = uint8(port)
}
