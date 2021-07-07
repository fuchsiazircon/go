// Copyright 2020 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package zx

type Socket Handle
type Event Handle
type Channel Handle
type Port Handle
type VMO Handle
type VMAR Handle
type Log Handle

func (s *Socket) Handle() *Handle {
	return (*Handle)(s)
}
func (e *Event) Handle() *Handle {
	return (*Handle)(e)
}
func (c *Channel) Handle() *Handle {
	return (*Handle)(c)
}
func (p *Port) Handle() *Handle {
	return (*Handle)(p)
}
func (vmo *VMO) Handle() *Handle {
	return (*Handle)(vmo)
}
func (vmar *VMAR) Handle() *Handle {
	return (*Handle)(vmar)
}
func (l *Log) Handle() *Handle {
	return (*Handle)(l)
}

func MakeHandle(v uint32) Handle {
	return Handle{v}
}

func (h *Handle) IsValid() bool {
	return h.h != handleInvalid
}
func (h *Handle) CopyInto(v *uint32) {
	*v = (uint32)(h.h)
}

const (
	ChannelMaxMessageBytes   = 65536
	ChannelMaxMessageHandles = 64
)
