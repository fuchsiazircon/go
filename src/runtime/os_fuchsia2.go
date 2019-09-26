// Copyright 2019 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//+build fuchsia

package runtime

import "unsafe"

//go:linkname cputicks syscall/zx.Sys_ticks_get
func cputicks() int64

//go:linkname sys_cprng_draw syscall/zx.Sys_cprng_draw
//go:noescape
func sys_cprng_draw(buffer unsafe.Pointer, size uint)

//go:linkname sys_system_get_num_cpus syscall/zx.Sys_system_get_num_cpus
func sys_system_get_num_cpus() uint32

//go:linkname sys_deadline_after syscall/zx.Sys_deadline_after
func sys_deadline_after(ns int64) int64

//go:linkname sys_futex_wait syscall/zx.Sys_futex_wait
//go:noescape
func sys_futex_wait(v *int32, cv int32, newOwner uint32, deadline int64) int32

//go:linkname sys_futex_wake syscall/zx.Sys_futex_wake
//go:noescape
func sys_futex_wake(v *int32, count uint32) int32

//go:linkname sys_thread_create syscall/zx.Sys_thread_create
//go:noescape
func sys_thread_create(p uint32, name *byte, nlen uint, opts int, out *uint32) int32

//go:linkname sys_thread_start syscall/zx.Sys_thread_start
//go:noescape
func sys_thread_start(h uint32, pc unsafe.Pointer, stk unsafe.Pointer, mp uintptr, arg2 uintptr) int32

//go:linkname sys_clock_get_monotonic syscall/zx.Sys_clock_get_monotonic
func sys_clock_get_monotonic() int64

//go:linkname sys_clock_get syscall/zx.Sys_clock_get
//go:noescape
func sys_clock_get(clock_id uint32, out *int64) int32

//go:linkname sys_debuglog_create syscall/zx.Sys_debuglog_create
//go:noescape
func sys_debuglog_create(resource uint32, options uint32, out *uint32) int32

//go:linkname sys_debuglog_write syscall/zx.Sys_debuglog_write
func sys_debuglog_write(h uint32, options uint32, buffer unsafe.Pointer, buffer_size uint) int32

//go:linkname sys_nanosleep syscall/zx.Sys_nanosleep
func sys_nanosleep(deadline int64) int32

//go:linkname sys_process_exit syscall/zx.Sys_process_exit
func sys_process_exit(retcode int64)

//go:linkname sys_timer_create syscall/zx.Sys_timer_create
//go:noescape
func sys_timer_create(options uint32, clock_id uint32, out unsafe.Pointer) int32

//go:linkname sys_timer_set syscall/zx.Sys_timer_set
func sys_timer_set(h uint32, deadline int64, slack int64) int32

//go:linkname sys_timer_cancel syscall/zx.Sys_timer_cancel
func sys_timer_cancel(h uint32) int32

//go:linkname sys_object_get_info syscall/zx.Sys_object_get_info
//go:noescape
func sys_object_get_info(h uint32, topic uint32, buffer unsafe.Pointer, buffer_size uint, actual unsafe.Pointer, avail unsafe.Pointer) int32

//go:linkname sys_thread_read_state syscall/zx.Sys_thread_read_state
//go:noescape
func sys_thread_read_state(h uint32, kind uint32, buffer unsafe.Pointer, buffer_size uint) int32

//go:linkname sys_task_suspend_token syscall/zx.Sys_task_suspend_token
//go:noescape
func sys_task_suspend_token(h uint32, token unsafe.Pointer) int32

//go:linkname zx_set_stdio_handle syscall/zx.set_stdio_handle
func zx_set_stdio_handle(n int, h uint32, t uint32)

//go:linkname zx_set_proc_handle syscall/zx.set_proc_handle
func zx_set_proc_handle(h uint32)

//go:linkname zx_set_vmar_root syscall/zx.set_vmar_root
func zx_set_vmar_root(h uint32)

//go:linkname zx_set_namespace syscall/zx.set_namespace
func zx_set_namespace(m map[string]uint32)
