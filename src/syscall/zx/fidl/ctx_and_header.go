// Copyright 2019 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package fidl

// GetUnmarshalCtxFromHeader returns a MarshalerContext used for unmarshaling
// based on the message header
func GetUnmarshalCtxFromHeader(header MessageHeader) MarshalerContext {
	ctx := newCtx()
	ctx.DecodeUnionsFromXUnionBytes = header.HasUnionFromXunionBytes()
	return ctx
}

// InitHeaderFromCtx modifies a MessageHeader for marshaling based on a
// MarshalerContext
func InitHeaderFromCtx(header *MessageHeader) {
	ctx := newCtx()
	if ctx.EncodeUnionsAsXUnionBytes {
		header.SetUnionFromXunionBytes()
	} else {
		header.UnsetUnionFromXunionBytes()
	}
}
