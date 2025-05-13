// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Go's distribution tools attempt to compile everything; this file
// depends on types that don't compile in not-Fuchsia.
//go:build fuchsia

package fdio

import (
	"syscall/zx"
	"syscall/zx/fidl"
	"syscall/zx/internal/context"
	"syscall/zx/io"
	"syscall/zx/unknown"
)

func zxStatusToError(status int32, err error, text string) error {
	if err != nil {
		return err
	}
	if zx.Status(status) != zx.ErrOk {
		return &zx.Error{Status: zx.Status(status), Text: text}
	}
	return nil
}

func fidlResponseToError(response_err int32, framework_err int32, err error, text string) error {
	if err != nil {
		return err
	}
	if zx.Status(framework_err) != zx.ErrOk {
		return &zx.Error{Status: zx.Status(framework_err), Text: text}
	}
	if zx.Status(response_err) != zx.ErrOk {
		return &zx.Error{Status: zx.Status(response_err), Text: text}
	}
	return nil
}

type multiError struct {
	err1    error
	err2    error
	string1 string
	string2 string
}

func newMultiError(err1 error, string1 string, err2 error, string2 string) error {
	if err1 == nil && err2 == nil {
		return nil
	}
	if err1 != nil && err2 == nil {
		return err1
	}
	if err1 == nil && err2 != nil {
		return err2
	}
	return &multiError{
		err1:    err1,
		err2:    err2,
		string1: string1,
		string2: string2,
	}
}

func (err *multiError) Error() string {
	var errStr string
	if e := err.err1; e != nil {
		errStr += err.string1 + "=" + e.Error()
	}
	if e := err.err2; e != nil {
		errStr += err.string2 + "=" + e.Error()
	}
	return errStr
}

func nodeFromRepresentation(repr io.Representation, node *io.NodeWithCtxInterface) (result FDIO, err error) {
	switch repr.Which() {
	case io.RepresentationNode:
		result = &Node{NodeWithCtxInterface: node}
	case io.RepresentationFile:
		result = NewFileWithCtx((*io.FileWithCtxInterface)(node), repr.File.Observer)
	case io.RepresentationDirectory:
		result = NewDirectoryWithCtx((*io.DirectoryWithCtxInterface)(node))
	default:
		if err = ((*fidl.ChannelProxy)(node)).Channel.Close(); err != nil {
			return nil, err
		}
		return nil, &zx.Error{Status: zx.ErrNotSupported, Text: "fdio.Node Unhandled Representation"}
	}
	return result, nil
}

var _ FDIO = (*Node)(nil)

// Node is a wrapper around an NodeWithCtxInterface which implements FDIO.
type Node struct {
	*io.NodeWithCtxInterface
}

// IsValid returns true if the Node is valid.
func (n *Node) IsValid() bool {
	if n.NodeWithCtxInterface == nil {
		return false
	}
	return ((*fidl.ChannelProxy)(n.NodeWithCtxInterface)).IsValid()
}

// Handles returns a slice of untyped zx handles containing the underlying
// channel of the Node.
func (n *Node) Handles() []zx.Handle {
	return []zx.Handle{
		zx.Handle(((*fidl.ChannelProxy)(n.NodeWithCtxInterface)).Channel),
	}
}

// Clone makes a clone of the node.
func (n *Node) Clone() (FDIO, error) {
	req, newNode, err := io.NewNodeWithCtxInterfaceRequest()
	if err != nil {
		return nil, err
	}
	if err := n.NodeWithCtxInterface.Clone(context.Background(), (unknown.CloneableWithCtxInterfaceRequest)(req)); err != nil {
		return nil, err
	}
	return &Node{NodeWithCtxInterface: newNode}, nil
}

// Close closes the node.
func (n *Node) Close() error {
	fidlErr := func() error {
		result, err := n.NodeWithCtxInterface.Close(context.Background())
		if err != nil {
			return err
		}
		switch result.Which() {
		case unknown.CloseableCloseResultErr:
			return &zx.Error{Status: zx.Status(result.Err), Text: "fdio.Node.Close"}
		case unknown.CloseableCloseResultResponse:
			return nil
		default:
			panic("unknown variant")
		}
	}()
	channelErr := ((*fidl.ChannelProxy)(n.NodeWithCtxInterface)).Close()
	return newMultiError(fidlErr, "fidlErr", channelErr, "channelErr")
}

// Sync performs a sync operation on a Node.
func (n *Node) Sync() error {
	result, err := n.NodeWithCtxInterface.Sync(context.Background())
	if err != nil {
		return err
	}
	switch result.Which() {
	case io.NodeSyncResultErr:
		return &zx.Error{Status: zx.Status(result.Err), Text: "fdio.Node.Sync"}
	case io.NodeSyncResultResponse:
		return nil
	default:
		panic("unknown variant")
	}
}

// GetAttributes returns the attributes for the Node.
func (n *Node) GetAttributes() (io.NodeAttributes2, error) {
	// To make this less brittle, we query all attribute the server supports.
	const query io.NodeAttributesQuery = io.NodeAttributesQuery_Mask
	response, err := n.NodeWithCtxInterface.GetAttributes(context.Background(), query)
	if err := zxStatusToError(response.Err, err, "fdio.Node.GetAttributes"); err != nil {
		return io.NodeAttributes2{}, err
	}
	return response.Response, nil
}

// UpdateAttributes sets the attributes for Node as defined by attributes.
func (n *Node) UpdateAttributes(attributes io.MutableNodeAttributes) error {
	{
		response, err := n.NodeWithCtxInterface.UpdateAttributes(context.Background(), attributes)
		return zxStatusToError(response.Err, err, "fdio.Node.UpdateAttributes")
	}
}

// GetFlags returns the rights and flags used to access this Node.
func (n *Node) GetFlags() (io.Flags, error) {
	response, err := n.NodeWithCtxInterface.GetFlags(context.Background())
	if err := fidlResponseToError(response.Err, response.FrameworkErr, err, "fdio.Node.GetFlags"); err != nil {
		return 0, err
	}
	return response.Response.Flags, nil
}

// Read implements FDIO for Node.
func (n *Node) Read(data []byte) (int, error) {
	return 0, &zx.Error{Status: zx.ErrNotSupported, Text: "fdio.Node.Read"}
}

// ReadAt implements FDIO for Node.
func (n *Node) ReadAt(data []byte, off int64) (int, error) {
	return 0, &zx.Error{Status: zx.ErrNotSupported, Text: "fdio.Node.ReadAt"}
}

// Write implements FDIO for Node.
func (n *Node) Write(data []byte) (int, error) {
	return 0, &zx.Error{Status: zx.ErrNotSupported, Text: "fdio.Node.Write"}
}

// WriteAt implements FDIO for Node.
func (n *Node) WriteAt(data []byte, off int64) (int, error) {
	return 0, &zx.Error{Status: zx.ErrNotSupported, Text: "fdio.Node.WriteAt"}
}

// Seek implements FDIO for Node.
func (n *Node) Seek(offset int64, whence int) (int64, error) {
	return 0, &zx.Error{Status: zx.ErrNotSupported, Text: "fdio.Node.Seek"}
}

// Resize implements FDIO for Node.
func (n *Node) Resize(length uint64) error {
	return &zx.Error{Status: zx.ErrNotSupported, Text: "fdio.Node.Resize"}
}

// Open implements FDIO for Node.
func (n *Node) Open(string, io.Flags) (FDIO, error) {
	return nil, &zx.Error{Status: zx.ErrNotSupported, Text: "fdio.Node.Open"}
}

// Link implements FDIO for Node.
func (n *Node) Link(oldpath, newpath string) error {
	return &zx.Error{Status: zx.ErrNotSupported, Text: "fdio.Node.Link"}
}

// Rename implements FDIO for Node.
func (n *Node) Rename(oldpath, newpath string) error {
	return &zx.Error{Status: zx.ErrNotSupported, Text: "fdio.Node.Rename"}
}

// Unlink implements FDIO for Node.
func (n *Node) Unlink(path string) error {
	return &zx.Error{Status: zx.ErrNotSupported, Text: "fdio.Node.Unlink"}
}

// ReadDirents implements FDIO for Node.
func (n *Node) ReadDirents(max uint64) ([]byte, error) {
	return nil, &zx.Error{Status: zx.ErrNotSupported, Text: "fdio.Node.ReadDirents"}
}

// Rewind implements FDIO for Node.
func (n *Node) Rewind() error {
	return &zx.Error{Status: zx.ErrNotSupported, Text: "fdio.Node.Rewind"}
}
