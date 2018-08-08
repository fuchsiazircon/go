// Copyright 2016 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

import (
	"syscall/zx"
	"unsafe"
)

//go:nosplit
func sysAlloc(n uintptr, sysStat *uint64) unsafe.Pointer {
	var p unsafe.Pointer
	sysMmap(unsafe.Pointer(&p), n, zx.VMFlagPermRead|zx.VMFlagPermWrite)
	if uintptr(p) < 4096 {
		println("runtime: sysMmap failed n=", n)
		exit(2)
	}
	mSysStatInc(sysStat, n)
	return p
}

func sysUnused(v unsafe.Pointer, n uintptr) {
	// TODO(dho): Implement this based on ZX_VMO_OP_DECOMMIT
}

func sysUsed(v unsafe.Pointer, n uintptr) {
	// TODO(dho): Maybe implement this based on ZX_VMO_OP_COMMIT
}

//go:nosplit
func sysFree(v unsafe.Pointer, n uintptr, sysStat *uint64) {
	mSysStatDec(sysStat, n)
	err := zx.VMARRoot.Unmap(uintptr(v), uint64(n))
	if err != nil {
		println("runtime: zx.VMAR.Unmap failed")
	}
}

func sysMmap(ptr unsafe.Pointer, len uintptr, flags zx.VMFlag) {
	vmo, err := zx.NewVMO(uint64(len), 0)
	if err != nil {
		println("runtime: zx.NewVMO failed, len=", len, " err=", err.Error())
		exit(2)
	}
	vmo.Handle().SetProperty(zx.PropName, []byte("go-sys-mmap"))
	res, err := zx.VMARRoot.Map(0, vmo, 0, uint64(len), flags)
	*(*uintptr)(ptr) = res
	vmo.Close()
	if err != nil {
		println("runtime: zx.VMAR.Map failed, err=", err.Error())
		exit(2)
	}
}

func sysReserve(v unsafe.Pointer, n uintptr) unsafe.Pointer {
	p := v
	sysMmap(unsafe.Pointer(&p), n, 0)
	return p
}

func sysFault(v unsafe.Pointer, n uintptr) {
	println("TODO sysFault")
}

func sysMap(v unsafe.Pointer, n uintptr, sysStat *uint64) {
	mSysStatInc(sysStat, n)
	err := zx.VMARRoot.Protect(uintptr(v), uint64(n), zx.VMFlagPermRead|zx.VMFlagPermWrite)
	if err != nil {
		println("runtime: zx.VMAR.Protect failed")
		exit(2)
	}
}
