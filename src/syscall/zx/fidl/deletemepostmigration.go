// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package fidl

import (
	"syscall/zx"
)

// TODO(pascallouis): Delete all of this post migration. We're reducing the
// API surface intentionally.

const MessageHeaderSize int = 16

type Payload interface{}

func MarshalMessage(header *MessageHeader, s Payload, data []byte, handles []zx.Handle) (int, int, error) {
	return marshalHeaderThenMessage(header, toMessage(s), data, handles)
}

func UnmarshalMessage(data []byte, handles []zx.Handle, header *MessageHeader, s Payload) error {
	return unmarshalHeaderThenMessage(data, handles, header, toMessage(s))
}
