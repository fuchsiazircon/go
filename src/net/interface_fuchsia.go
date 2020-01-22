// Copyright 2020 The Go Authors. All rights reserved.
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

func stackClient() (stack.StackInterface, error) {
	stackHandle.mu.Lock()
	defer stackHandle.mu.Unlock()

	if stackHandle.mu.h != zx.HandleInvalid {
		return stack.StackInterface{Channel: zx.Channel(stackHandle.mu.h)}, nil
	}

	local, remote, err := zx.NewChannel(0)
	if err != nil {
		return stack.StackInterface{}, err
	}
	if err := fdio.ServiceConnect("/svc/"+stack.StackName, zx.Handle(remote)); err != nil {
		return stack.StackInterface{}, err
	}
	stackHandle.mu.h = zx.Handle(local)
	return stack.StackInterface{Channel: zx.Channel(stackHandle.mu.h)}, nil
}

// If the ifindex is zero, interfaceTable returns mappings of all
// network interfaces. Otherwise it returns a mapping of a specific interface.
func interfaceTable(ifindex int) ([]Interface, error) {
	c, err := stackClient()
	if err != nil {
		return nil, err
	}
	ifInfos, err := c.ListInterfaces()
	if err != nil {
		return nil, err
	}
	ifs := make([]Interface, len(ifInfos))
	for i, info := range ifInfos {
		ifs[i] = Interface{
			// TODO(jayzhuang): fill `Flags` when they are all available in stack.InterfaceInfo.
			Index:        int(info.Id),
			MTU:          int(info.Properties.Mtu),
			Name:         info.Properties.Name,
			HardwareAddr: info.Properties.Mac.Octets[:],
		}
	}
	return ifs, nil
}

// If the ifi is nil, interfaceAddrTable returns addresses for all
// network interfaces. Otherwise it returns addresses for a specific interface.
// TODO(44532): implement
func interfaceAddrTable(ifi *Interface) ([]Addr, error) {
	return nil, nil
}

// interfaceMulticastAddrTable returns addresses for a specific interface.
// TODO(44532): implement
func interfaceMulticastAddrTable(ifi *Interface) ([]Addr, error) {
	return nil, nil
}
