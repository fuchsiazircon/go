// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "go_asm.h"
#include "go_tls.h"
#include "textflag.h"

TEXT runtime·profileLoop(SB),NOSPLIT,$0
	MOVQ	SP, DX	// Stash the stack pointer for m.g0.stack.hi

	// Set up and zero a dummy M
	SUBQ	$m__size, SP
	MOVQ	SP, 0(SP)
	MOVQ	$m__size, 8(SP)
	CALL	runtime·memclrNoHeapPointers(SB)	// smashes AX,BX,CX

	// Set up G and set it to m.g0
	LEAQ	m_tls(SP), CX
	MOVQ	SP, BX
	SUBQ	$g__size, SP
	MOVQ	SP, g(CX)
	MOVQ	SP, m_g0(BX)

	// Zero the G and set g.m
	MOVQ	SP, 0(SP)
	MOVQ	$g__size, 8(SP)
	CALL	runtime·memclrNoHeapPointers(SB)	// smashes AX,BX,CX
	LEAQ	g__size(SP), BX
	MOVQ	BX, g_m(SP)

	// Set up stack
	LEAQ	-32768(SP), CX
	MOVQ	CX, (g_stack+stack_lo)(SP)
	ADDQ	$const__StackGuard, CX
	MOVQ	CX, g_stackguard0(SP)
	MOVQ	CX, g_stackguard1(SP)
	MOVQ	DX, (g_stack+stack_hi)(SP)

	CALL	runtime·profileLoopImpl(SB)		// should not return
	CALL	runtime·vdsoCall_zx_thread_exit(SB)	// does not return
	MOVL	$0xf1, 0xf1				// crash
