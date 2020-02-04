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
	if err := n.NodeWithCtxInterface.Clone(fidl.Background(), cloneFlag, req); err != nil {
		((*fidl.ChannelProxy)(newNode)).Close()
		return nil, err
	}
	status, info, err := newNode.ExpectOnOpen(fidl.Background())
	if err != nil {
		((*fidl.ChannelProxy)(newNode)).Close()
		return nil, err
	} else if zx.Status(status) != zx.ErrOk {
		((*fidl.ChannelProxy)(newNode)).Close()
		return nil, &zx.Error{Status: zx.Status(status), Text: "io.node"}
	}
	return nodeWithCtxFromInfo(info, newNode)
}

// Close closes the node.
func (n *NodeWithCtx) Close() error {
	defer ((*fidl.ChannelProxy)(n.NodeWithCtxInterface)).Close()
	if status, err := n.NodeWithCtxInterface.Close(fidl.Background()); err != nil {
		return err
	} else if zx.Status(status) != zx.ErrOk {
		return &zx.Error{Status: zx.Status(status), Text: "io.node"}
	}
	return nil
}

// Sync performs a sync operation on a NodeWithCtx.
func (n *NodeWithCtx) Sync() error {
	if status, err := n.NodeWithCtxInterface.Sync(fidl.Background()); err != nil {
		return err
	} else if zx.Status(status) != zx.ErrOk {
		return &zx.Error{Status: zx.Status(status), Text: "io.node"}
	}
	return nil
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
	if status, err := n.NodeWithCtxInterface.SetAttr(fidl.Background(), flags, attr); err != nil {
		return err
	} else if zx.Status(status) != zx.ErrOk {
		return &zx.Error{Status: zx.Status(status), Text: "io.node"}
	}
	return nil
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
