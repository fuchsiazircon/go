// Copyright 2018 The Fuchsia Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
//
// GENERATED FILE: Do not edit!
//
// To rebuild this file, invoke third_party/go/regen-fidl.

// +build fuchsia

package net

import (
	_zx "syscall/zx"
	_bindings "syscall/zx/fidl"
	fuchsiaio "syscall/zx/io"
)

const (
	ControlCloneOrdinal          uint64 = 0x17fe6a4c00000000
	ControlCloneGenOrdinal       uint64 = 0x5a61678f293ce16f
	ControlCloseOrdinal          uint64 = 0x52b9568700000000
	ControlCloseGenOrdinal       uint64 = 0x5309c5bd1c33dc44
	ControlDescribeOrdinal       uint64 = 0x1f62df5e00000000
	ControlDescribeGenOrdinal    uint64 = 0xffcec215078dea0
	ControlOnOpenOrdinal         uint64 = 0x4700a7bd00000000
	ControlOnOpenGenOrdinal      uint64 = 0x7fc7bbb1dbfd1972
	ControlSyncOrdinal           uint64 = 0x62423faa00000000
	ControlSyncGenOrdinal        uint64 = 0x189d88326c18b519
	ControlGetAttrOrdinal        uint64 = 0x4585e7c800000000
	ControlGetAttrGenOrdinal     uint64 = 0x78985e216314dafd
	ControlSetAttrOrdinal        uint64 = 0xbd5559a00000000
	ControlSetAttrGenOrdinal     uint64 = 0x4186c0f40d938f46
	ControlIoctlOrdinal          uint64 = 0x35f3aca700000000
	ControlIoctlGenOrdinal       uint64 = 0x45afae358dcb5b88
	ControlBindOrdinal           uint64 = 0x147441ed00000000
	ControlBindGenOrdinal        uint64 = 0x369838aa5347aa8f
	ControlConnectOrdinal        uint64 = 0x237ed33800000000
	ControlConnectGenOrdinal     uint64 = 0x1138f666cb3655b1
	ControlListenOrdinal         uint64 = 0x2e63628600000000
	ControlListenGenOrdinal      uint64 = 0xa860257383d5651
	ControlAcceptOrdinal         uint64 = 0x11ed297300000000
	ControlAcceptGenOrdinal      uint64 = 0x17921a9ebebb7ba0
	ControlGetSockNameOrdinal    uint64 = 0x63c1368200000000
	ControlGetSockNameGenOrdinal uint64 = 0x6f68e0f0d72c2d1d
	ControlGetPeerNameOrdinal    uint64 = 0x58787bb600000000
	ControlGetPeerNameGenOrdinal uint64 = 0x555a019c03d9820d
	ControlSetSockOptOrdinal     uint64 = 0x4ba217a700000000
	ControlSetSockOptGenOrdinal  uint64 = 0x24e784a5e281b466
	ControlGetSockOptOrdinal     uint64 = 0x3685367800000000
	ControlGetSockOptGenOrdinal  uint64 = 0x66298180e94aa6b4
	ControlIoctlPosixOrdinal     uint64 = 0x50a8f69d00000000
	ControlIoctlPosixGenOrdinal  uint64 = 0x47466fcb0021432d
)

type controlCloneRequest struct {
	_      struct{}                       `fidl:"s,8,0" fidl2:"s,8,0"`
	Flags  uint32                         `fidl:"0"`
	Object fuchsiaio.NodeInterfaceRequest `fidl:"4,0" fidl2:"0"`
}

var _mcontrolCloneRequest = _bindings.CreateLazyMarshaler(controlCloneRequest{})

func (msg *controlCloneRequest) Marshaler() _bindings.Marshaler {
	return _mcontrolCloneRequest
}

type controlCloseResponse struct {
	_ struct{} `fidl:"s,8,0" fidl2:"s,8,0"`
	S int32    `fidl:"0"`
}

var _mcontrolCloseResponse = _bindings.CreateLazyMarshaler(controlCloseResponse{})

func (msg *controlCloseResponse) Marshaler() _bindings.Marshaler {
	return _mcontrolCloseResponse
}

type controlDescribeResponse struct {
	_    struct{}           `fidl:"s,32,0" fidl2:"s,32,0"`
	Info fuchsiaio.NodeInfo `fidl:"0"`
}

var _mcontrolDescribeResponse = _bindings.CreateLazyMarshaler(controlDescribeResponse{})

func (msg *controlDescribeResponse) Marshaler() _bindings.Marshaler {
	return _mcontrolDescribeResponse
}

type controlOnOpenResponse struct {
	_    struct{}            `fidl:"s,16,0" fidl2:"s,16,0"`
	S    int32               `fidl:"0"`
	Info *fuchsiaio.NodeInfo `fidl:"8"`
}

var _mcontrolOnOpenResponse = _bindings.CreateLazyMarshaler(controlOnOpenResponse{})

func (msg *controlOnOpenResponse) Marshaler() _bindings.Marshaler {
	return _mcontrolOnOpenResponse
}

type controlSyncResponse struct {
	_ struct{} `fidl:"s,8,0" fidl2:"s,8,0"`
	S int32    `fidl:"0"`
}

var _mcontrolSyncResponse = _bindings.CreateLazyMarshaler(controlSyncResponse{})

func (msg *controlSyncResponse) Marshaler() _bindings.Marshaler {
	return _mcontrolSyncResponse
}

type controlGetAttrResponse struct {
	_          struct{}                 `fidl:"s,64,0" fidl2:"s,64,0"`
	S          int32                    `fidl:"0"`
	Attributes fuchsiaio.NodeAttributes `fidl:"8"`
}

var _mcontrolGetAttrResponse = _bindings.CreateLazyMarshaler(controlGetAttrResponse{})

func (msg *controlGetAttrResponse) Marshaler() _bindings.Marshaler {
	return _mcontrolGetAttrResponse
}

type controlSetAttrRequest struct {
	_          struct{}                 `fidl:"s,64,0" fidl2:"s,64,0"`
	Flags      uint32                   `fidl:"0"`
	Attributes fuchsiaio.NodeAttributes `fidl:"8"`
}

var _mcontrolSetAttrRequest = _bindings.CreateLazyMarshaler(controlSetAttrRequest{})

func (msg *controlSetAttrRequest) Marshaler() _bindings.Marshaler {
	return _mcontrolSetAttrRequest
}

type controlSetAttrResponse struct {
	_ struct{} `fidl:"s,8,0" fidl2:"s,8,0"`
	S int32    `fidl:"0"`
}

var _mcontrolSetAttrResponse = _bindings.CreateLazyMarshaler(controlSetAttrResponse{})

func (msg *controlSetAttrResponse) Marshaler() _bindings.Marshaler {
	return _mcontrolSetAttrResponse
}

type controlIoctlRequest struct {
	_       struct{}     `fidl:"s,48,0" fidl2:"s,48,0"`
	Opcode  uint32       `fidl:"0"`
	MaxOut  uint64       `fidl:"8"`
	Handles []_zx.Handle `fidl:"16,2,0" fidl2:"2,0"`
	In      []uint8      `fidl:"32,8192" fidl2:"8192"`
}

var _mcontrolIoctlRequest = _bindings.CreateLazyMarshaler(controlIoctlRequest{})

func (msg *controlIoctlRequest) Marshaler() _bindings.Marshaler {
	return _mcontrolIoctlRequest
}

type controlIoctlResponse struct {
	_       struct{}     `fidl:"s,40,0" fidl2:"s,40,0"`
	S       int32        `fidl:"0"`
	Handles []_zx.Handle `fidl:"8,2,0" fidl2:"2,0"`
	Out     []uint8      `fidl:"24,8192" fidl2:"8192"`
}

var _mcontrolIoctlResponse = _bindings.CreateLazyMarshaler(controlIoctlResponse{})

func (msg *controlIoctlResponse) Marshaler() _bindings.Marshaler {
	return _mcontrolIoctlResponse
}

type controlBindRequest struct {
	_    struct{} `fidl:"s,16,0" fidl2:"s,16,0"`
	Addr []uint8  `fidl:"0,"`
}

var _mcontrolBindRequest = _bindings.CreateLazyMarshaler(controlBindRequest{})

func (msg *controlBindRequest) Marshaler() _bindings.Marshaler {
	return _mcontrolBindRequest
}

type controlBindResponse struct {
	_    struct{} `fidl:"s,8,0" fidl2:"s,8,0"`
	Code int16    `fidl:"0"`
}

var _mcontrolBindResponse = _bindings.CreateLazyMarshaler(controlBindResponse{})

func (msg *controlBindResponse) Marshaler() _bindings.Marshaler {
	return _mcontrolBindResponse
}

type controlConnectRequest struct {
	_    struct{} `fidl:"s,16,0" fidl2:"s,16,0"`
	Addr []uint8  `fidl:"0,"`
}

var _mcontrolConnectRequest = _bindings.CreateLazyMarshaler(controlConnectRequest{})

func (msg *controlConnectRequest) Marshaler() _bindings.Marshaler {
	return _mcontrolConnectRequest
}

type controlConnectResponse struct {
	_    struct{} `fidl:"s,8,0" fidl2:"s,8,0"`
	Code int16    `fidl:"0"`
}

var _mcontrolConnectResponse = _bindings.CreateLazyMarshaler(controlConnectResponse{})

func (msg *controlConnectResponse) Marshaler() _bindings.Marshaler {
	return _mcontrolConnectResponse
}

type controlListenRequest struct {
	_       struct{} `fidl:"s,8,0" fidl2:"s,8,0"`
	Backlog int16    `fidl:"0"`
}

var _mcontrolListenRequest = _bindings.CreateLazyMarshaler(controlListenRequest{})

func (msg *controlListenRequest) Marshaler() _bindings.Marshaler {
	return _mcontrolListenRequest
}

type controlListenResponse struct {
	_    struct{} `fidl:"s,8,0" fidl2:"s,8,0"`
	Code int16    `fidl:"0"`
}

var _mcontrolListenResponse = _bindings.CreateLazyMarshaler(controlListenResponse{})

func (msg *controlListenResponse) Marshaler() _bindings.Marshaler {
	return _mcontrolListenResponse
}

type controlAcceptRequest struct {
	_     struct{} `fidl:"s,8,0" fidl2:"s,8,0"`
	Flags int16    `fidl:"0"`
}

var _mcontrolAcceptRequest = _bindings.CreateLazyMarshaler(controlAcceptRequest{})

func (msg *controlAcceptRequest) Marshaler() _bindings.Marshaler {
	return _mcontrolAcceptRequest
}

type controlAcceptResponse struct {
	_    struct{}         `fidl:"s,8,0" fidl2:"s,8,0"`
	Code int16            `fidl:"0"`
	S    ControlInterface `fidl:"4"`
}

var _mcontrolAcceptResponse = _bindings.CreateLazyMarshaler(controlAcceptResponse{})

func (msg *controlAcceptResponse) Marshaler() _bindings.Marshaler {
	return _mcontrolAcceptResponse
}

type controlGetSockNameResponse struct {
	_    struct{} `fidl:"s,24,0" fidl2:"s,24,0"`
	Code int16    `fidl:"0"`
	Addr []uint8  `fidl:"8,"`
}

var _mcontrolGetSockNameResponse = _bindings.CreateLazyMarshaler(controlGetSockNameResponse{})

func (msg *controlGetSockNameResponse) Marshaler() _bindings.Marshaler {
	return _mcontrolGetSockNameResponse
}

type controlGetPeerNameResponse struct {
	_    struct{} `fidl:"s,24,0" fidl2:"s,24,0"`
	Code int16    `fidl:"0"`
	Addr []uint8  `fidl:"8,"`
}

var _mcontrolGetPeerNameResponse = _bindings.CreateLazyMarshaler(controlGetPeerNameResponse{})

func (msg *controlGetPeerNameResponse) Marshaler() _bindings.Marshaler {
	return _mcontrolGetPeerNameResponse
}

type controlSetSockOptRequest struct {
	_       struct{} `fidl:"s,24,0" fidl2:"s,24,0"`
	Level   int16    `fidl:"0"`
	Optname int16    `fidl:"2"`
	Optval  []uint8  `fidl:"8,"`
}

var _mcontrolSetSockOptRequest = _bindings.CreateLazyMarshaler(controlSetSockOptRequest{})

func (msg *controlSetSockOptRequest) Marshaler() _bindings.Marshaler {
	return _mcontrolSetSockOptRequest
}

type controlSetSockOptResponse struct {
	_    struct{} `fidl:"s,8,0" fidl2:"s,8,0"`
	Code int16    `fidl:"0"`
}

var _mcontrolSetSockOptResponse = _bindings.CreateLazyMarshaler(controlSetSockOptResponse{})

func (msg *controlSetSockOptResponse) Marshaler() _bindings.Marshaler {
	return _mcontrolSetSockOptResponse
}

type controlGetSockOptRequest struct {
	_       struct{} `fidl:"s,8,0" fidl2:"s,8,0"`
	Level   int16    `fidl:"0"`
	Optname int16    `fidl:"2"`
}

var _mcontrolGetSockOptRequest = _bindings.CreateLazyMarshaler(controlGetSockOptRequest{})

func (msg *controlGetSockOptRequest) Marshaler() _bindings.Marshaler {
	return _mcontrolGetSockOptRequest
}

type controlGetSockOptResponse struct {
	_      struct{} `fidl:"s,24,0" fidl2:"s,24,0"`
	Code   int16    `fidl:"0"`
	Optval []uint8  `fidl:"8,"`
}

var _mcontrolGetSockOptResponse = _bindings.CreateLazyMarshaler(controlGetSockOptResponse{})

func (msg *controlGetSockOptResponse) Marshaler() _bindings.Marshaler {
	return _mcontrolGetSockOptResponse
}

type controlIoctlPosixRequest struct {
	_   struct{} `fidl:"s,24,0" fidl2:"s,24,0"`
	Req int16    `fidl:"0"`
	In  []uint8  `fidl:"8,"`
}

var _mcontrolIoctlPosixRequest = _bindings.CreateLazyMarshaler(controlIoctlPosixRequest{})

func (msg *controlIoctlPosixRequest) Marshaler() _bindings.Marshaler {
	return _mcontrolIoctlPosixRequest
}

type controlIoctlPosixResponse struct {
	_    struct{} `fidl:"s,24,0" fidl2:"s,24,0"`
	Code int16    `fidl:"0"`
	Out  []uint8  `fidl:"8,"`
}

var _mcontrolIoctlPosixResponse = _bindings.CreateLazyMarshaler(controlIoctlPosixResponse{})

func (msg *controlIoctlPosixResponse) Marshaler() _bindings.Marshaler {
	return _mcontrolIoctlPosixResponse
}

type ControlInterface _bindings.ChannelProxy

// Create another connection to the same remote object.
//
// `flags` may be any of:
//
// - `OPEN_RIGHT_*`
// - `OPEN_FLAG_APPEND`
// - `OPEN_FLAG_NO_REMOTE`
// - `OPEN_FLAG_DESCRIBE`
// - `CLONE_FLAG_SAME_RIGHTS`
//
// All other flags are ignored.
//
// The `OPEN_RIGHT_*` bits in `flags` request corresponding rights over the resulting
// cloned object.
// The cloned object must have rights less than or equal to the original object.
// Alternatively, pass `CLONE_FLAG_SAME_RIGHTS` to inherit the rights on the source connection.
// It is invalid to pass any of the `OPEN_RIGHT_*` flags together with
// `CLONE_FLAG_SAME_RIGHTS`.
func (p *ControlInterface) Clone(flags uint32, object fuchsiaio.NodeInterfaceRequest) error {
	req_ := &controlCloneRequest{
		Flags:  flags,
		Object: object,
	}
	err := ((*_bindings.ChannelProxy)(p)).Send(ControlCloneGenOrdinal, req_)
	return err
}

// Terminates connection with object.
//
// This method does not require any rights.
func (p *ControlInterface) Close() (int32, error) {
	var req_ _bindings.Message
	resp_ := &controlCloseResponse{}
	err := ((*_bindings.ChannelProxy)(p)).Call(ControlCloseGenOrdinal, req_, resp_, ControlCloseOrdinal, ControlCloseGenOrdinal)
	return resp_.S, err
}

// Returns extra information about the type of the object.
// If the `Describe` operation fails, the connection is closed.
//
// This method does not require any rights.
func (p *ControlInterface) Describe() (fuchsiaio.NodeInfo, error) {
	var req_ _bindings.Message
	resp_ := &controlDescribeResponse{}
	err := ((*_bindings.ChannelProxy)(p)).Call(ControlDescribeGenOrdinal, req_, resp_, ControlDescribeOrdinal, ControlDescribeGenOrdinal)
	return resp_.Info, err
}

// An event produced eagerly by a FIDL server if requested by `OPEN_FLAG_DESCRIBE`.
//
// Indicates the success or failure of the open operation, and optionally describes the
// object. If the status is `ZX_OK`, `info` contains descriptive information about the object
// (the same as would be returned by `Describe`).
func (p *ControlInterface) ExpectOnOpen() (int32, *fuchsiaio.NodeInfo, error) {
	resp_ := &controlOnOpenResponse{}
	err := ((*_bindings.ChannelProxy)(p)).Recv(ControlOnOpenOrdinal, resp_, ControlOnOpenGenOrdinal)
	return resp_.S, resp_.Info, err
}

// Synchronizes updates to the node to the underlying media, if it exists.
//
// This method does not require any rights.
func (p *ControlInterface) Sync() (int32, error) {
	var req_ _bindings.Message
	resp_ := &controlSyncResponse{}
	err := ((*_bindings.ChannelProxy)(p)).Call(ControlSyncGenOrdinal, req_, resp_, ControlSyncOrdinal, ControlSyncGenOrdinal)
	return resp_.S, err
}

// Acquires information about the node.
//
// This method does not require any rights.
func (p *ControlInterface) GetAttr() (int32, fuchsiaio.NodeAttributes, error) {
	var req_ _bindings.Message
	resp_ := &controlGetAttrResponse{}
	err := ((*_bindings.ChannelProxy)(p)).Call(ControlGetAttrGenOrdinal, req_, resp_, ControlGetAttrOrdinal, ControlGetAttrGenOrdinal)
	return resp_.S, resp_.Attributes, err
}

// Updates information about the node.
// `flags` may be any of `NODE_ATTRIBUTE_FLAG_*`.
//
// This method requires following rights: `OPEN_RIGHT_WRITABLE`.
func (p *ControlInterface) SetAttr(flags uint32, attributes fuchsiaio.NodeAttributes) (int32, error) {
	req_ := &controlSetAttrRequest{
		Flags:      flags,
		Attributes: attributes,
	}
	resp_ := &controlSetAttrResponse{}
	err := ((*_bindings.ChannelProxy)(p)).Call(ControlSetAttrGenOrdinal, req_, resp_, ControlSetAttrOrdinal, ControlSetAttrGenOrdinal)
	return resp_.S, err
}

// Deprecated. Only for use with compatibility with devhost.
func (p *ControlInterface) Ioctl(opcode uint32, maxOut uint64, handles []_zx.Handle, in []uint8) (int32, []_zx.Handle, []uint8, error) {
	req_ := &controlIoctlRequest{
		Opcode:  opcode,
		MaxOut:  maxOut,
		Handles: handles,
		In:      in,
	}
	resp_ := &controlIoctlResponse{}
	err := ((*_bindings.ChannelProxy)(p)).Call(ControlIoctlGenOrdinal, req_, resp_, ControlIoctlOrdinal, ControlIoctlGenOrdinal)
	return resp_.S, resp_.Handles, resp_.Out, err
}

// Sets the local address used for the socket.
func (p *ControlInterface) Bind(addr []uint8) (int16, error) {
	req_ := &controlBindRequest{
		Addr: addr,
	}
	resp_ := &controlBindResponse{}
	err := ((*_bindings.ChannelProxy)(p)).Call(ControlBindGenOrdinal, req_, resp_, ControlBindOrdinal, ControlBindGenOrdinal)
	return resp_.Code, err
}

// Initiates a connection to a network endpoint.
func (p *ControlInterface) Connect(addr []uint8) (int16, error) {
	req_ := &controlConnectRequest{
		Addr: addr,
	}
	resp_ := &controlConnectResponse{}
	err := ((*_bindings.ChannelProxy)(p)).Call(ControlConnectGenOrdinal, req_, resp_, ControlConnectOrdinal, ControlConnectGenOrdinal)
	return resp_.Code, err
}

// Begin listening for new connections from network endpoints. At most `backlog` connections
// will be buffered.
func (p *ControlInterface) Listen(backlog int16) (int16, error) {
	req_ := &controlListenRequest{
		Backlog: backlog,
	}
	resp_ := &controlListenResponse{}
	err := ((*_bindings.ChannelProxy)(p)).Call(ControlListenGenOrdinal, req_, resp_, ControlListenOrdinal, ControlListenGenOrdinal)
	return resp_.Code, err
}

// Accepts an incoming connection from a network endpoint.
func (p *ControlInterface) Accept(flags int16) (int16, ControlInterface, error) {
	req_ := &controlAcceptRequest{
		Flags: flags,
	}
	resp_ := &controlAcceptResponse{}
	err := ((*_bindings.ChannelProxy)(p)).Call(ControlAcceptGenOrdinal, req_, resp_, ControlAcceptOrdinal, ControlAcceptGenOrdinal)
	return resp_.Code, resp_.S, err
}

// Retrieves the local socket address.
func (p *ControlInterface) GetSockName() (int16, []uint8, error) {
	var req_ _bindings.Message
	resp_ := &controlGetSockNameResponse{}
	err := ((*_bindings.ChannelProxy)(p)).Call(ControlGetSockNameGenOrdinal, req_, resp_, ControlGetSockNameOrdinal, ControlGetSockNameGenOrdinal)
	return resp_.Code, resp_.Addr, err
}

// Retrieves the remote socket address.
func (p *ControlInterface) GetPeerName() (int16, []uint8, error) {
	var req_ _bindings.Message
	resp_ := &controlGetPeerNameResponse{}
	err := ((*_bindings.ChannelProxy)(p)).Call(ControlGetPeerNameGenOrdinal, req_, resp_, ControlGetPeerNameOrdinal, ControlGetPeerNameGenOrdinal)
	return resp_.Code, resp_.Addr, err
}

// Sets a socket option. TODO(NET-1699): link to description of supported socket options.
func (p *ControlInterface) SetSockOpt(level int16, optname int16, optval []uint8) (int16, error) {
	req_ := &controlSetSockOptRequest{
		Level:   level,
		Optname: optname,
		Optval:  optval,
	}
	resp_ := &controlSetSockOptResponse{}
	err := ((*_bindings.ChannelProxy)(p)).Call(ControlSetSockOptGenOrdinal, req_, resp_, ControlSetSockOptOrdinal, ControlSetSockOptGenOrdinal)
	return resp_.Code, err
}

// Retrieves the current value of a socket option.
func (p *ControlInterface) GetSockOpt(level int16, optname int16) (int16, []uint8, error) {
	req_ := &controlGetSockOptRequest{
		Level:   level,
		Optname: optname,
	}
	resp_ := &controlGetSockOptResponse{}
	err := ((*_bindings.ChannelProxy)(p)).Call(ControlGetSockOptGenOrdinal, req_, resp_, ControlGetSockOptOrdinal, ControlGetSockOptGenOrdinal)
	return resp_.Code, resp_.Optval, err
}

// Runs operations (e.g., get the receive timestamp of the last packet) on the socket.
func (p *ControlInterface) IoctlPosix(req int16, in []uint8) (int16, []uint8, error) {
	req_ := &controlIoctlPosixRequest{
		Req: req,
		In:  in,
	}
	resp_ := &controlIoctlPosixResponse{}
	err := ((*_bindings.ChannelProxy)(p)).Call(ControlIoctlPosixGenOrdinal, req_, resp_, ControlIoctlPosixOrdinal, ControlIoctlPosixGenOrdinal)
	return resp_.Code, resp_.Out, err
}

// The control plane for a network socket.
//
// Once a socket has been retrieved from a `Provider`, this interface is then used to further
// configure and use the socket. This interface is essentially POSIX. Its implementation must
// support Linux-specific arguments to {Get,Set}SockOpt.
//
// *Warning:* This protocol is not yet ready for direct use by clients. Instead, clients should
// use the BSD sockets API to interact with sockets. We plan to change this protocol substantially
// and clients that couple directly to this protocol will make those changes more difficult.
type Control interface {
	// Create another connection to the same remote object.
	//
	// `flags` may be any of:
	//
	// - `OPEN_RIGHT_*`
	// - `OPEN_FLAG_APPEND`
	// - `OPEN_FLAG_NO_REMOTE`
	// - `OPEN_FLAG_DESCRIBE`
	// - `CLONE_FLAG_SAME_RIGHTS`
	//
	// All other flags are ignored.
	//
	// The `OPEN_RIGHT_*` bits in `flags` request corresponding rights over the resulting
	// cloned object.
	// The cloned object must have rights less than or equal to the original object.
	// Alternatively, pass `CLONE_FLAG_SAME_RIGHTS` to inherit the rights on the source connection.
	// It is invalid to pass any of the `OPEN_RIGHT_*` flags together with
	// `CLONE_FLAG_SAME_RIGHTS`.
	Clone(flags uint32, object fuchsiaio.NodeInterfaceRequest) error
	// Terminates connection with object.
	//
	// This method does not require any rights.
	Close() (int32, error)
	// Returns extra information about the type of the object.
	// If the `Describe` operation fails, the connection is closed.
	//
	// This method does not require any rights.
	Describe() (fuchsiaio.NodeInfo, error)
	// An event produced eagerly by a FIDL server if requested by `OPEN_FLAG_DESCRIBE`.
	//
	// Indicates the success or failure of the open operation, and optionally describes the
	// object. If the status is `ZX_OK`, `info` contains descriptive information about the object
	// (the same as would be returned by `Describe`).
	// Synchronizes updates to the node to the underlying media, if it exists.
	//
	// This method does not require any rights.
	Sync() (int32, error)
	// Acquires information about the node.
	//
	// This method does not require any rights.
	GetAttr() (int32, fuchsiaio.NodeAttributes, error)
	// Updates information about the node.
	// `flags` may be any of `NODE_ATTRIBUTE_FLAG_*`.
	//
	// This method requires following rights: `OPEN_RIGHT_WRITABLE`.
	SetAttr(flags uint32, attributes fuchsiaio.NodeAttributes) (int32, error)
	// Deprecated. Only for use with compatibility with devhost.
	Ioctl(opcode uint32, maxOut uint64, handles []_zx.Handle, in []uint8) (int32, []_zx.Handle, []uint8, error)
	// Sets the local address used for the socket.
	Bind(addr []uint8) (int16, error)
	// Initiates a connection to a network endpoint.
	Connect(addr []uint8) (int16, error)
	// Begin listening for new connections from network endpoints. At most `backlog` connections
	// will be buffered.
	Listen(backlog int16) (int16, error)
	// Accepts an incoming connection from a network endpoint.
	Accept(flags int16) (int16, ControlInterface, error)
	// Retrieves the local socket address.
	GetSockName() (int16, []uint8, error)
	// Retrieves the remote socket address.
	GetPeerName() (int16, []uint8, error)
	// Sets a socket option. TODO(NET-1699): link to description of supported socket options.
	SetSockOpt(level int16, optname int16, optval []uint8) (int16, error)
	// Retrieves the current value of a socket option.
	GetSockOpt(level int16, optname int16) (int16, []uint8, error)
	// Runs operations (e.g., get the receive timestamp of the last packet) on the socket.
	IoctlPosix(req int16, in []uint8) (int16, []uint8, error)
}

type ControlTransitionalBase struct{}

type ControlInterfaceRequest _bindings.InterfaceRequest

func NewControlInterfaceRequest() (ControlInterfaceRequest, *ControlInterface, error) {
	req, cli, err := _bindings.NewInterfaceRequest()
	return ControlInterfaceRequest(req), (*ControlInterface)(cli), err
}

type ControlStub struct {
	Impl Control
}

func (s_ *ControlStub) DispatchImpl(ordinal_ uint64, data_ []byte, handles_ []_zx.Handle) (_bindings.Message, bool, error) {
	switch ordinal_ {
	case ControlCloneOrdinal:
		fallthrough
	case ControlCloneGenOrdinal:
		in_ := controlCloneRequest{}
		if _, _, err_ := _bindings.Unmarshal(data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		err_ := s_.Impl.Clone(in_.Flags, in_.Object)
		return nil, false, err_
	case ControlCloseOrdinal:
		fallthrough
	case ControlCloseGenOrdinal:
		s, err_ := s_.Impl.Close()
		out_ := controlCloseResponse{}
		out_.S = s
		return &out_, true, err_
	case ControlDescribeOrdinal:
		fallthrough
	case ControlDescribeGenOrdinal:
		info, err_ := s_.Impl.Describe()
		out_ := controlDescribeResponse{}
		out_.Info = info
		return &out_, true, err_
	case ControlSyncOrdinal:
		fallthrough
	case ControlSyncGenOrdinal:
		s, err_ := s_.Impl.Sync()
		out_ := controlSyncResponse{}
		out_.S = s
		return &out_, true, err_
	case ControlGetAttrOrdinal:
		fallthrough
	case ControlGetAttrGenOrdinal:
		s, attributes, err_ := s_.Impl.GetAttr()
		out_ := controlGetAttrResponse{}
		out_.S = s
		out_.Attributes = attributes
		return &out_, true, err_
	case ControlSetAttrOrdinal:
		fallthrough
	case ControlSetAttrGenOrdinal:
		in_ := controlSetAttrRequest{}
		if _, _, err_ := _bindings.Unmarshal(data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		s, err_ := s_.Impl.SetAttr(in_.Flags, in_.Attributes)
		out_ := controlSetAttrResponse{}
		out_.S = s
		return &out_, true, err_
	case ControlIoctlOrdinal:
		fallthrough
	case ControlIoctlGenOrdinal:
		in_ := controlIoctlRequest{}
		if _, _, err_ := _bindings.Unmarshal(data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		s, handles, out, err_ := s_.Impl.Ioctl(in_.Opcode, in_.MaxOut, in_.Handles, in_.In)
		out_ := controlIoctlResponse{}
		out_.S = s
		out_.Handles = handles
		out_.Out = out
		return &out_, true, err_
	case ControlBindOrdinal:
		fallthrough
	case ControlBindGenOrdinal:
		in_ := controlBindRequest{}
		if _, _, err_ := _bindings.Unmarshal(data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		code, err_ := s_.Impl.Bind(in_.Addr)
		out_ := controlBindResponse{}
		out_.Code = code
		return &out_, true, err_
	case ControlConnectOrdinal:
		fallthrough
	case ControlConnectGenOrdinal:
		in_ := controlConnectRequest{}
		if _, _, err_ := _bindings.Unmarshal(data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		code, err_ := s_.Impl.Connect(in_.Addr)
		out_ := controlConnectResponse{}
		out_.Code = code
		return &out_, true, err_
	case ControlListenOrdinal:
		fallthrough
	case ControlListenGenOrdinal:
		in_ := controlListenRequest{}
		if _, _, err_ := _bindings.Unmarshal(data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		code, err_ := s_.Impl.Listen(in_.Backlog)
		out_ := controlListenResponse{}
		out_.Code = code
		return &out_, true, err_
	case ControlAcceptOrdinal:
		fallthrough
	case ControlAcceptGenOrdinal:
		in_ := controlAcceptRequest{}
		if _, _, err_ := _bindings.Unmarshal(data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		code, s, err_ := s_.Impl.Accept(in_.Flags)
		out_ := controlAcceptResponse{}
		out_.Code = code
		out_.S = s
		return &out_, true, err_
	case ControlGetSockNameOrdinal:
		fallthrough
	case ControlGetSockNameGenOrdinal:
		code, addr, err_ := s_.Impl.GetSockName()
		out_ := controlGetSockNameResponse{}
		out_.Code = code
		out_.Addr = addr
		return &out_, true, err_
	case ControlGetPeerNameOrdinal:
		fallthrough
	case ControlGetPeerNameGenOrdinal:
		code, addr, err_ := s_.Impl.GetPeerName()
		out_ := controlGetPeerNameResponse{}
		out_.Code = code
		out_.Addr = addr
		return &out_, true, err_
	case ControlSetSockOptOrdinal:
		fallthrough
	case ControlSetSockOptGenOrdinal:
		in_ := controlSetSockOptRequest{}
		if _, _, err_ := _bindings.Unmarshal(data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		code, err_ := s_.Impl.SetSockOpt(in_.Level, in_.Optname, in_.Optval)
		out_ := controlSetSockOptResponse{}
		out_.Code = code
		return &out_, true, err_
	case ControlGetSockOptOrdinal:
		fallthrough
	case ControlGetSockOptGenOrdinal:
		in_ := controlGetSockOptRequest{}
		if _, _, err_ := _bindings.Unmarshal(data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		code, optval, err_ := s_.Impl.GetSockOpt(in_.Level, in_.Optname)
		out_ := controlGetSockOptResponse{}
		out_.Code = code
		out_.Optval = optval
		return &out_, true, err_
	case ControlIoctlPosixOrdinal:
		fallthrough
	case ControlIoctlPosixGenOrdinal:
		in_ := controlIoctlPosixRequest{}
		if _, _, err_ := _bindings.Unmarshal(data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		code, out, err_ := s_.Impl.IoctlPosix(in_.Req, in_.In)
		out_ := controlIoctlPosixResponse{}
		out_.Code = code
		out_.Out = out
		return &out_, true, err_
	}
	return nil, false, _bindings.ErrUnknownOrdinal
}

type ControlService struct {
	_bindings.BindingSet
}

func (s *ControlService) Add(impl Control, c _zx.Channel, onError func(error)) (_bindings.BindingKey, error) {
	return s.BindingSet.Add(&ControlStub{Impl: impl}, c, onError)
}

func (s *ControlService) EventProxyFor(key _bindings.BindingKey) (*ControlEventProxy, bool) {
	pxy, err := s.BindingSet.ProxyFor(key)
	return (*ControlEventProxy)(pxy), err
}

type ControlEventProxy _bindings.ChannelProxy

func (p *ControlEventProxy) OnOpen(s int32, info *fuchsiaio.NodeInfo) error {
	event_ := &controlOnOpenResponse{
		S:    s,
		Info: info,
	}
	return ((*_bindings.ChannelProxy)(p)).Send(ControlOnOpenGenOrdinal, event_)
}

const (
	ProviderSocketOrdinal    uint64 = 0x4d07378200000000
	ProviderSocketGenOrdinal uint64 = 0x3c53fd7d5afacab8
)

type providerSocketRequest struct {
	_        struct{} `fidl:"s,8,0" fidl2:"s,8,0"`
	Domain   int16    `fidl:"0"`
	Type     int16    `fidl:"2"`
	Protocol int16    `fidl:"4"`
}

var _mproviderSocketRequest = _bindings.CreateLazyMarshaler(providerSocketRequest{})

func (msg *providerSocketRequest) Marshaler() _bindings.Marshaler {
	return _mproviderSocketRequest
}

type providerSocketResponse struct {
	_    struct{}         `fidl:"s,8,0" fidl2:"s,8,0"`
	Code int16            `fidl:"0"`
	S    ControlInterface `fidl:"4"`
}

var _mproviderSocketResponse = _bindings.CreateLazyMarshaler(providerSocketResponse{})

func (msg *providerSocketResponse) Marshaler() _bindings.Marshaler {
	return _mproviderSocketResponse
}

type ProviderInterface _bindings.ChannelProxy

// Requests a socket with the specified parameters. Values for `code` are defined in
// errno.h.
func (p *ProviderInterface) Socket(domain int16, type_ int16, protocol int16) (int16, ControlInterface, error) {
	req_ := &providerSocketRequest{
		Domain:   domain,
		Type:     type_,
		Protocol: protocol,
	}
	resp_ := &providerSocketResponse{}
	err := ((*_bindings.ChannelProxy)(p)).Call(ProviderSocketGenOrdinal, req_, resp_, ProviderSocketOrdinal, ProviderSocketGenOrdinal)
	return resp_.Code, resp_.S, err
}

// Provider implements the POSIX sockets API.
type Provider interface {
	// Requests a socket with the specified parameters. Values for `code` are defined in
	// errno.h.
	Socket(domain int16, type_ int16, protocol int16) (int16, ControlInterface, error)
}

type ProviderTransitionalBase struct{}

type ProviderInterfaceRequest _bindings.InterfaceRequest

func NewProviderInterfaceRequest() (ProviderInterfaceRequest, *ProviderInterface, error) {
	req, cli, err := _bindings.NewInterfaceRequest()
	return ProviderInterfaceRequest(req), (*ProviderInterface)(cli), err
}

// Implements ServiceRequest.
func (_ ProviderInterfaceRequest) Name() string {
	return "fuchsia.posix.socket.Provider"
}
func (c ProviderInterfaceRequest) ToChannel() _zx.Channel {
	return c.Channel
}

const ProviderName = "fuchsia.posix.socket.Provider"

type ProviderStub struct {
	Impl Provider
}

func (s_ *ProviderStub) DispatchImpl(ordinal_ uint64, data_ []byte, handles_ []_zx.Handle) (_bindings.Message, bool, error) {
	switch ordinal_ {
	case ProviderSocketOrdinal:
		fallthrough
	case ProviderSocketGenOrdinal:
		in_ := providerSocketRequest{}
		if _, _, err_ := _bindings.Unmarshal(data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		code, s, err_ := s_.Impl.Socket(in_.Domain, in_.Type, in_.Protocol)
		out_ := providerSocketResponse{}
		out_.Code = code
		out_.S = s
		return &out_, true, err_
	}
	return nil, false, _bindings.ErrUnknownOrdinal
}

type ProviderService struct {
	_bindings.BindingSet
}

func (s *ProviderService) Add(impl Provider, c _zx.Channel, onError func(error)) (_bindings.BindingKey, error) {
	return s.BindingSet.Add(&ProviderStub{Impl: impl}, c, onError)
}

func (s *ProviderService) EventProxyFor(key _bindings.BindingKey) (*ProviderEventProxy, bool) {
	pxy, err := s.BindingSet.ProxyFor(key)
	return (*ProviderEventProxy)(pxy), err
}

type ProviderEventProxy _bindings.ChannelProxy
