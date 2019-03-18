// Copyright 2019 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package fidl

import "syscall/zx"

// TODO(pascallouis): Delete all of this post migration.

const MessageHeaderSize int = 16

type Payload interface{}

func MarshalMessage(header *MessageHeader, s Payload, data []byte, handles []zx.Handle) (int, int, error) {
	MarshalHeader(header, data[:MessageHeaderSize])
	if s == nil {
		return MessageHeaderSize, 0, nil
	}
	nb, nh, err := Marshal(s, data[MessageHeaderSize:], handles[:])
	return nb + MessageHeaderSize, nh, err
}

func UnmarshalMessage(data []byte, handles []zx.Handle, header *MessageHeader, s Payload) error {
	if err := UnmarshalHeader(data[:MessageHeaderSize], header); err != nil {
		return err
	}
	if s == nil {
		return nil
	}
	return Unmarshal(data[MessageHeaderSize:], handles[:], s)
}

func MarshalHeader(header *MessageHeader, data []byte) {
	if _, _, err := MarshalNew(header, data, nil); err != nil {
		panic(err)
	}
}

func UnmarshalHeader(data []byte, m *MessageHeader) error {
	_, _, err := UnmarshalNew(data, nil, m)
	return err
}
func (p *ChannelProxy) Send(ordinal uint32, req Payload) error {
	return p.SendNew(ordinal, toMessage(req))
}

func (p *ChannelProxy) Recv(ordinal uint32, resp Payload, gen_ordinal ...uint32) error {
	return p.RecvNew(ordinal, toMessage(resp), gen_ordinal...)
}

func (p *ChannelProxy) Call(ordinal uint32, req Payload, resp Payload) error {
	return p.CallNew(ordinal, toMessage(req), resp.(Message))
}

func (p *SocketControlProxy) Send(ordinal uint32, req Payload) error {
	return p.SendNew(ordinal, toMessage(req))
}

func (p *SocketControlProxy) Recv(ordinal uint32, resp Payload, gen_ordinal ...uint32) error {
	return p.RecvNew(ordinal, toMessage(resp), gen_ordinal...)
}

func (p *SocketControlProxy) Call(ordinal uint32, req Payload, resp Payload) error {
	return p.CallNew(ordinal, toMessage(req), toMessage(resp))
}

func toMessage(s Payload) Message {
	var msg Message
	if s != nil {
		msg = s.(Message)
	}
	return msg
}
