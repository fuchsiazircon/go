// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package fidl

import (
	"errors"
	"math"
	"reflect"
	"syscall/zx"
)

const tagKey = "fidl2"

func MustCreateMarshaler(typ reflect.Type) Marshaler {
	m, err := CreateMarshaler(typ)
	if err != nil {
		panic(err)
	}
	return m
}

func CreateMarshaler(typ reflect.Type) (Marshaler, error) {
	switch typ.Kind() {
	case reflect.Ptr:
		return CreateMarshaler(typ.Elem())
	case reflect.Struct:
		var m mStruct
		for index := 0; index < typ.NumField(); index++ {
			field := typ.Field(index)
			tag, ok := field.Tag.Lookup(tagKey)
			if !ok || tag == "-" {
				continue
			}
			fieldMarshaler, err := createMarshalerForField(field.Type, tag)
			if err != nil {
				return nil, err
			}
			m = append(m, mStructField{fieldMarshaler, index})
		}
		return m, nil
	default:
		return nil, errors.New("unable to create marshaler")
	}
}

func createMarshalerForField(typ reflect.Type, tag string) (Marshaler, error) {
	// TODO(pascallouis): tag should be []uint64 representing size constraints
	switch typ.Kind() {
	case reflect.Bool:
		return mBool{}, nil
	case reflect.Int8:
		return mInt(1), nil
	case reflect.Int16:
		return mInt(2), nil
	case reflect.Int32:
		return mInt(4), nil
	case reflect.Int64:
		return mInt(8), nil
	case reflect.Uint8:
		return mUint(1), nil
	case reflect.Uint16:
		return mUint(2), nil
	case reflect.Uint32:
		return mUint(4), nil
	case reflect.Uint64:
		return mUint(8), nil
	case reflect.Float32:
		return mFloat32{}, nil
	case reflect.Float64:
		return mFloat64{}, nil
	case reflect.String:
		// TODO(pascallouis): tag.pop()
		return mString(math.MaxUint64), nil
	case reflect.Ptr:
		typ = typ.Elem()
		switch typ.Kind() {
		case reflect.String:
			// TODO(pascallouis): tag.pop()
			return mOptString(math.MaxUint64), nil
		default:
			return nil, errors.New("unable to create marshaler opt-field")
		}
	case reflect.Array:
		// TODO(pascallouis): tag.pop()
		elemMarshaler, err := createMarshalerForField(typ.Elem(), tag)
		if err != nil {
			return nil, err
		}
		return mArray{elemMarshaler}, nil
	default:
		return nil, errors.New("unable to create marshaler field")
	}
}

func MarshalNew(message Message, data []byte, handles []zx.Handle) (int, int, error) {
	// By construction, we know that message is a pointer to a struct since
	// we only generate pointer receiver methods for top-level messages.
	// Should one implement the interface differently, and call into this
	// code, it would fail in an obsure way withing relfection. Just don't do
	// that.
	v := reflect.ValueOf(message).Elem()

	// Now, let's get the value of s, marshal the header into a starting
	// buffer, and then marshal the rest of the payload in s.
	out := &encoder{buffer: data[:0], handles: handles[:0]}
	out.head = out.newObject(message.InlineSize())
	if err := message.Marshaler().marshal(v, out); err != nil {
		return 0, 0, err
	}
	return len(out.buffer), len(out.handles), nil
}

func UnmarshalNew(data []byte, handles []zx.Handle, message Message) error {
	// By construction, we know that message is a pointer to a struct since
	// we only generate pointer receiver methods for top-level messages.
	// Should one implement the interface differently, and call into this
	// code, it would fail in an obsure way withing relfection. Just don't do
	// that.
	v := reflect.ValueOf(message).Elem()

	// Get the payload's value and unmarshal it.
	nextObject := align(message.InlineSize(), 8)
	in := &decoder{
		buffer:     data,
		handles:    handles,
		nextObject: nextObject,
	}
	return message.Marshaler().unmarshal(in, v)
}

type Message interface {
	Payload

	Marshaler() Marshaler
}

type Marshaler interface {
	marshal(v reflect.Value, out *encoder) error
	unmarshal(in *decoder, v reflect.Value) error
}

// Assert various encoders implement the Marshaler interface.
var _ = []Marshaler{
	mStruct{},
	mArray{},
	mBool{},
	mInt(0),
	mUint(0),
	mFloat32{},
	mFloat64{},
	mString(0),
	mOptString(0),
}

type mStructField struct {
	Marshaler
	index int
}

type mStruct []mStructField

func (m mStruct) marshal(v reflect.Value, out *encoder) error {
	// v must be addressable Struct
	for _, field := range m {
		if err := field.Marshaler.marshal(v.Field(field.index), out); err != nil {
			return err
		}
	}
	return nil
}

func (m mStruct) unmarshal(in *decoder, v reflect.Value) error {
	// v must be addressable Struct
	for _, field := range m {
		if err := field.Marshaler.unmarshal(in, v.Field(field.index)); err != nil {
			return err
		}
	}
	return nil
}

type mArray struct {
	Marshaler
}

func (m mArray) marshal(v reflect.Value, out *encoder) error {
	// v must be addressable Array, or Slice
	for i, len := 0, v.Len(); i < len; i++ {
		if err := m.Marshaler.marshal(v.Index(i), out); err != nil {
			return err
		}
	}
	return nil
}

func (m mArray) unmarshal(in *decoder, v reflect.Value) error {
	// v must be addressable Array, or Slice
	for i, len := 0, v.Len(); i < len; i++ {
		if err := m.Marshaler.unmarshal(in, v.Index(i)); err != nil {
			return err
		}
	}
	return nil
}

type mBool struct{}

func (m mBool) marshal(v reflect.Value, out *encoder) error {
	if v.Bool() {
		out.writeUint(1, 1)
	} else {
		out.writeUint(0, 1)
	}
	return nil
}

func (m mBool) unmarshal(in *decoder, v reflect.Value) error {
	b := in.readUint(1)
	switch b {
	case 1:
		v.SetBool(true)
	case 0:
		v.SetBool(false)
	default:
		return newValueError(ErrInvalidBoolValue, b)
	}
	return nil
}

// int is size (1 for int8, 2 for int16, etc.)
type mInt int

func (m mInt) marshal(v reflect.Value, out *encoder) error {
	size := int(m)
	out.writeInt(v.Int(), size)
	return nil
}

func (m mInt) unmarshal(in *decoder, v reflect.Value) error {
	size := int(m)
	v.SetInt(in.readInt(size))
	return nil
}

// uint is size (1 for uint8, 2 f   or uint16, etc.)
type mUint int

func (m mUint) marshal(v reflect.Value, out *encoder) error {
	size := int(m)
	out.writeUint(v.Uint(), size)
	return nil
}

func (m mUint) unmarshal(in *decoder, v reflect.Value) error {
	size := int(m)
	v.SetUint(in.readUint(size))
	return nil
}

type mFloat32 struct{}

func (m mFloat32) marshal(v reflect.Value, out *encoder) error {
	out.writeUint(uint64(math.Float32bits(float32(v.Float()))), 4)
	return nil
}

func (m mFloat32) unmarshal(in *decoder, v reflect.Value) error {
	v.SetFloat(float64(math.Float32frombits(uint32(in.readUint(4)))))
	return nil
}

type mFloat64 struct{}

func (m mFloat64) marshal(v reflect.Value, out *encoder) error {
	out.writeUint(math.Float64bits(v.Float()), 8)
	return nil
}

func (m mFloat64) unmarshal(in *decoder, v reflect.Value) error {
	v.SetFloat(math.Float64frombits(in.readUint(8)))
	return nil
}

// int64 is max string size
type mString uint64

func (m mString) marshal(v reflect.Value, out *encoder) error {
	// v must be addressable string
	var (
		maxSize = uint64(m)
		s       = v.String()
		length  = uint64(len(s))
	)
	if maxSize < length {
		return newExpectError(ErrStringTooLong, maxSize, length)
	}

	// length, allocPresent
	out.writeUint(length, 8)
	out.writeUint(allocPresent, 8)

	// Create a new out-of-line object and write bytes of the string.
	head := out.newObject(int(length))
	for i := 0; i < int(length); i++ {
		out.buffer[head+i] = s[i]
	}

	return nil
}

func (m mString) unmarshal(in *decoder, v reflect.Value) error {
	size := in.readUint(8)
	if size < 0 {
		maxSize := uint64(m)
		return newExpectError(ErrStringTooLong, maxSize, size)
	}
	if ptr := in.readUint(8); ptr == noAlloc {
		return newValueError(ErrUnexpectedNullRef, "string")
	}
	return m.unmarshalWithKnownSize(in, v, size)
}

func (m mString) unmarshalWithKnownSize(in *decoder, v reflect.Value, size uint64) error {
	if maxSize := uint64(m); maxSize < size {
		return newExpectError(ErrStringTooLong, maxSize, size)
	}
	s := string(in.buffer[in.nextObject : in.nextObject+int(size)])
	v.SetString(s)
	in.nextObject += align(int(size), 8)
	return nil
}

type mOptString uint64

func (m mOptString) marshal(v reflect.Value, out *encoder) error {
	// v must be Ptr, to string
	if v.IsNil() {
		out.writeUint(0, 8)
		out.writeUint(noAlloc, 8)
		return nil
	} else {
		return mString(m).marshal(v.Elem(), out)
	}
}

var (
	nilString = reflect.Zero(reflect.PtrTo(reflect.TypeOf("")))
	typString = reflect.TypeOf("")
)

func (m mOptString) unmarshal(in *decoder, v reflect.Value) error {
	size := in.readUint(8)
	if size < 0 {
		maxSize := uint64(m)
		return newExpectError(ErrStringTooLong, maxSize, size)
	}
	if ptr := in.readUint(8); ptr == noAlloc {
		v.Set(nilString)
		return nil
	}
	if v.IsNil() {
		v.Set(reflect.New(typString))
	}
	return mString(m).unmarshalWithKnownSize(in, v.Elem(), size)
}
