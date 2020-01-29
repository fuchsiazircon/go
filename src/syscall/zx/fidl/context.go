// Copyright 2019 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

// TODO(fxb/43246) Break the dependency cycle when using context.Context
// and use that instead.
// This is a copy of context.Context with all dependencies on "time" and "fmt"
// removed in order to avoid a dependency cycle. Some additional code has been
// added for setting/getting a BindingKey and a MarshalerContext.

package fidl

import (
	"errors"
	"reflect"
	"sync"
)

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
	return WithValue(parent, bindingKeyKey{}, key)
}

// WithMarshalerContext returns a Context that embeds parent and stores
// marshalerCtx.
func WithMarshalerContext(parent Context, marshalerCtx MarshalerContext) Context {
	return WithValue(parent, marshalerContextKey{}, marshalerCtx)
}

// XXX This method will be removed once the requirement to implement
// GetBindingKey() on fidl.Context is removed.
func (*emptyCtx) GetMarshalerContext() MarshalerContext {
	return newCtx()
}

// XXX This method will be removed once the requirement to implement
// GetBindingKey() on fidl.Context is removed.
func (*emptyCtx) GetBindingKey() BindingKey {
	return 0
}

// XXX This method will be removed once the requirement to implement
// GetBindingKey() on fidl.Context is removed.
func (c *valueCtx) GetBindingKey() BindingKey {
	if key, ok := GetBindingKey(c); ok {
		return key
	} else {
		return c.Context.GetBindingKey()
	}
}

// XXX This method will be removed once the requirement to implement
// GetMarshalerContext() on fidl.Context is removed.
func (c *valueCtx) GetMarshalerContext() MarshalerContext {
	if key, ok := GetMarshalerContext(c); ok {
		return key
	} else {
		return c.Context.GetMarshalerContext()
	}
}

// THE REST OF THIS FILE WAS DIRECTLY COPIED FROM THE STANDARD LIBRARY
// "CONTEXT" PACKAGE, WITH COMMENTS REMOVED.

type Context interface {
	Done() <-chan struct{}

	Err() error

	Value(key interface{}) interface{}

	// Get the MarshalerContext stored in this context.
	GetMarshalerContext() MarshalerContext

	// Get the BindingKey stored in this context.
	GetBindingKey() BindingKey
}

var Canceled = errors.New("context canceled")

var DeadlineExceeded error = deadlineExceededError{}

type deadlineExceededError struct{}

func (deadlineExceededError) Error() string   { return "context deadline exceeded" }
func (deadlineExceededError) Temporary() bool { return true }

type emptyCtx int

func (*emptyCtx) Done() <-chan struct{} {
        return nil
}

func (*emptyCtx) Err() error {
        return nil
}

func (*emptyCtx) Value(key interface{}) interface{} {
        return nil
}

var (
        background = new(emptyCtx)
        todo       = new(emptyCtx)
)

func Background() Context {
        return background
}

func TODO() Context {
        return todo
}

type CancelFunc func()

func WithCancel(parent Context) (ctx Context, cancel CancelFunc) {
	c := newCancelCtx(parent)
	propagateCancel(parent, &c)
	return &c, func() { c.cancel(true, Canceled) }
}

func newCancelCtx(parent Context) cancelCtx {
	return cancelCtx{Context: parent}
}

func propagateCancel(parent Context, child canceler) {
	if parent.Done() == nil {
		return // parent is never canceled
	}
	if p, ok := parentCancelCtx(parent); ok {
		p.mu.Lock()
		if p.err != nil {
			// parent has already been canceled
			child.cancel(false, p.err)
		} else {
			if p.children == nil {
				p.children = make(map[canceler]struct{})
			}
			p.children[child] = struct{}{}
		}
		p.mu.Unlock()
	} else {
		go func() {
			select {
			case <-parent.Done():
				child.cancel(false, parent.Err())
			case <-child.Done():
			}
		}()
	}
}

func parentCancelCtx(parent Context) (*cancelCtx, bool) {
	for {
		switch c := parent.(type) {
		case *cancelCtx:
			return c, true
		case *valueCtx:
			parent = c.Context
		default:
			return nil, false
		}
	}
}

func removeChild(parent Context, child canceler) {
	p, ok := parentCancelCtx(parent)
	if !ok {
		return
	}
	p.mu.Lock()
	if p.children != nil {
		delete(p.children, child)
	}
	p.mu.Unlock()
}

type canceler interface {
	cancel(removeFromParent bool, err error)
	Done() <-chan struct{}
}

var closedchan = make(chan struct{})

func init() {
	close(closedchan)
}

type cancelCtx struct {
	Context

	mu       sync.Mutex
	done     chan struct{}
	children map[canceler]struct{}
	err      error
}

func (c *cancelCtx) Done() <-chan struct{} {
	c.mu.Lock()
	if c.done == nil {
		c.done = make(chan struct{})
	}
	d := c.done
	c.mu.Unlock()
	return d
}

func (c *cancelCtx) Err() error {
	c.mu.Lock()
	err := c.err
	c.mu.Unlock()
	return err
}

func (c *cancelCtx) cancel(removeFromParent bool, err error) {
	if err == nil {
		panic("context: internal error: missing cancel error")
	}
	c.mu.Lock()
	if c.err != nil {
		c.mu.Unlock()
		return // already canceled
	}
	c.err = err
	if c.done == nil {
		c.done = closedchan
	} else {
		close(c.done)
	}
	for child := range c.children {
		// NOTE: acquiring the child's lock while holding parent's lock.
		child.cancel(false, err)
	}
	c.children = nil
	c.mu.Unlock()

	if removeFromParent {
		removeChild(c.Context, c)
	}
}

func WithValue(parent Context, key, val interface{}) Context {
	if key == nil {
		panic("nil key")
	}
	if !reflect.TypeOf(key).Comparable() {
		panic("key is not comparable")
	}
	return &valueCtx{parent, key, val}
}

type valueCtx struct {
	Context
	key, val interface{}
}

func (c *valueCtx) Value(key interface{}) interface{} {
	if c.key == key {
		return c.val
	}
	return c.Context.Value(key)
}
