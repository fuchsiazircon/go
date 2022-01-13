// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

type generalRegs struct {
	r     [30]uint64
	lr    uint64
	sp    uint64
	pc    uint64
	cpsr  uint64
	tpidr uint64
}

func (r *generalRegs) rPC() uintptr { return uintptr(r.pc) }
func (r *generalRegs) rSP() uintptr { return uintptr(r.sp) }
func (r *generalRegs) rLR() uintptr { return uintptr(r.lr) }

func (r *generalRegs) dump() {
	d := dlog()
	d.s("PC")
	d.hex(r.pc)
	d.end()

	d = dlog()
	d.s("SP")
	d.hex(r.sp)
	d.end()

	d = dlog()
	d.s("LR")
	d.hex(r.lr)
	d.end()

	d = dlog()
	d.s("R0")
	d.hex(r.r[0])
	d.end()

	d = dlog()
	d.s("R1")
	d.hex(r.r[1])
	d.end()

	d = dlog()
	d.s("R2")
	d.hex(r.r[2])
	d.end()

	d = dlog()
	d.s("R3")
	d.hex(r.r[3])
	d.end()

	d = dlog()
	d.s("R4")
	d.hex(r.r[4])
	d.end()

	d = dlog()
	d.s("R5")
	d.hex(r.r[5])
	d.end()

	d = dlog()
	d.s("R6")
	d.hex(r.r[6])
	d.end()

	d = dlog()
	d.s("R7")
	d.hex(r.r[7])
	d.end()

	d = dlog()
	d.s("R8")
	d.hex(r.r[8])
	d.end()

	d = dlog()
	d.s("R9")
	d.hex(r.r[9])
	d.end()

	d = dlog()
	d.s("R10")
	d.hex(r.r[10])
	d.end()

	d = dlog()
	d.s("R11")
	d.hex(r.r[11])
	d.end()

	d = dlog()
	d.s("R12")
	d.hex(r.r[12])
	d.end()

	d = dlog()
	d.s("R13")
	d.hex(r.r[13])
	d.end()

	d = dlog()
	d.s("R14")
	d.hex(r.r[14])
	d.end()

	d = dlog()
	d.s("R15")
	d.hex(r.r[15])
	d.end()

	d = dlog()
	d.s("R16")
	d.hex(r.r[16])
	d.end()

	d = dlog()
	d.s("R17")
	d.hex(r.r[17])
	d.end()

	d = dlog()
	d.s("R18")
	d.hex(r.r[18])
	d.end()

	d = dlog()
	d.s("R19")
	d.hex(r.r[19])
	d.end()

	d = dlog()
	d.s("R20")
	d.hex(r.r[20])
	d.end()

	d = dlog()
	d.s("R21")
	d.hex(r.r[21])
	d.end()

	d = dlog()
	d.s("R22")
	d.hex(r.r[22])
	d.end()

	d = dlog()
	d.s("R23")
	d.hex(r.r[23])
	d.end()

	d = dlog()
	d.s("R24")
	d.hex(r.r[24])
	d.end()

	d = dlog()
	d.s("R25")
	d.hex(r.r[25])
	d.end()

	d = dlog()
	d.s("R26")
	d.hex(r.r[26])
	d.end()

	d = dlog()
	d.s("R27")
	d.hex(r.r[27])
	d.end()

	d = dlog()
	d.s("R28")
	d.hex(r.r[28])
	d.end()

	d = dlog()
	d.s("R29")
	d.hex(r.r[29])
	d.end()

}
