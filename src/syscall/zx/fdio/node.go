// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package fdio

import (
	"syscall/zx"
	"syscall/zx/fidl"
	"syscall/zx/io"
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

func nodeWithCtxFromInfo(info *io.NodeInfo, node *io.NodeWithCtxInterface) (result FDIO, err error) {
	if info == nil {
		if err = ((*fidl.ChannelProxy)(node)).Channel.Close(); err != nil {
			return nil, err
		}
		return nil, &zx.Error{Status: zx.ErrNotSupported, Text: "io.node"}
	}
	switch info.Which() {
	case io.NodeInfoService:
		// TODO(mknyszek): Figure out the correct type to return here.
		result = &NodeWithCtx{NodeWithCtxInterface: node}
	case io.NodeInfoFile:
		result = &FileWithCtx{
			NodeWithCtx:  NodeWithCtx{NodeWithCtxInterface: node},
			Event: info.File.Event,
		}
	case io.NodeInfoDevice:
		// TODO(35068): Figure out the correct representation of info.Device.Event.
		result = &FileWithCtx{
			NodeWithCtx:  NodeWithCtx{NodeWithCtxInterface: node},
			Event: zx.Event(info.Device.Event),
		}
	case io.NodeInfoDirectory:
		result = &DirectoryWithCtx{NodeWithCtx: NodeWithCtx{NodeWithCtxInterface: node}}
	case io.NodeInfoPipe:
		if err = ((*fidl.ChannelProxy)(node)).Channel.Close(); err != nil {
			return nil, err
		}
		result = NewPipe(info.Pipe.Socket)
	case io.NodeInfoVmofile:
		if err = ((*fidl.ChannelProxy)(node)).Channel.Close(); err != nil {
			return nil, err
		}
		result, err = NewVMOFile(info.Vmofile.Vmo, info.Vmofile.Offset, info.Vmofile.Length)
		if err != nil {
			return nil, err
		}
	default:
		if err = ((*fidl.ChannelProxy)(node)).Channel.Close(); err != nil {
			return nil, err
		}
		return nil, &zx.Error{Status: zx.ErrNotSupported, Text: "io.node"}
	}
	return result, nil
}

var _ FDIO = (*NodeWithCtx)(nil)

// NodeWithCtx is a wrapper around an NodeWithCtxInterface which implements FDIO.
type NodeWithCtx struct {
	*io.NodeWithCtxInterface
}

// IsValid returns true if the NodeWithCtx is valid.
func (n *NodeWithCtx) IsValid() bool {
	if n.NodeWithCtxInterface == nil {
		return false
	}
	return ((*fidl.ChannelProxy)(n.NodeWithCtxInterface)).IsValid()
}

// Handles returns a slice of untyped zx handles containing the underlying
// channel of the NodeWithCtx.
func (n *NodeWithCtx) Handles() []zx.Handle {
	return []zx.Handle{
		zx.Handle(((*fidl.ChannelProxy)(n.NodeWithCtxInterface)).Channel),
	}
}

// Clone makes a clone of the node.
func (n *NodeWithCtx) Clone() (FDIO, error) {
	req, newNode, err := io.NewNodeWithCtxInterfaceRequest()
	if err != nil {
		return nil, err
	}
	cloneFlag := io.CloneFlagSameRights | io.OpenFlagDescribe
	fdio, err := func() (FDIO, error) {
		if err := n.NodeWithCtxInterface.Clone(fidl.Background(), cloneFlag, req); err != nil {
			return nil, err
		}
		status, info, err := newNode.ExpectOnOpen(fidl.Background())
		if err != nil {
			return nil, err
		}
		if zx.Status(status) != zx.ErrOk {
			return nil, &zx.Error{Status: zx.Status(status), Text: "io.node"}
		}
		return nodeWithCtxFromInfo(info, newNode)
	}()
	if err != nil {
		return nil, newMultiError(((*fidl.ChannelProxy)(newNode)).Close(), "closeErr", err, "innerErr")
	}
	return fdio, nil
}

// Close closes the node.
func (n *NodeWithCtx) Close() error {
	status, err := n.NodeWithCtxInterface.Close(fidl.Background())
	channelErr := ((*fidl.ChannelProxy)(n.NodeWithCtxInterface)).Close()
	return newMultiError(zxStatusToError(status, err, "io.node.Close"), "fidlErr", channelErr, "channelErr")
}

// Sync performs a sync operation on a NodeWithCtx.
func (n *NodeWithCtx) Sync() error {
	status, err := n.NodeWithCtxInterface.Sync(fidl.Background())
	return zxStatusToError(status, err, "io.node.Sync")
}

// GetAttr returns the attributes for the NodeWithCtx.
func (n *NodeWithCtx) GetAttr() (io.NodeAttributes, error) {
	status, attrs, err := n.NodeWithCtxInterface.GetAttr(fidl.Background())
	if err != nil {
		return io.NodeAttributes{}, err
	} else if zx.Status(status) != zx.ErrOk {
		return io.NodeAttributes{}, &zx.Error{Status: zx.Status(status), Text: "io.node"}
	}
	return attrs, nil
}

// SetAttr sets the attributes for NodeWithCtx as defined by flags.
func (n *NodeWithCtx) SetAttr(flags uint32, attr io.NodeAttributes) error {
	status, err := n.NodeWithCtxInterface.SetAttr(fidl.Background(), flags, attr)
	return zxStatusToError(status, err, "io.node.SetAttr")
}

// Read implements FDIO for NodeWithCtx.
func (n *NodeWithCtx) Read(data []byte) (int, error) {
	return 0, &zx.Error{Status: zx.ErrNotSupported, Text: "io.node"}
}

// ReadAt implements FDIO for NodeWithCtx.
func (n *NodeWithCtx) ReadAt(data []byte, off int64) (int, error) {
	return 0, &zx.Error{Status: zx.ErrNotSupported, Text: "io.node"}
}

// Write implements FDIO for NodeWithCtx.
func (n *NodeWithCtx) Write(data []byte) (int, error) {
	return 0, &zx.Error{Status: zx.ErrNotSupported, Text: "io.node"}
}

// WriteAt implements FDIO for NodeWithCtx.
func (n *NodeWithCtx) WriteAt(data []byte, off int64) (int, error) {
	return 0, &zx.Error{Status: zx.ErrNotSupported, Text: "io.node"}
}

// Seek implements FDIO for NodeWithCtx.
func (n *NodeWithCtx) Seek(offset int64, whence int) (int64, error) {
	return 0, &zx.Error{Status: zx.ErrNotSupported, Text: "io.node"}
}

// Truncate implements FDIO for NodeWithCtx.
func (n *NodeWithCtx) Truncate(length uint64) error {
	return &zx.Error{Status: zx.ErrNotSupported, Text: "io.node"}
}

// Open implements FDIO for NodeWithCtx.
func (n *NodeWithCtx) Open(path string, flags uint32, mode uint32) (FDIO, error) {
	return nil, &zx.Error{Status: zx.ErrNotSupported, Text: "io.node"}
}

// Link implements FDIO for NodeWithCtx.
func (n *NodeWithCtx) Link(oldpath, newpath string) error {
	return &zx.Error{Status: zx.ErrNotSupported, Text: "io.node"}
}

// Rename implements FDIO for NodeWithCtx.
func (n *NodeWithCtx) Rename(oldpath, newpath string) error {
	return &zx.Error{Status: zx.ErrNotSupported, Text: "io.node"}
}

// Unlink implements FDIO for NodeWithCtx.
func (n *NodeWithCtx) Unlink(path string) error {
	return &zx.Error{Status: zx.ErrNotSupported, Text: "io.node"}
}

// ReadDirents implements FDIO for NodeWithCtx.
func (n *NodeWithCtx) ReadDirents(max uint64) ([]byte, error) {
	return nil, &zx.Error{Status: zx.ErrNotSupported, Text: "io.node"}
}

// Rewind implements FDIO for NodeWithCtx.
func (n *NodeWithCtx) Rewind() error {
	return &zx.Error{Status: zx.ErrNotSupported, Text: "io.node"}
}
