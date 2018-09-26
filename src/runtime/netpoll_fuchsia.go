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
	println("runtime: netpollinit")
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
	return 0
}

func netpollclose(fd uintptr) int32 {
	// no need to close, because the side effect of closing the fd will disarm the
	// port waits instead. We can't do this anyway, as we do not know what the
	// pollDesc pointer is, and as such we couldn't match the port key.
	return 0
}

// re-arm a wait with the set of currently desired signals
func netpollupdate(pd *pollDesc, set, clear zx.Signals) {
	if pd.closing {
		return
	}

	old := zx.Signals(pd.user)
	events := (old & ^clear) | set
	pd.user = uint32(events)

	if events != 0 {
		println("runtime: netpollupdate: arming " + string(pd.fd) + " for " + string(events))
		if err := port.WaitAsync(zx.Handle(pd.fd), uint64(uintptr(unsafe.Pointer(pd))), events|zx.SignalObject2, zx.PortWaitAsyncOnce); err != nil {
			print("runtime: netpollupdate: port wait failed: " + err.Error())
			throw("runtime: netpollupdate failed")
		}
	}
}

func netpollarm(pd *pollDesc, mode int) {
	lock(&pd.lock)
	switch mode {
	case 'r':
		netpollupdate(pd, zx.SignalObject0, 0)
	case 'w':
		netpollupdate(pd, zx.SignalObject1, 0)
	default:
		throw("runtime: bad mode")
	}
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
			println("runtime: netpoll: no work to do")
			return gp.ptr()
		}
		println("runtime: port_wait failed with " + err.Error())
		throw("runtime: netpoll failed")
	}

	pd := *(**pollDesc)(unsafe.Pointer(uintptr(packet.Hdr.Key)))

	var mode int32
	var clear zx.Signals

	if packet.Signal().Observed&(zx.SignalObject0|zx.SignalObject2) != 0 {
		mode += 'r'
		clear |= zx.SignalObject0
	}
	if packet.Signal().Observed&(zx.SignalObject1|zx.SignalObject2) != 0 {
		mode += 'w'
		clear |= zx.SignalObject1
	}
	println("runtime: netpoll: wakeup: " + string(pd.fd) + " for " + string(mode))

	lock(&pd.lock)
	netpollupdate(pd, 0, clear)
	unlock(&pd.lock)

	if mode != 0 {
		netpollready(&gp, pd, mode)
	}

	if block && gp == 0 {
		goto retry
	}
	return gp.ptr()
}
