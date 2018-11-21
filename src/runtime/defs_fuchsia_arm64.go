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

func profilem(mp *m) uint32 {
	thread := atomic.Loaduintptr(&mp.thread)

	var regs generalRegs
	if status := vdsoCall_zx_thread_read_state(thread, ZX_THREAD_STATE_GENERAL_REGS, unsafe.Pointer(&regs), unsafe.Sizeof(regs)); status != ZX_OK {
		return status
	}
	sigprof(regs.pc, regs.sp, regs.lr, mp.curg, mp)
	return ZX_OK
}
