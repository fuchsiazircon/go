// Copyright 2019 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package fidl

import "syscall/zx"

// TODO(pascallouis): Delete all of this post migration.

const MessageHeaderSize int = 16

type Payload interface{}

func MarshalHeader(header *MessageHeader, data []byte) {
	_, _, err := MarshalNew(header, data, nil)
	if err != nil {
		panic(err)
	}
}

func UnmarshalHeader(data []byte, header *MessageHeader) error {
	_, _, err := UnmarshalNew(data, nil, header)
	return err
}

func MarshalMessage(header *MessageHeader, s Payload, data []byte, handles []zx.Handle) (int, int, error) {
	return MarshalHeaderThenMessage(header, toMessage(s), data, handles)
}

func toMessage(s Payload) Message {
	var msg Message
	if s != nil {
		msg = s.(Message)
	}
	return msg
}
