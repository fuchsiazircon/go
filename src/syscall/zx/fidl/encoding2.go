// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package fidl

import (
	"errors"
	"math"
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
	for i := 0; i < message.NumField(); i++ {
		field := message.Field(i)
		// nested type data?
		if err := e.marshalNew(field); err != nil {
			return err
		}
	}
	return nil
}

func (e *encoder) marshalArrayNew(message Payload2) error {
	for i := 0; i < message.Len(); i++ {
		elem := message.Elem(i)
		if err := e.marshalNew(elem); err != nil {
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
	case kInt64:
		e.writeInt(message.Int(), 8)
		return nil
	case kUint32:
		e.writeUint(message.Uint(), 4)
		return nil
	case kStruct:
		return e.marshalStructNew(message)
	case kArray:
		return e.marshalArrayNew(message)
	case kString:
		return e.marshalStringNew(message)
	case kOptString:
		return e.marshalOptStringNew(message)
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

func UnmarshalNew(data []byte, handles []zx.Handle, message Payload2) error {
	// First, let's make sure we have the right message.
	if message.Kind() != kStruct {
		return errors.New("primary object must be a struct")
	}

	// Get the payload's value and unmarshal it.
	nextObject := align(message.InlineSize(), 8)
	d := decoder{
		buffer:     data,
		handles:    handles,
		nextObject: nextObject,
	}
	return d.unmarshalStructNew(message)
}

func (d *decoder) unmarshalStructNew(message Payload2) error {
	for i := 0; i < message.NumField(); i++ {
		field := message.Field(i)
		// nested type data?
		if err := d.unmarshalNew(field); err != nil {
			return err
		}
	}
	return nil
}

func (d *decoder) unmarshalNew(message Payload2) error {
	switch message.Kind() {
	case kInt8:
		message.SetInt(d.readInt(1))
		return nil
	case kInt64:
		message.SetInt(d.readInt(8))
		return nil
	case kUint32:
		message.SetUint(d.readUint(4))
		return nil
	case kStruct:
		return d.unmarshalStructNew(message)
	case kArray:
		return d.unmarshalArrayNew(message)
	case kString:
		return d.unmarshalStringNew(message)
	case kOptString:
		return d.unmarshalOptStringNew(message)
	// case kUnion:
	// 	return d.unmarshalUnionNew(message)
	default:
		return errors.New("not yet supported")
	}
}

func (d *decoder) unmarshalArrayNew(message Payload2) error {
	for i := 0; i < message.Len(); i++ {
		elem := message.Elem(i)
		if err := d.unmarshalNew(elem); err != nil {
			return err
		}
	}
	return nil
}

func (e *encoder) marshalOptStringNew(message Payload2) error {
	if message.IsNil() {
		e.writeUint(0, 8)
		e.writeUint(noAlloc, 8)
		return nil
	}
	return e.marshalStringNew(message.OptElem())
}

func (e *encoder) marshalStringNew(message Payload2) error {
	s := message.GetString()
	// TODO check string too long (need to have a size limit somewhere)
	e.writeUint(uint64(len(s)), 8)
	e.writeUint(allocPresent, 8)

	// Create a new out-of-line object and write bytes of the string.
	head := e.newObject(len(s))
	for i := 0; i < len(s); i++ {
		e.buffer[head+i] = s[i]
	}
	return nil
}

func (d *decoder) unmarshalOptStringNew(message Payload2) error {
	size := int64(d.readUint(8))
	if size < 0 {
		return newExpectError(ErrStringTooLong, math.MaxInt64, size)
	}
	if ptr := d.readUint(8); ptr == noAlloc {
		message.SetNil()
		return nil
	}
	return d.unmarshalStringOfSizeNew(message.OptElem(), size)
}

func (d *decoder) unmarshalStringNew(message Payload2) error {
	size := int64(d.readUint(8))
	if size < 0 {
		return newExpectError(ErrStringTooLong, math.MaxInt64, size)
	}
	if ptr := d.readUint(8); ptr == noAlloc {
		return newValueError(ErrUnexpectedNullRef, "string")
	}
	return d.unmarshalStringOfSizeNew(message, size)
}

func (d *decoder) unmarshalStringOfSizeNew(message Payload2, size int64) error {
	// TODO handle max string size
	// max := n.Unnest()
	// if max != nil && int(size) > *max {
	// 	return newExpectError(ErrStringTooLong, *max, size)
	// }
	s := string(d.buffer[d.nextObject : d.nextObject+int(size)])
	message.SetString(s)
	d.nextObject += align(int(size), 8)
	return nil
}

// func (d *decoder) unmarshalUnionNew(message Payload2) error {
// 	// Save the head for proper padding.
// 	head := d.head
//
// 	// Tag
// 	tag := d.readUint(4)
// 	message.SetTag(discrimate)
//
// 	// Read field
// 	d.head = align(d.head, message.InlineAlignment()) // ???
// 	field := message.UnionField(tag)
// 	if err := d.unmarshalNew(field); err != nil {
// 		return err
// 	}
//
// 	// Advance head
// 	d.head = head + message.InlineSize()
//
// 	return nil
// }
