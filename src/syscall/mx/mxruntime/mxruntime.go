// Copyright 2016 The Fuchsia Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package mxruntime provides access to MXIO process state.
package mxruntime

// TODO:
// When CGO_ENABLED=1, do what this code does.
// When CGO_ENABLED=0, get the startup handles from runtime.

// TODO: move process handle globals from mx into mxruntime.

import "syscall/mx"

// #include "mxio/util.h"
import "C"

type HandleType uint16

const (
	HandleUser0 HandleType = 0xFFF0
	HandleUser1 HandleType = 0xFFF1
	HandleUser2 HandleType = 0xFFF2
)

type HandleInfo struct {
	Type HandleType
	Arg  uint16
}

func GetStartupHandle(info HandleInfo) mx.Handle {
	id := uint32(info.Arg)<<16 | uint32(info.Type)
	h := C.mxio_get_startup_handle(C.uint32_t(id))
	return mx.Handle(h)
}
