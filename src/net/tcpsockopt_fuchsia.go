// Copyright 2019 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package net

import (
	"encoding/binary"
	"runtime"
	"syscall"
	"time"
)

func setNoDelay(fd *netFD, noDelay bool) error {
	b := make([]byte, 4)
	if noDelay {
		b[0] = 1
	}
	_, err := fd.sock.SetSockOpt(syscall.SOL_TCP, syscall.SO_KEEPALIVE, b)
	runtime.KeepAlive(fd)
	return err
}

func setKeepAlivePeriod(fd *netFD, d time.Duration) error {
	// round to nearest second
	d += (time.Second - time.Nanosecond)
	secs := uint32(d.Seconds())

	b := make([]byte, 4)
	binary.LittleEndian.PutUint32(b, secs)

	if _, err := fd.sock.SetSockOpt(syscall.SOL_TCP, syscall.TCP_KEEPINTVL, b); err != nil {
		return err
	}
	_, err := fd.sock.SetSockOpt(syscall.SOL_TCP, syscall.TCP_KEEPIDLE, b)
	runtime.KeepAlive(fd)
	return err
}
