// Copyright 2019 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package fidl

import "syscall/zx"

// TODO(FIDL-524): Delete all of this post migration.

const MessageHeaderSize int = 16

func MarshalNew(message Message, data []byte, handles []zx.Handle) (int, int, error) {
	return Marshal(message, data, handles)
}

func UnmarshalNew(data []byte, handles []zx.Handle, message Message) (int, int, error) {
	return Unmarshal(data, handles, message)
}

func (p *ChannelProxy) SendNew(ordinal uint32, req Message) error {
	return p.Send(Ordinal32To64(ordinal), req)
}

func (p *ChannelProxy) RecvNew(ordinal uint32, resp Message, gen_ordinal ...uint32) error {
	var gen_ordinal64 []uint64
	for _, o := range gen_ordinal {
		gen_ordinal64 = append(gen_ordinal64, Ordinal32To64(o))
	}
	return p.Recv(Ordinal32To64(ordinal), resp, gen_ordinal64...)
}

func (p *ChannelProxy) CallNew(ordinal uint32, req Message, resp Message) error {
	return p.Call(Ordinal32To64(ordinal), req, resp)
}

func (p *SocketControlProxy) SendNew(ordinal uint32, req Message) error {
	return p.Send(Ordinal32To64(ordinal), req)
}

func (p *SocketControlProxy) RecvNew(ordinal uint32, resp Message, gen_ordinal ...uint32) error {
	var gen_ordinal64 []uint64
	for _, o := range gen_ordinal {
		gen_ordinal64 = append(gen_ordinal64, Ordinal32To64(o))
	}
	return p.Recv(Ordinal32To64(ordinal), resp, gen_ordinal64...)
}

func (p *SocketControlProxy) CallNew(ordinal uint32, req Message, resp Message) error {
	return p.Call(Ordinal32To64(ordinal), req, resp)
}

func Ordinal32To64(ordinal uint32) uint64 {
	return uint64(ordinal) << 32
}

func Ordinal64To32(ordinal uint64) uint32 {
	return uint32(ordinal >> 32)
}
