// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

type generalRegs struct {
	rax     uint64
	rbx     uint64
	rcx     uint64
	rdx     uint64
	rsi     uint64
	rdi     uint64
	rbp     uint64
	rsp     uint64
	r8      uint64
	r9      uint64
	r10     uint64
	r11     uint64
	r12     uint64
	r13     uint64
	r14     uint64
	r15     uint64
	rip     uint64
	rflags  uint64
	fs_base uint64
	gs_base uint64
}

func (r *generalRegs) rPC() uintptr { return uintptr(r.rip) }
func (r *generalRegs) rSP() uintptr { return uintptr(r.rsp) }
func (r *generalRegs) rLR() uintptr { return 0 }

func (r *generalRegs) dump() {
	d := dlog()
	d.s("RIP")
	d.hex(r.rip)
	d.end()

	d = dlog()
	d.s("RSP")
	d.hex(r.rsp)
	d.end()

	d = dlog()
	d.s("RBP")
	d.hex(r.rbp)
	d.end()

	d = dlog()
	d.s("RFLAGS")
	d.hex(r.rflags)
	d.end()

	d = dlog()
	d.s("RAX")
	d.hex(r.rax)
	d.end()

	d = dlog()
	d.s("RBX")
	d.hex(r.rbx)
	d.end()

	d = dlog()
	d.s("RCX")
	d.hex(r.rcx)
	d.end()

	d = dlog()
	d.s("RDI")
	d.hex(r.rdi)
	d.end()

	d = dlog()
	d.s("RSI")
	d.hex(r.rsi)
	d.end()

	d = dlog()
	d.s("R8")
	d.hex(r.r8)
	d.end()

	d = dlog()
	d.s("R9")
	d.hex(r.r9)
	d.end()

	d = dlog()
	d.s("R10")
	d.hex(r.r10)
	d.end()

	d = dlog()
	d.s("R11")
	d.hex(r.r11)
	d.end()

	d = dlog()
	d.s("R12")
	d.hex(r.r12)
	d.end()

	d = dlog()
	d.s("R13")
	d.hex(r.r13)
	d.end()

	d = dlog()
	d.s("R14")
	d.hex(r.r14)
	d.end()

	d = dlog()
	d.s("R15")
	d.hex(r.r15)
	d.end()

}

