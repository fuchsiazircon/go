// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package fidl

import (
	"sync"

	"syscall/zx"
)

// messageBytesPool is a pool of buffers that can fit the data part of any
// FIDL message.
var messageBytesPool = sync.Pool{
	New: func() interface{} {
		return make([]byte, zx.ChannelMaxMessageBytes)
	},
}

// messageHandlesPool is a pool of buffers that can fit the handles part of
// any FIDL message.
var messageHandlesPool = sync.Pool{
	New: func() interface{} {
		return make([]zx.Handle, zx.ChannelMaxMessageHandles)
	},
}

// MessageHeader represents a transactional message header.
type MessageHeader struct {
	_        struct{} `fidl2:"s,16,4"`
	Txid     uint32
	Reserved uint32
	Flags    uint32
	Ordinal  uint32
}

var mMessageHeader = MustCreateMarshaler(MessageHeader{})

func (msg *MessageHeader) Marshaler() Marshaler {
	return mMessageHeader
}

func marshalHeaderThenMessage(header *MessageHeader, msg Message, data []byte, handles []zx.Handle) (int, int, error) {
	if _, _, err := MarshalNew(header, data[:MessageHeaderSize], nil); err != nil {
		return 0, 0, err
	}
	if msg != nil {
		if nb, nh, err := MarshalNew(msg, data[MessageHeaderSize:], handles[:]); err != nil {
			return 0, 0, err
		} else {
			return nb + MessageHeaderSize, nh, nil
		}
	}
	return MessageHeaderSize, 0, nil
}

func unmarshalHeaderThenMessage(data []byte, handles []zx.Handle, header *MessageHeader, msg Message) error {
	if err := UnmarshalNew(data[:MessageHeaderSize], nil, header); err != nil {
		return err
	}
	if msg != nil {
		if err := UnmarshalNew(data[MessageHeaderSize:], handles, msg); err != nil {
			return err
		}
	}
	return nil
}

// TODO(pascallouis): delete post migration.
const MessageHeaderSize int = 16

// TODO(pascallouis): delete post migration.
type Payload interface{}

// TODO(pascallouis): delete post migration.
func MarshalMessage(header *MessageHeader, s Payload, data []byte, handles []zx.Handle) (int, int, error) {
	return marshalHeaderThenMessage(header, toMessage(s), data, handles)
}

// TODO(pascallouis): delete post migration.
func UnmarshalMessage(data []byte, handles []zx.Handle, header *MessageHeader, s Payload) error {
	return unmarshalHeaderThenMessage(data, handles, header, toMessage(s))
}
