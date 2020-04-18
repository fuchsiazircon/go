// Copyright 2019 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package fidl

import (
	"syscall/zx/internal/context"
)

type Context = context.Context

type bindingKeyKey struct{}
type marshalerContextKey struct{}

// GetBindingKey returns the BindingKey stored on ctx if it exists; otherwise
// the bool return value will be false.
func GetBindingKey(ctx Context) (BindingKey, bool) {
	key, ok := ctx.Value(bindingKeyKey{}).(BindingKey)
	return key, ok
}

// GetMarshalerContext returns the MarshalerContext stored on ctx if it exists;
// otherwise the bool return value will be false.
func GetMarshalerContext(ctx Context) (MarshalerContext, bool) {
	marshalerCtx, ok := ctx.Value(marshalerContextKey{}).(MarshalerContext)
	return marshalerCtx, ok
}

// WithBindingKey returns a Context that embeds parent and stores key.
func WithBindingKey(parent Context, key BindingKey) Context {
	return context.WithValue(parent, bindingKeyKey{}, key)
}

// WithMarshalerContext returns a Context that embeds parent and stores
// marshalerCtx.
func WithMarshalerContext(parent Context, marshalerCtx MarshalerContext) Context {
	return context.WithValue(parent, marshalerContextKey{}, marshalerCtx)
}
