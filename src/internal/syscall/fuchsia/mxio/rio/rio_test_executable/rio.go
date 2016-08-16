// Copyright 2016 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

// TODO(smklein): Convert this program to a go test once we can run `go test` on Magenta.
package main

import (
	"bytes"

	"internal/syscall/fuchsia"
	"internal/syscall/fuchsia/mxio"
	"internal/syscall/fuchsia/mxio/dispatcher"
	"internal/syscall/fuchsia/mxio/rio"
)

// Create a new dispatcher, running a RIO server. It is initialized with no clients.
func CreateRIOServer() *dispatcher.Dispatcher {
	d, status := dispatcher.New(rio.Handler)
	if status < 0 {
		panic(status)
	}
	go d.Serve()
	return d
}

func CreateRIOClient(handles []fuchsia.Handle) *rio.RemoteIO {
	client, status := rio.New(handles)
	if status < 0 {
		panic(status)
	}
	return client
}

// Create a pair of handles, and add one end to the RIO server, along with a RIO Server callback.
func AddClientToServer(d *dispatcher.Dispatcher, cb rio.ServerHandler, cookie int64) fuchsia.Handle {
	handles, status := fuchsia.MessagePipeCreate(0)
	if status < 0 {
		panic(status)
	}

	status = d.AddHandler(handles[0], cb, cookie)
	if status < 0 {
		panic(status)
	}

	return handles[1]
}

var testData = []struct {
	// Input messages
	inOp   uint32  // Operation (always used)
	inArg  int32   // 'arg', or 0 if ignored
	inArg2 int64   // 'arg2', or 0 if ignored
	inData []uint8 // 'data', or 0 if ignored

	// Output messages
	outArg2    int64            // 'arg2', or 0 if ignored
	outData    []uint8          // 'data', or empty if ignored
	outHandles []fuchsia.Handle // 'handles', or empty if ignored
}{
	{rio.OpOpen, 12, 34, []uint8{'f', 'i', 'l', 'e'}, 0, []uint8{}, []fuchsia.Handle{fuchsia.Handle(100)}},
	{rio.OpClone, 0, 0, []uint8{}, 0, []uint8{}, []fuchsia.Handle{fuchsia.Handle(150)}},
	{rio.OpRead, 0, 0, []uint8{}, 0, []uint8{'d', 'a', 't', 'a'}, []fuchsia.Handle{}},
	{rio.OpWrite, 0, 0, []uint8{'i', 'n', 'p', 'u', 't'}, 0, []uint8{}, []fuchsia.Handle{}},
	{rio.OpSeek, 1, 0x1234567, []uint8{}, 0x7654321, []uint8{}, []fuchsia.Handle{}},
	{rio.OpIoctl, 0, 1337, []uint8{'i', 'n'}, 0, []uint8{'o', 'u', 't'}, []fuchsia.Handle{}},
	// TODO(smklein): Test reply pipes
}

func main() {
	testCookie := int64(0x12345678) // Checks callback plumbing
	opIndex := 0                    // Checks that client / server are in sync

	// This function will be called on the "fake" server. Check that everything is plumbed through
	// correctly.
	serverCb := func(msg *rio.Msg, rh fuchsia.Handle, cookie int64) fuchsia.Status {
		println("Server validating:")
		println(opIndex)
		// Check incoming message
		if cookie != testCookie {
			panic("Unexpected cookie")
		} else if msg.Magic != rio.MessageMagic {
			panic("Unexpected Magic")
		} else if msg.Protocol() != mxio.ProtocolRemote {
			panic("Unexpected protocol")
		} else if msg.Hcount != 0 {
			panic("Client unexpectedly sent a handle to the server")
		} else if testData[opIndex].inOp != msg.Op() {
			panic("Unexpected Operation")
		} else if testData[opIndex].inArg != msg.Arg {
			panic("Unexpected arg")
		} else if testData[opIndex].inArg2 != msg.Off() {
			panic("Unexpected 'offset' (arg2)")
		} else if len(testData[opIndex].inData) != int(msg.Datalen) {
			panic("Unexpected data length")
		} else if !bytes.Equal(testData[opIndex].inData, msg.Data[:msg.Datalen]) {
			panic("Unexpected data")
		}

		println("Server Responding to:")
		println(opIndex)
		// Prepare outgoing message
		msg.SetOff(testData[opIndex].outArg2)
		copy(msg.Data[:], testData[opIndex].outData)
		msg.Datalen = uint32(len(testData[opIndex].outData))
		copy(msg.Handle[:], testData[opIndex].outHandles)
		msg.Hcount = uint32(len(testData[opIndex].outHandles))

		return fuchsia.ErrOk
	}

	d := CreateRIOServer()
	clientHandles := []fuchsia.Handle{AddClientToServer(d, serverCb, testCookie)}
	client := CreateRIOClient(clientHandles)

	opIndex = 0
	_, status := client.Open(string(testData[opIndex].inData), testData[opIndex].inArg, uint32(testData[opIndex].inArg2))
	// We cannot (should not?) use the 'Opened' mxio object, since a phoney handle was returned.
	if status < 0 {
		panic(status)
	}
	opIndex++

	handles, status := client.Clone()
	if status < 0 {
		panic(status)
	} else if len(handles) != len(testData[opIndex].outHandles) {
		panic("Unexpected number of returned handles")
	} else if handles[0] != testData[opIndex].outHandles[0] {
		panic("Unexpected returned handle")
	}
	opIndex++

	buf := make([]byte, len(testData[opIndex].outData))
	count, status := client.Read(buf)
	if status < 0 {
		panic(status)
	} else if count != len(buf) {
		panic("Unexpected read byte count")
	} else if !bytes.Equal(buf, testData[opIndex].outData) {
		panic("Unexpected read data")
	}
	opIndex++

	count, status = client.Write(testData[opIndex].inData)
	if status < 0 {
		panic(status)
	} else if count != len(testData[opIndex].inData) {
		panic("Unexpected write byte count")
	}
	opIndex++

	off, status := client.Seek(testData[opIndex].inArg2, int(testData[opIndex].inArg))
	if status < 0 {
		panic(status)
	} else if off != testData[opIndex].outArg2 {
		panic("Unexpected result offset from seek")
	}
	opIndex++

	out, status := client.Ioctl(uint32(testData[opIndex].inArg2), testData[opIndex].inData)
	if status < 0 {
		panic(status)
	} else if !bytes.Equal(testData[opIndex].outData, out) {
		panic("Unexpected ioctl output")
	}
	opIndex++

	println("RIO tests passed")
}
