// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Fuchsia network poller.

// +build fuchsia

package runtime

import (
	"syscall/zx"
	"unsafe"
)

var port zx.Port = zx.Port(zx.HandleInvalid)

func netpollinit() {
	var err error
	port, err = zx.NewPort(0)
	if err != nil {
		print("runtime: zx.NewPort failed: " + err.Error() + "\n")
		throw("runtime: netpollinit failed")
	}
}

func netpolldescriptor() uintptr {
	return uintptr(*port.Handle())
}

func netpollopen(fd uintptr, pd *pollDesc) int32 {
	// XXX(raggi): on Fuchsia, the "fd" paramter here is invalid - it is the
	// syscall fd number, not the handle, which is unusable here.
	// We wait for netpollarm to do any work, after which fd_fuchsia will have
	// updated polldesc's fd value to be the handle backing the fd.

	return 0
}

func netpollclose(fd uintptr) int32 {
	// no need to close, because the side effect of closing the fd will disarm the
	// port waits instead. We can't do this anyway, as we do not know what the
	// pollDesc pointer is, and as such we couldn't match the port key.
	return 0
}

func netpollarm(pd *pollDesc, mode int) {
	lock(&pd.lock)
	// TODO(raggi): handle error
	port.WaitAsync(zx.Handle(pd.fd), uint64(uintptr(unsafe.Pointer(pd))), zx.SignalObject0|zx.SignalObject1|zx.SignalObject2, zx.PortWaitAsyncOnce)
	unlock(&pd.lock)
}

func netpoll(block bool) *g {
	if zx.Handle(port) == zx.HandleInvalid {
		return nil
	}

	timeout := zx.TimensecInfinite
	if !block {
		timeout = 0
	}

retry:
	var gp guintptr
	var packet zx.Packet
	if err := port.Wait(&packet, timeout); err != nil {
		if e, ok := err.(zx.Error); ok && e.Status == zx.ErrTimedOut {
			return nil
		}
		println("runtime: port_wait failed with " + err.Error())
		throw("runtime: netpoll failed")
	}

	var mode int32

	if packet.Signal().Observed&zx.SignalObject0 != 0 {
		mode += 'r'
	}
	if packet.Signal().Observed&zx.SignalObject1 != 0 {
		mode += 'w'
	}

	if mode != 0 {
		pd := *(**pollDesc)(unsafe.Pointer(uintptr(packet.Hdr.Key)))

		// re-arm
		netpollarm(pd, 0)

		netpollready(&gp, pd, mode)
	}

	if block && gp == 0 {
		goto retry
	}

	return gp.ptr()
}
