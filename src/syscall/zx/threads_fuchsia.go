// Copyright 2022 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package zx

import (
	"unsafe"
)

var threadQueue struct {
	writer, reader Channel
}

func init_threads_channel() {
	if status := Sys_channel_create(0, threadQueue.writer.Handle(), threadQueue.reader.Handle()); status != ErrOk {
		panic("failed to create threads channel")
	}
}

func notify_new_thread(h int32) {
	var dup Handle
	if status := Sys_handle_duplicate(Handle(h), RightSameRights, &dup); status != ErrOk {
		panic("failed to duplicate thread handle")
	}
	if status := Sys_channel_write(threadQueue.writer.Handle().Load(), 0, unsafe.Pointer(nil), 0, &dup, 1); status != ErrOk {
		panic("failed to write thread to channel")
	}
}

func GetThreadsChannel() *Channel {
	return &threadQueue.reader
}
