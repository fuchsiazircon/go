// Copyright 2019 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package fidl

import "syscall/zx"

// TODO(pascallouis): Delete all of this post migration, and rename all XyxNew
// methods to Xyz.

const MessageHeaderSize int = 16

func MarshalNew(message Message, data []byte, handles []zx.Handle) (int, int, error) {
	return Marshal(message, data, handles)
}

func UnmarshalNew(data []byte, handles []zx.Handle, message Message) (int, int, error) {
	return Unmarshal(data, handles, message)
}
