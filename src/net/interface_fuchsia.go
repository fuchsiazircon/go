// Copyright 2011 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package net

import (
	"sync"
	"syscall/zx"
	"syscall/zx/fdio"
	"syscall/zx/net/stack"
)

var stackHandle struct {
	mu struct {
		sync.Mutex
		h zx.Handle
	}
}

func getStackHandle() (zx.Handle, error) {
	stackHandle.mu.Lock()
	defer stackHandle.mu.Unlock()

	if stackHandle.mu.h != zx.HandleInvalid {
		return stackHandle.mu.h, nil
	}

	local, remote, err := zx.NewChannel(0)
	if err != nil {
		return zx.Handle(0), err
	}
	if err := fdio.ServiceConnect("/svc/"+stack.StackName, zx.Handle(remote)); err != nil {
		return zx.Handle(0), err
	}
	stackHandle.mu.h = zx.Handle(local)
	return stackHandle.mu.h, nil
}

// If the ifindex is zero, interfaceTable returns mappings of all
// network interfaces. Otherwise it returns a mapping of a specific
// interface.
func interfaceTable(ifindex int) ([]Interface, error) {
	h, err := getStackHandle()
	if err != nil {
		return nil, err
	}
	client := stack.StackInterface{Channel: zx.Channel(h)}
	ifInfos, err := client.ListInterfaces()
	if err != nil {
		return nil, err
	}
	var ifs []Interface
	for _, info := range ifInfos {
		ifs = append(ifs, Interface{
			// TODO(jayzhuang): fill `Flags` when they are all available in stack.InterfaceInfo.
			Index:        int(info.Id),
			MTU:          int(info.Properties.Mtu),
			Name:         info.Properties.Name,
			HardwareAddr: info.Properties.Mac.Octets[:],
		})
	}
	return ifs, nil
}

// If the ifi is nil, interfaceAddrTable returns addresses for all
// network interfaces. Otherwise it returns addresses for a specific
// interface.
func interfaceAddrTable(ifi *Interface) ([]Addr, error) {
	return nil, nil
}

// interfaceMulticastAddrTable returns addresses for a specific
// interface.
func interfaceMulticastAddrTable(ifi *Interface) ([]Addr, error) {
	return nil, nil
}
