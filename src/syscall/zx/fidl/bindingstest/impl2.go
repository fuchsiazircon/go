// Copyright 2018 The Fuchsia Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// +build fuchsia

package bindingstest

import (
	_bindings "syscall/zx/fidl"
)

// func (_ *TestAlignment1) Kind() _bindings.Kind {
// 	return _bindings.Kind(3) // total hack
// }
//
// func (_ *TestAlignment1) Int() int64 {
// 	panic("struct")
// }
//
// func (_ *TestAlignment1) Uint() uint64 {
// 	panic("struct")
// }

func (msg *TestAlignment1) Fields() []_bindings.Payload2 {
	return []_bindings.Payload2{
		_bindings.Int8(msg.X),
		_bindings.Int8(msg.Y),
		_bindings.Uint32(msg.Z),
	}
}
