// Copyright 2016 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "go_asm.h"
#include "funcdata.h"
#include "textflag.h"

TEXT runtime·threadinit(SB),NOSPLIT,$0
	// Layout new m scheduler stack on os stack.
	// TODO: which os stack? do we need to make a new vmo?

	MOVD	m_g0(R0), g
	MOVD	R0, g_m(g)

	MOVD RSP, R7
	MOVD $(-64*1024)(R7), R0
	MOVD R0, g_stackguard0(g)
	MOVD R0, g_stackguard1(g)
	MOVD R0, (g_stack+stack_lo)(g)
	MOVD R7, (g_stack+stack_hi)(g)

	BL	runtime·mstart(SB)
	MOVD	$0, R0
	MOVD	R0, (R0)	// boom
	UNDEF

TEXT ·cgocallm0(SB),NOSPLIT,$0-20
	MOVD fn+0(FP), R1
	MOVD arg+8(FP), R0

	MOVD RSP, R19 // R19 is callee-save by C
	MOVD g, R21   // R21 is callee-save by C
	MOVD RSP, R7
	ADD  $-32, R7, R7
	AND  $~15, R7
	MOVD R7, RSP  // align stack for C
	BL   R1

	MOVD R19, RSP // restore SP
	MOVD R21, g   // restore g
	RET

TEXT runtime·profileLoop(SB),NOSPLIT,$0
	// Stash stack pointer for m.g0.stack.hi
	MOVD	RSP, R1

	// Set up and zero a dummy m, keeping stack 16-byte aligned
	MOVD	$m__size, R2
	ADD	$16, R2
	AND	$~15, R2
	SUB	R2, RSP
	MOVD	RSP, R10				// Stash m for setting m.g0 and g.m
	MOVD	R10, 0(RSP)
	MOVD	R2, 8(RSP)
	BL	runtime·memclrNoHeapPointers(SB)	// Smashes R1-R9

	// Set up G (keeping aligned) and zero
	MOVD	$g__size, R2
	ADD	$16, R2
	AND	$~15, R2
	SUB	R2, RSP
	MOVD	RSP, R3
	MOVD	R3, 0(RSP)
	MOVD	R2, 8(RSP)
	BL	runtime·memclrNoHeapPointers(SB)

	// Set g, m.g0 and g.m
	MOVD	RSP, g
	MOVD	g, m_g0(R10)
	MOVD	R10, g_m(RSP)

	// Set up stack
	MOVD	RSP, R2
	SUB	$32768, R2
	MOVD	R2, (g_stack+stack_lo)(RSP)
	ADD	$const__StackGuard, R2
	MOVD	R2, g_stackguard0(RSP)
	MOVD	R2, g_stackguard1(RSP)
	MOVD	R1, (g_stack+stack_hi)(RSP)

	BL	runtime·profileLoopImpl(SB)		// should not return
	BL	runtime·vdsoCall_zx_thread_exit(SB)	// does not return

	// crash
	MOVD	$0, R0
	MOVD	R0, (R0)
	UNDEF

// This implementation lives separately because the m/g for the profiler
// are faked, and this causes issues with runtime.exitsyscall not returning.
TEXT runtime·profiler_object_wait_one(SB),NOSPLIT,$0-28
	MOVW handle+0(FP), R0
	MOVW signals+4(FP), R1
	MOVD deadline+8(FP), R2
	MOVD observed+16(FP), R3
	BL vdso_zx_object_wait_one(SB)
	MOVW R0, ret+24(FP)
	RET
