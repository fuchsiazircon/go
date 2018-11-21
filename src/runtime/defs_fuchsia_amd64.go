package runtime

import (
	"runtime/internal/atomic"
	"unsafe"
)

type generalRegs struct {
	rax    uint64
	rbx    uint64
	rcx    uint64
	rdx    uint64
	rsi    uint64
	rdi    uint64
	rbp    uint64
	rsp    uint64
	r8     uint64
	r9     uint64
	r10    uint64
	r11    uint64
	r12    uint64
	r13    uint64
	r14    uint64
	r15    uint64
	rip    uint64
	rflags uint64
}

func profilem(mp *m) int32 {
	println("profilem")
	thread := uint32(atomic.Loaduintptr(&mp.thread))

	var regs generalRegs
	if status := vdsoCall_zx_thread_read_state(thread, ZX_THREAD_STATE_GENERAL_REGS, unsafe.Pointer(&regs), uint(unsafe.Sizeof(regs))); status != ZX_OK {
		return status
	}

	tls := &mp.tls[0]
	gp := *((**g)(unsafe.Pointer(tls)))

	sigprof(uintptr(regs.rip), uintptr(regs.rsp), 0, gp, mp)
	return ZX_OK
}
