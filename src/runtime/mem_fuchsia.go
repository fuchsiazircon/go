// Copyright 2016 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

import (
	"syscall/mx"
	"unsafe"
)

const (
	_MX_VM_FLAG_CAN_MAP_SPECIFIC = 1 << 6
	_MX_VM_FLAG_CAN_MAP_READ     = 1 << 7
	_MX_VM_FLAG_CAN_MAP_WRITE    = 1 << 8

	_MX_VM_FLAG_PERM_READ          = 1 << 0
	_MX_VM_FLAG_PERM_WRITE         = 1 << 1
	_MX_VM_FLAG_SPECIFIC_OVERWRITE = 1 << 5
)

//go:nosplit
func sysAlloc(n uintptr, sysStat *uint64) unsafe.Pointer {
	var p unsafe.Pointer
	sysMmap(unsafe.Pointer(&p), n, 0)
	if uintptr(p) < 4096 {
		println("runtime: sysMmap failed n=", n)
		exit(2)
	}
	mSysStatInc(sysStat, n)
	return p
}

func sysUnused(v unsafe.Pointer, n uintptr) {
	// TODO: enable unmapping when sysUsed is implemented.
	//off := uintptr(v) - sysVmarBaseAddr
	//mx.Sys_vmar_unmap(sysVmar, off, uint(n))
}

func sysUsed(v unsafe.Pointer, n uintptr) {
}

//go:nosplit
func sysFree(v unsafe.Pointer, n uintptr, sysStat *uint64) {
	mSysStatDec(sysStat, n)
	println("TODO sysFree")
}

func sysMmap(ptr unsafe.Pointer, len uintptr, flags uint32) {
	vmo, err := mx.NewVMO(uint64(len), 0)
	if err != nil {
		println("runtime: mx.NewVMO failed, len=", len, " err=", err.Error())
		exit(2)
	}
	const vmarFlags = _MX_VM_FLAG_PERM_READ |
		_MX_VM_FLAG_PERM_WRITE
	status := mx.Sys_vmar_map(mx.VmarRootHandle, 0, mx.Handle(vmo), 0, uint(len), vmarFlags, (*uintptr)(ptr))
	vmo.Close()
	if status != mx.ErrOk {
		println("runtime: mx.Sys_vmar_map failed, err=", status)
		exit(2)
	}
}

var (
	sysVmar         mx.Handle
	sysVmarBaseAddr uintptr
)

func sysReserve(v unsafe.Pointer, n uintptr, reserved *bool) unsafe.Pointer {
	if sysVmar != 0 {
		println("runtime: system vmar already reserved")
		exit(2)
	}

	*reserved = true
	const flags = _MX_VM_FLAG_CAN_MAP_SPECIFIC |
		_MX_VM_FLAG_CAN_MAP_READ |
		_MX_VM_FLAG_CAN_MAP_WRITE
	status := mx.Sys_vmar_allocate(mx.VmarRootHandle, 0, uint(n), flags, &sysVmar, &sysVmarBaseAddr)
	if status != mx.ErrOk {
		println("runtime: vmar allocate failed, err=", status)
		exit(2)
	}
	return unsafe.Pointer(sysVmarBaseAddr)
}

func sysFault(v unsafe.Pointer, n uintptr) {
	println("TODO sysFault")
}

func sysMap(v unsafe.Pointer, n uintptr, reserved bool, sysStat *uint64) {
	mSysStatInc(sysStat, n)

	vmo, err := mx.NewVMO(uint64(n), 0)
	if err != nil {
		println("runtime: mx.NewVMO failed, n=", n, " err=", err.Error())
		exit(2)
	}

	var res uintptr
	off := uintptr(v) - sysVmarBaseAddr
	const flags = _MX_VM_FLAG_PERM_READ |
		_MX_VM_FLAG_PERM_WRITE |
		_MX_VM_FLAG_SPECIFIC_OVERWRITE
	status := mx.Sys_vmar_map(sysVmar, uint(off), mx.Handle(vmo), 0, uint(n), flags, &res)
	if status != mx.ErrOk {
		println("runtime: vmar map failed, off=", off, " n=", n, " err=", status)
		exit(2)
	}
	if res != uintptr(v) {
		println("runtime: vmar map resulted in an unexpected address ", res, "v=", uintptr(v))
		exit(2)
	}
	vmo.Close()
}
