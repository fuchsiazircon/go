// Copyright 2016 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

import (
	"syscall/zx"
	"unsafe"
)

var (
	heapHandle zx.Handle
	heapBase   uintptr
	heapSize   uintptr
	heapVMAR   zx.Handle
)

const maxHeapSize = 1 << 41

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
	if heapHandle != zx.HandleInvalid && uintptr(v) >= heapBase && uintptr(v)+n < heapBase+heapSize {
		if status := zx.Sys_vmo_op_range(zx.Handle(zx.VMARRoot), zx.VMOOpDecommit, uint64(uintptr(v))-uint64(heapBase), uint64(n), nil, 0); status != zx.ErrOk {
			println("runtime: zx.Sys_vmo_op_range failed: ", status.String())
			exit(2)
		}
	}
}

func sysUsed(v unsafe.Pointer, n uintptr) {
	// TODO(dho): Maybe implement this based on ZX_VMO_OP_COMMIT
}

//go:nosplit
func sysFree(v unsafe.Pointer, n uintptr, sysStat *uint64) {
	mSysStatDec(sysStat, n)
	if status := zx.Sys_vmar_unmap(zx.Handle(zx.VMARRoot), zx.Vaddr(v), uint64(n)); status != zx.ErrOk {
		println("runtime: zx.Sys_vmar_unmap failed: ", status.String())
	}
}

func sysMmap(ptr unsafe.Pointer, sz uintptr, flags zx.VMFlag) {
	var h zx.Handle
	if status := zx.Sys_vmo_create(uint64(sz), 0, &h); status != zx.ErrOk {
		println("runtime: zx.Sys_vmo_create failed: ", status.String())
		exit(2)
	}

	prop := []byte("go-sys-mmap")
	if status := zx.Sys_object_set_property(h, zx.PropName, unsafe.Pointer(&prop[0]), uint(len(prop))); status != zx.ErrOk {
		println("runtime: zx.Sys_object_set_property failed: ", status.String())
		exit(2)
	}

	if status := zx.Sys_vmar_map(zx.Handle(zx.VMARRoot), 0, h, 0, uint64(sz), uint32(flags), (*zx.Vaddr)(ptr)); status != zx.ErrOk {
		println("runtime: zx.Sys_vmar_map failed: ", status.String())
		exit(2)
	}

	if status := zx.Sys_handle_close(h); status != zx.ErrOk {
		println("runtime: zx.Sys_handle_close failed: ", status.String())
		exit(2)
	}
}

func sysReserve(v unsafe.Pointer, n uintptr) unsafe.Pointer {
	p := unsafe.Pointer(&v)
	if heapHandle == zx.HandleInvalid && v != nil {
		// Create a parent VMAR to prevent sysAlloc (or nil calls to sysReserve) from ever ending up near the heap.
		vmarOffset := uint64(uintptr(v)) - uint64(vmarInfo.base)
		flags := uint32(zx.VMFlagSpecific | zx.VMFlagCanMapSpecific | zx.VMFlagCanMapRead | zx.VMFlagCanMapWrite)
		if status := zx.Sys_vmar_allocate(zx.Handle(zx.VMARRoot), vmarOffset, maxHeapSize, flags, &heapVMAR, &heapBase); status != zx.ErrOk {
			println("runtime: zx.Sys_vmar_allocate failed: ", status.String())
		}
		// Create a new VMO of the requested size to map into our child VMAR, and map it at offset 0.
		if status := zx.Sys_vmo_create(uint64(n), 0, &heapHandle); status != zx.ErrOk {
			println("runtime: zx.Sys_vmo_create failed: ", status.String())
			exit(2)
		}
		prop := []byte("go-sys-heap")
		if status := zx.Sys_object_set_property(heapHandle, zx.PropName, unsafe.Pointer(&prop[0]), uint(len(prop))); status != zx.ErrOk {
			println("runtime: zx.Sys_object_set_property failed: ", status.String())
			exit(2)
		}
		if status := zx.Sys_vmar_map(zx.Handle(zx.VMARRoot), 0, heapHandle, 0, uint64(n), uint32(zx.VMFlagSpecific), (*zx.Vaddr)(p)); status != zx.ErrOk {
			println("runtime: zx.Sys_vmar_map failed: ", status.String())
			exit(2)
		}
		heapSize += n
	} else {
		if v != nil {
			if status := zx.Sys_vmo_set_size(heapHandle, uint64(heapSize)+uint64(n)); status != zx.ErrOk {
				println("runtime: zx.Sys_vmo_set_size failed: ", status.String())
				exit(2)
			}
			// Our extension will be from the start of this pointer away from the base of our heap,
			// and we are mapping n new bytes from heapSize from the VMO.
			vmarOff := uint64(uintptr(v)) - uint64(heapBase)
			if status := zx.Sys_vmar_map(zx.Handle(zx.VMARRoot), vmarOff, heapHandle, uint64(heapSize), uint64(n), uint32(zx.VMFlagSpecific), (*zx.Vaddr)(p)); status != zx.ErrOk {
				println("runtime: zx.Sys_vmar_map failed: ", status.String())
				exit(2)
			}
			heapSize += n
		} else {
			sysMmap(p, n, 0)
		}
	}

	return v
}

func sysFault(v unsafe.Pointer, n uintptr) {
	println("TODO sysFault")
}

func sysMap(v unsafe.Pointer, n uintptr, sysStat *uint64) {
	mSysStatInc(sysStat, n)

	if status := zx.Sys_vmar_protect(zx.Handle(zx.VMARRoot), zx.Vaddr(v), uint64(n), uint32(zx.VMFlagPermRead|zx.VMFlagPermWrite)); status != zx.ErrOk {
		println("runtime: zx.Sys_vmar_protect failed: ", status.String())
		exit(2)
	}
}
