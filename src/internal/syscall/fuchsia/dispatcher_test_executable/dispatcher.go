// Copyright 2016 The Fuchsia Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// +build fuchsia

// TODO(smklein): Convert this program to a go test once we can run `go test` on Magenta, and place
// it in the same package as the dispatcher.
package main

import (
	"unsafe"

	"internal/syscall/fuchsia"
)

// Test creating a dispatcher which both sums integers.
// Writing messages to one end of a handle added to the dispatcher should
// (a) Add the value of the message to a sum, and
// (b) Return the sum back on a channel
// Closing the handle will subtract 1 from the sum.
func main() {
	println("DISPATCHER TEST START >>>")
	c := make(chan int64)
	sum := int64(0)
	echo := func(val int64) {
		println("					   <<< ECHO SERVER SEES VALUE:")
		println(val)
		sum += val
		println(sum)
		c <- sum
	}

	expectedCookie := int64(1234)

	dispatcherCb := func(h fuchsia.Handle, cb interface{}, cookie int64) fuchsia.Status {
		println("					   <<< Dispatcher CB started")
		println(cookie)
		if cookie != expectedCookie {
			panic("Unexpected cookie")
		}

		// The type of the handler callback is independent of the underlying dispatcher.
		// However, it must match the callback passed to AddHandle.
		handlerCb, ok := cb.(func(value int64))
		if !ok {
			panic("Cannot convert handler callback to func(value int64)")
		}
		println("					   <<< Dispatcher CB confirmed 'cb' arg is a function")
		if h == 0 {
			// Indicates the remote side was closed
			println("					   <<< H == 0; callback with closed:")
			handlerCb(-1)
		} else {
			data := make([]byte, 4)
			println("					   <<< H != 0; reading message")
			numBytes, numHandles, status := fuchsia.MessageRead(h, data, nil, 0)
			println("					   <<< Finished reading message")
			if status < 0 {
				return fuchsia.ErrDispatcherNoWork
			} else if numBytes != 4 || numHandles != 0 {
				panic("Unexpected message read in dispatcher callback")
			}
			val := *(*int64)(unsafe.Pointer(&data[0]))
			println("					   <<< VALUE SEEN:")
			println(val)
			handlerCb(val)
		}
		return fuchsia.ErrOk
	}

	println("Creating new dispatch >>>")
	d, status := fuchsia.New(dispatcherCb)
	if status < 0 {
		panic("Could not create dispatcher")
	}
	println("Starting goroutine S  >>>")
	go d.Serve() // TODO not launching?
	println("Creating MsgPipe      >>>")
	handles, status := fuchsia.MessagePipeCreate(0)
	if status < 0 {
		panic("Could not create message pipe")
	} else if len(handles) != 2 {
		panic("Unexpected number of handles")
	}

	println("Add Handle to Dp      >>>")
	println(expectedCookie)
	if status = d.AddHandle(handles[0], echo, expectedCookie); status < 0 {
		panic("Could not add handle to dispatcher")
	}
	println("Added Handle          >>>")

	if sum != 0 {
		panic("Unexpected sum value")
	}

	println("Writing Message       >>>")
	val1 := int64(1)
	buf := (*[8]byte)(unsafe.Pointer(&val1))[:]
	if status = fuchsia.MessageWrite(handles[1], buf, nil, 0); status < 0 {
		panic("Could not write value to handle")
	}
	println("Writing Message done  >>>")

	seenSum := <-c
	println("Reading Message (chan)>>>")
	println(seenSum)
	if sum != val1 || seenSum != sum {
		println(seenSum)
		println(sum)
		panic("Unexpected sum value")
	}

	// TODO(smklein): Test passing additional values. Can probably put previous stuff in loop.
	// TODO(smklein): Test closing (subtract 1).
}

// TODO(smklein): Test multiple handlers
// TODO(smklein): Test reply pipes
