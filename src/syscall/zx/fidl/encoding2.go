// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package fidl

import (
	"errors"
	"syscall/zx"
)

// Notes:
// - using Payload2 to show interface changes required at fidlgen level
func MarshalNew(message Payload2, data []byte, handles []zx.Handle) (int, int, error) {
	// First, let's make sure we have the right type in s.
	if message.Kind() != kStruct {
		return 0, 0, errors.New("primary object must be a struct")
	}

	// Now, let's get the value of s, marshal the header into a starting
	// buffer, and then marshal the rest of the payload in s.
	e := encoder{buffer: data[:0], handles: handles[:0]}
	e.head = e.newObject(message.InlineSize())
	if err := e.marshalStructNew(message); err != nil {
		return 0, 0, err
	}
	return len(e.buffer), len(e.handles), nil
}

func (e *encoder) marshalStructNew(message Payload2) error {
	// for _, field := range message.Fields() {
	for i := 0; i < message.FieldNum(); i++ {
		field := message.Field(i)
		// nested type data?
		if err := e.marshalNew(field); err != nil {
			return err
		}
	}
	return nil
}

func (e *encoder) marshalNew(message Payload2) error {
	switch message.Kind() {
	case kInt8:
		e.writeInt(message.Int(), 1)
		return nil
	case kUint32:
		e.writeUint(message.Uint(), 4)
		return nil
	case kStruct:
		return e.marshalStructNew(message)
	default:
		return errors.New("not yet supported")
	}
	// case Optional:
	// case Vector:
	// case String:
	// case Handle:
	// case Interface:
	// case InterfaceRequest:
	// etc.
}
