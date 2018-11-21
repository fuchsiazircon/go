package runtime

import (
	"runtime/internal/atomic"
	"unsafe"
)

type generalRegs struct {
	r    [30]uint64
	lr   uint64
	sp   uint64
	pc   uint64
	cpsr uint64
}

func profilem(mp *m) int32 {
	thread := uint32(atomic.Loaduintptr(&mp.thread))

	var regs generalRegs
	if status := vdsoCall_zx_thread_read_state(thread, ZX_THREAD_STATE_GENERAL_REGS, unsafe.Pointer(&regs), uint(unsafe.Sizeof(regs))); status != ZX_OK {
		return status
	}

	if mp.curg != nil {
		sigprof(uintptr(regs.pc), uintptr(regs.sp), uintptr(regs.lr), mp.curg, mp)
	} else {
		sigprofNonGoPC(uintptr(regs.pc))
	}
	return ZX_OK
}
