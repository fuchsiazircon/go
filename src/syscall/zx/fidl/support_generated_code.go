// Copyright 2020 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package fidl

import (
	"syscall/zx/fidl/fidl_encoding"
	"syscall/zx/fidl/fidl_error"
)

// Redirect definitions from the fidl_encoding package for continuity with generated code.
// TODO(bprosnitz) Update the generated code to point to the new packages.

type Marshaler = fidl_encoding.Marshaler
type Context = fidl_encoding.Context
type Message = fidl_encoding.Message
type MessageHeader = fidl_encoding.MessageHeader
type MarshalerContext = fidl_encoding.MarshalerContext

var UnmarshalWithContext2 = fidl_encoding.UnmarshalWithContext
var Unmarshal = fidl_encoding.Unmarshal
var Marshal = fidl_encoding.Marshal
var MarshalHeaderThenMessage = fidl_encoding.MarshalHeaderThenMessage
var WithMarshalerContext = fidl_encoding.WithMarshalerContext
var CreateLazyMarshaler = fidl_encoding.CreateLazyMarshaler
var GetMarshalerContext = fidl_encoding.GetMarshalerContext
var ErrMissingMarshalerContext = fidl_error.ErrMissingMarshalerContext
var ErrUnknownOrdinal = fidl_error.ErrUnknownOrdinal
var ErrUnknownMagic = fidl_error.ErrUnknownMagic
var ErrInvalidXUnionTag = fidl_error.ErrInvalidXUnionTag
var ErrInvalidEnumValue = fidl_error.ErrInvalidEnumValue
var ErrStringTooLong = fidl_error.ErrStringTooLong
var ErrStringNotUTF8 = fidl_error.ErrStringNotUTF8
var ErrUnexpectedNullRef = fidl_error.ErrUnexpectedNullRef
var ErrPayloadTooSmall = fidl_error.ErrPayloadTooSmall
