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
	ControlCloneOrdinal           uint64 = 0x17fe6a4c00000000
	ControlCloneGenOrdinal        uint64 = 0x5a61678f293ce16f
	ControlCloseOrdinal           uint64 = 0x52b9568700000000
	ControlCloseGenOrdinal        uint64 = 0x5309c5bd1c33dc44
	ControlDescribeOrdinal        uint64 = 0x1f62df5e00000000
	ControlDescribeGenOrdinal     uint64 = 0xffcec215078dea0
	ControlOnOpenOrdinal          uint64 = 0x4700a7bd00000000
	ControlOnOpenGenOrdinal       uint64 = 0x7fc7bbb1dbfd1972
	ControlSyncOrdinal            uint64 = 0x62423faa00000000
	ControlSyncGenOrdinal         uint64 = 0x189d88326c18b519
	ControlGetAttrOrdinal         uint64 = 0x4585e7c800000000
	ControlGetAttrGenOrdinal      uint64 = 0x78985e216314dafd
	ControlSetAttrOrdinal         uint64 = 0xbd5559a00000000
	ControlSetAttrGenOrdinal      uint64 = 0x4186c0f40d938f46
	ControlNodeGetFlagsOrdinal    uint64 = 0x3c24c22300000000
	ControlNodeGetFlagsGenOrdinal uint64 = 0x5b88fffb8eda3aa1
	ControlNodeSetFlagsOrdinal    uint64 = 0x46940c1600000000
	ControlNodeSetFlagsGenOrdinal uint64 = 0x5295b76c71fde733
	ControlBindOrdinal            uint64 = 0x147441ed00000000
	ControlBindGenOrdinal         uint64 = 0x369838aa5347aa8f
	ControlConnectOrdinal         uint64 = 0x237ed33800000000
	ControlConnectGenOrdinal      uint64 = 0x1138f666cb3655b1
	ControlListenOrdinal          uint64 = 0x2e63628600000000
	ControlListenGenOrdinal       uint64 = 0xa860257383d5651
	ControlAcceptOrdinal          uint64 = 0x11ed297300000000
	ControlAcceptGenOrdinal       uint64 = 0x17921a9ebebb7ba0
	ControlGetSockNameOrdinal     uint64 = 0x63c1368200000000
	ControlGetSockNameGenOrdinal  uint64 = 0x6f68e0f0d72c2d1d
	ControlGetPeerNameOrdinal     uint64 = 0x58787bb600000000
	ControlGetPeerNameGenOrdinal  uint64 = 0x555a019c03d9820d
	ControlSetSockOptOrdinal      uint64 = 0x4ba217a700000000
	ControlSetSockOptGenOrdinal   uint64 = 0x24e784a5e281b466
	ControlGetSockOptOrdinal      uint64 = 0x3685367800000000
	ControlGetSockOptGenOrdinal   uint64 = 0x66298180e94aa6b4
)

type controlCloneRequest struct {
	_      struct{}                       `fidl:"s,8,0" fidl_size_v1:"8" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"0"`
	Flags  uint32                         `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Object fuchsiaio.NodeInterfaceRequest `fidl:"4,0" fidl_offset_v1:"4" fidl_offset_v1_no_ee:"4"`
}

var _mcontrolCloneRequest = _bindings.CreateLazyMarshaler(controlCloneRequest{})

func (msg *controlCloneRequest) Marshaler() _bindings.Marshaler {
	return _mcontrolCloneRequest
}

type controlCloseResponse struct {
	_ struct{} `fidl:"s,8,0" fidl_size_v1:"8" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"0"`
	S int32    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mcontrolCloseResponse = _bindings.CreateLazyMarshaler(controlCloseResponse{})

func (msg *controlCloseResponse) Marshaler() _bindings.Marshaler {
	return _mcontrolCloseResponse
}

type controlDescribeResponse struct {
	_    struct{}           `fidl:"s,32,0" fidl_size_v1:"24" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"0"`
	Info fuchsiaio.NodeInfo `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mcontrolDescribeResponse = _bindings.CreateLazyMarshaler(controlDescribeResponse{})

func (msg *controlDescribeResponse) Marshaler() _bindings.Marshaler {
	return _mcontrolDescribeResponse
}

type controlOnOpenResponse struct {
	_    struct{}            `fidl:"s,16,0" fidl_size_v1:"32" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"32" fidl_alignment_v1_no_ee:"0"`
	S    int32               `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Info *fuchsiaio.NodeInfo `fidl:"8" fidl_offset_v1:"8" fidl_offset_v1_no_ee:"8"`
}

var _mcontrolOnOpenResponse = _bindings.CreateLazyMarshaler(controlOnOpenResponse{})

func (msg *controlOnOpenResponse) Marshaler() _bindings.Marshaler {
	return _mcontrolOnOpenResponse
}

type controlSyncResponse struct {
	_ struct{} `fidl:"s,8,0" fidl_size_v1:"8" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"0"`
	S int32    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mcontrolSyncResponse = _bindings.CreateLazyMarshaler(controlSyncResponse{})

func (msg *controlSyncResponse) Marshaler() _bindings.Marshaler {
	return _mcontrolSyncResponse
}

type controlGetAttrResponse struct {
	_          struct{}                 `fidl:"s,64,0" fidl_size_v1:"64" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"64" fidl_alignment_v1_no_ee:"0"`
	S          int32                    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Attributes fuchsiaio.NodeAttributes `fidl:"8" fidl_offset_v1:"8" fidl_offset_v1_no_ee:"8"`
}

var _mcontrolGetAttrResponse = _bindings.CreateLazyMarshaler(controlGetAttrResponse{})

func (msg *controlGetAttrResponse) Marshaler() _bindings.Marshaler {
	return _mcontrolGetAttrResponse
}

type controlSetAttrRequest struct {
	_          struct{}                 `fidl:"s,64,0" fidl_size_v1:"64" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"64" fidl_alignment_v1_no_ee:"0"`
	Flags      uint32                   `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Attributes fuchsiaio.NodeAttributes `fidl:"8" fidl_offset_v1:"8" fidl_offset_v1_no_ee:"8"`
}

var _mcontrolSetAttrRequest = _bindings.CreateLazyMarshaler(controlSetAttrRequest{})

func (msg *controlSetAttrRequest) Marshaler() _bindings.Marshaler {
	return _mcontrolSetAttrRequest
}

type controlSetAttrResponse struct {
	_ struct{} `fidl:"s,8,0" fidl_size_v1:"8" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"0"`
	S int32    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mcontrolSetAttrResponse = _bindings.CreateLazyMarshaler(controlSetAttrResponse{})

func (msg *controlSetAttrResponse) Marshaler() _bindings.Marshaler {
	return _mcontrolSetAttrResponse
}

type controlNodeGetFlagsResponse struct {
	_     struct{} `fidl:"s,8,0" fidl_size_v1:"8" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"0"`
	S     int32    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Flags uint32   `fidl:"4" fidl_offset_v1:"4" fidl_offset_v1_no_ee:"4"`
}

var _mcontrolNodeGetFlagsResponse = _bindings.CreateLazyMarshaler(controlNodeGetFlagsResponse{})

func (msg *controlNodeGetFlagsResponse) Marshaler() _bindings.Marshaler {
	return _mcontrolNodeGetFlagsResponse
}

type controlNodeSetFlagsRequest struct {
	_     struct{} `fidl:"s,8,0" fidl_size_v1:"8" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"0"`
	Flags uint32   `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mcontrolNodeSetFlagsRequest = _bindings.CreateLazyMarshaler(controlNodeSetFlagsRequest{})

func (msg *controlNodeSetFlagsRequest) Marshaler() _bindings.Marshaler {
	return _mcontrolNodeSetFlagsRequest
}

type controlNodeSetFlagsResponse struct {
	_ struct{} `fidl:"s,8,0" fidl_size_v1:"8" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"0"`
	S int32    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mcontrolNodeSetFlagsResponse = _bindings.CreateLazyMarshaler(controlNodeSetFlagsResponse{})

func (msg *controlNodeSetFlagsResponse) Marshaler() _bindings.Marshaler {
	return _mcontrolNodeSetFlagsResponse
}

type controlBindRequest struct {
	_    struct{} `fidl:"s,16,0" fidl_size_v1:"16" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"0"`
	Addr []uint8  `fidl:"0,128" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mcontrolBindRequest = _bindings.CreateLazyMarshaler(controlBindRequest{})

func (msg *controlBindRequest) Marshaler() _bindings.Marshaler {
	return _mcontrolBindRequest
}

type controlBindResponse struct {
	_    struct{} `fidl:"s,8,0" fidl_size_v1:"8" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"0"`
	Code int16    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mcontrolBindResponse = _bindings.CreateLazyMarshaler(controlBindResponse{})

func (msg *controlBindResponse) Marshaler() _bindings.Marshaler {
	return _mcontrolBindResponse
}

type controlConnectRequest struct {
	_    struct{} `fidl:"s,16,0" fidl_size_v1:"16" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"0"`
	Addr []uint8  `fidl:"0,128" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mcontrolConnectRequest = _bindings.CreateLazyMarshaler(controlConnectRequest{})

func (msg *controlConnectRequest) Marshaler() _bindings.Marshaler {
	return _mcontrolConnectRequest
}

type controlConnectResponse struct {
	_    struct{} `fidl:"s,8,0" fidl_size_v1:"8" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"0"`
	Code int16    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mcontrolConnectResponse = _bindings.CreateLazyMarshaler(controlConnectResponse{})

func (msg *controlConnectResponse) Marshaler() _bindings.Marshaler {
	return _mcontrolConnectResponse
}

type controlListenRequest struct {
	_       struct{} `fidl:"s,8,0" fidl_size_v1:"8" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"0"`
	Backlog int16    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mcontrolListenRequest = _bindings.CreateLazyMarshaler(controlListenRequest{})

func (msg *controlListenRequest) Marshaler() _bindings.Marshaler {
	return _mcontrolListenRequest
}

type controlListenResponse struct {
	_    struct{} `fidl:"s,8,0" fidl_size_v1:"8" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"0"`
	Code int16    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mcontrolListenResponse = _bindings.CreateLazyMarshaler(controlListenResponse{})

func (msg *controlListenResponse) Marshaler() _bindings.Marshaler {
	return _mcontrolListenResponse
}

type controlAcceptRequest struct {
	_     struct{} `fidl:"s,8,0" fidl_size_v1:"8" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"0"`
	Flags int16    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mcontrolAcceptRequest = _bindings.CreateLazyMarshaler(controlAcceptRequest{})

func (msg *controlAcceptRequest) Marshaler() _bindings.Marshaler {
	return _mcontrolAcceptRequest
}

type controlAcceptResponse struct {
	_    struct{}         `fidl:"s,8,0" fidl_size_v1:"8" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"0"`
	Code int16            `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	S    ControlInterface `fidl:"4" fidl_offset_v1:"4" fidl_offset_v1_no_ee:"4"`
}

var _mcontrolAcceptResponse = _bindings.CreateLazyMarshaler(controlAcceptResponse{})

func (msg *controlAcceptResponse) Marshaler() _bindings.Marshaler {
	return _mcontrolAcceptResponse
}

type controlGetSockNameResponse struct {
	_    struct{} `fidl:"s,24,0" fidl_size_v1:"24" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"0"`
	Code int16    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Addr []uint8  `fidl:"8,128" fidl_offset_v1:"8" fidl_offset_v1_no_ee:"8"`
}

var _mcontrolGetSockNameResponse = _bindings.CreateLazyMarshaler(controlGetSockNameResponse{})

func (msg *controlGetSockNameResponse) Marshaler() _bindings.Marshaler {
	return _mcontrolGetSockNameResponse
}

type controlGetPeerNameResponse struct {
	_    struct{} `fidl:"s,24,0" fidl_size_v1:"24" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"0"`
	Code int16    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Addr []uint8  `fidl:"8,128" fidl_offset_v1:"8" fidl_offset_v1_no_ee:"8"`
}

var _mcontrolGetPeerNameResponse = _bindings.CreateLazyMarshaler(controlGetPeerNameResponse{})

func (msg *controlGetPeerNameResponse) Marshaler() _bindings.Marshaler {
	return _mcontrolGetPeerNameResponse
}

type controlSetSockOptRequest struct {
	_       struct{} `fidl:"s,24,0" fidl_size_v1:"24" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"0"`
	Level   int16    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Optname int16    `fidl:"2" fidl_offset_v1:"2" fidl_offset_v1_no_ee:"2"`
	Optval  []uint8  `fidl:"8,900" fidl_offset_v1:"8" fidl_offset_v1_no_ee:"8"`
}

var _mcontrolSetSockOptRequest = _bindings.CreateLazyMarshaler(controlSetSockOptRequest{})

func (msg *controlSetSockOptRequest) Marshaler() _bindings.Marshaler {
	return _mcontrolSetSockOptRequest
}

type controlSetSockOptResponse struct {
	_    struct{} `fidl:"s,8,0" fidl_size_v1:"8" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"0"`
	Code int16    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mcontrolSetSockOptResponse = _bindings.CreateLazyMarshaler(controlSetSockOptResponse{})

func (msg *controlSetSockOptResponse) Marshaler() _bindings.Marshaler {
	return _mcontrolSetSockOptResponse
}

type controlGetSockOptRequest struct {
	_       struct{} `fidl:"s,8,0" fidl_size_v1:"8" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"0"`
	Level   int16    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Optname int16    `fidl:"2" fidl_offset_v1:"2" fidl_offset_v1_no_ee:"2"`
}

var _mcontrolGetSockOptRequest = _bindings.CreateLazyMarshaler(controlGetSockOptRequest{})

func (msg *controlGetSockOptRequest) Marshaler() _bindings.Marshaler {
	return _mcontrolGetSockOptRequest
}

type controlGetSockOptResponse struct {
	_      struct{} `fidl:"s,24,0" fidl_size_v1:"24" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"0"`
	Code   int16    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Optval []uint8  `fidl:"8,900" fidl_offset_v1:"8" fidl_offset_v1_no_ee:"8"`
}

var _mcontrolGetSockOptResponse = _bindings.CreateLazyMarshaler(controlGetSockOptResponse{})

func (msg *controlGetSockOptResponse) Marshaler() _bindings.Marshaler {
	return _mcontrolGetSockOptResponse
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
	err_ := ((*_bindings.ChannelProxy)(p)).Send(ControlCloneGenOrdinal, req_)
	return err_
}

// Terminates connection with object.
//
// This method does not require any rights.
func (p *ControlInterface) Close() (int32, error) {
	var req_ _bindings.Message
	resp_ := &controlCloseResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(ControlCloseGenOrdinal, req_, resp_, ControlCloseOrdinal, ControlCloseGenOrdinal)
	return resp_.S, err_
}

// Returns extra information about the type of the object.
// If the `Describe` operation fails, the connection is closed.
//
// This method does not require any rights.
func (p *ControlInterface) Describe() (fuchsiaio.NodeInfo, error) {
	var req_ _bindings.Message
	resp_ := &controlDescribeResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(ControlDescribeGenOrdinal, req_, resp_, ControlDescribeOrdinal, ControlDescribeGenOrdinal)
	return resp_.Info, err_
}

// An event produced eagerly by a FIDL server if requested by `OPEN_FLAG_DESCRIBE`.
//
// Indicates the success or failure of the open operation, and optionally describes the
// object. If the status is `ZX_OK`, `info` contains descriptive information about the object
// (the same as would be returned by `Describe`).
func (p *ControlInterface) ExpectOnOpen() (int32, *fuchsiaio.NodeInfo, error) {
	resp_ := &controlOnOpenResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Recv(ControlOnOpenOrdinal, resp_, ControlOnOpenGenOrdinal)
	return resp_.S, resp_.Info, err_
}

// Synchronizes updates to the node to the underlying media, if it exists.
//
// This method does not require any rights.
func (p *ControlInterface) Sync() (int32, error) {
	var req_ _bindings.Message
	resp_ := &controlSyncResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(ControlSyncGenOrdinal, req_, resp_, ControlSyncOrdinal, ControlSyncGenOrdinal)
	return resp_.S, err_
}

// Acquires information about the node.
//
// This method does not require any rights.
func (p *ControlInterface) GetAttr() (int32, fuchsiaio.NodeAttributes, error) {
	var req_ _bindings.Message
	resp_ := &controlGetAttrResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(ControlGetAttrGenOrdinal, req_, resp_, ControlGetAttrOrdinal, ControlGetAttrGenOrdinal)
	return resp_.S, resp_.Attributes, err_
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
	err_ := ((*_bindings.ChannelProxy)(p)).Call(ControlSetAttrGenOrdinal, req_, resp_, ControlSetAttrOrdinal, ControlSetAttrGenOrdinal)
	return resp_.S, err_
}

// Acquires the `Directory.Open` rights and flags used to access this file.
//
// This method does not require any rights.
// This method has the same functionality as GetFlags for File and is
// meant as an in-progress replacement.
func (p *ControlInterface) NodeGetFlags() (int32, uint32, error) {
	var req_ _bindings.Message
	resp_ := &controlNodeGetFlagsResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(ControlNodeGetFlagsGenOrdinal, req_, resp_, ControlNodeGetFlagsOrdinal, ControlNodeGetFlagsGenOrdinal)
	return resp_.S, resp_.Flags, err_
}

// Changes the `Directory.Open` flags used to access the file.
// Supported flags which can be turned on / off:
// - `OPEN_FLAG_APPEND`
//
// This method does not require any rights.
// This method has the same functionality as SetFlags for File and is
// meant as an in-progress replacement.
func (p *ControlInterface) NodeSetFlags(flags uint32) (int32, error) {
	req_ := &controlNodeSetFlagsRequest{
		Flags: flags,
	}
	resp_ := &controlNodeSetFlagsResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(ControlNodeSetFlagsGenOrdinal, req_, resp_, ControlNodeSetFlagsOrdinal, ControlNodeSetFlagsGenOrdinal)
	return resp_.S, err_
}

// Sets the local address used for the socket.
func (p *ControlInterface) Bind(addr []uint8) (int16, error) {
	req_ := &controlBindRequest{
		Addr: addr,
	}
	resp_ := &controlBindResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(ControlBindGenOrdinal, req_, resp_, ControlBindOrdinal, ControlBindGenOrdinal)
	return resp_.Code, err_
}

// Initiates a connection to a remote address.
func (p *ControlInterface) Connect(addr []uint8) (int16, error) {
	req_ := &controlConnectRequest{
		Addr: addr,
	}
	resp_ := &controlConnectResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(ControlConnectGenOrdinal, req_, resp_, ControlConnectOrdinal, ControlConnectGenOrdinal)
	return resp_.Code, err_
}

// Begins listening for new incoming connections. At most `backlog` connections will be
// buffered.
func (p *ControlInterface) Listen(backlog int16) (int16, error) {
	req_ := &controlListenRequest{
		Backlog: backlog,
	}
	resp_ := &controlListenResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(ControlListenGenOrdinal, req_, resp_, ControlListenOrdinal, ControlListenGenOrdinal)
	return resp_.Code, err_
}

// Accepts a buffered incoming connection.
func (p *ControlInterface) Accept(flags int16) (int16, ControlInterface, error) {
	req_ := &controlAcceptRequest{
		Flags: flags,
	}
	resp_ := &controlAcceptResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(ControlAcceptGenOrdinal, req_, resp_, ControlAcceptOrdinal, ControlAcceptGenOrdinal)
	return resp_.Code, resp_.S, err_
}

// Retrieves the local socket address.
func (p *ControlInterface) GetSockName() (int16, []uint8, error) {
	var req_ _bindings.Message
	resp_ := &controlGetSockNameResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(ControlGetSockNameGenOrdinal, req_, resp_, ControlGetSockNameOrdinal, ControlGetSockNameGenOrdinal)
	return resp_.Code, resp_.Addr, err_
}

// Retrieves the remote socket address.
func (p *ControlInterface) GetPeerName() (int16, []uint8, error) {
	var req_ _bindings.Message
	resp_ := &controlGetPeerNameResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(ControlGetPeerNameGenOrdinal, req_, resp_, ControlGetPeerNameOrdinal, ControlGetPeerNameGenOrdinal)
	return resp_.Code, resp_.Addr, err_
}

// Sets the value of a socket option.
func (p *ControlInterface) SetSockOpt(level int16, optname int16, optval []uint8) (int16, error) {
	req_ := &controlSetSockOptRequest{
		Level:   level,
		Optname: optname,
		Optval:  optval,
	}
	resp_ := &controlSetSockOptResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(ControlSetSockOptGenOrdinal, req_, resp_, ControlSetSockOptOrdinal, ControlSetSockOptGenOrdinal)
	return resp_.Code, err_
}

// Retrieves the value of a socket option.
func (p *ControlInterface) GetSockOpt(level int16, optname int16) (int16, []uint8, error) {
	req_ := &controlGetSockOptRequest{
		Level:   level,
		Optname: optname,
	}
	resp_ := &controlGetSockOptResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(ControlGetSockOptGenOrdinal, req_, resp_, ControlGetSockOptOrdinal, ControlGetSockOptGenOrdinal)
	return resp_.Code, resp_.Optval, err_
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
	// Acquires the `Directory.Open` rights and flags used to access this file.
	//
	// This method does not require any rights.
	// This method has the same functionality as GetFlags for File and is
	// meant as an in-progress replacement.
	NodeGetFlags() (int32, uint32, error)
	// Changes the `Directory.Open` flags used to access the file.
	// Supported flags which can be turned on / off:
	// - `OPEN_FLAG_APPEND`
	//
	// This method does not require any rights.
	// This method has the same functionality as SetFlags for File and is
	// meant as an in-progress replacement.
	NodeSetFlags(flags uint32) (int32, error)
	// Sets the local address used for the socket.
	Bind(addr []uint8) (int16, error)
	// Initiates a connection to a remote address.
	Connect(addr []uint8) (int16, error)
	// Begins listening for new incoming connections. At most `backlog` connections will be
	// buffered.
	Listen(backlog int16) (int16, error)
	// Accepts a buffered incoming connection.
	Accept(flags int16) (int16, ControlInterface, error)
	// Retrieves the local socket address.
	GetSockName() (int16, []uint8, error)
	// Retrieves the remote socket address.
	GetPeerName() (int16, []uint8, error)
	// Sets the value of a socket option.
	SetSockOpt(level int16, optname int16, optval []uint8) (int16, error)
	// Retrieves the value of a socket option.
	GetSockOpt(level int16, optname int16) (int16, []uint8, error)
}

type ControlCloneWithBindingKey interface {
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
	CloneWithBindingKey(flags uint32, object fuchsiaio.NodeInterfaceRequest, key_ _bindings.BindingKey) error
}
type ControlCloseWithBindingKey interface {
	// Terminates connection with object.
	//
	// This method does not require any rights.
	CloseWithBindingKey(key_ _bindings.BindingKey) (int32, error)
}
type ControlDescribeWithBindingKey interface {
	// Returns extra information about the type of the object.
	// If the `Describe` operation fails, the connection is closed.
	//
	// This method does not require any rights.
	DescribeWithBindingKey(key_ _bindings.BindingKey) (fuchsiaio.NodeInfo, error)
}
type ControlSyncWithBindingKey interface {
	// Synchronizes updates to the node to the underlying media, if it exists.
	//
	// This method does not require any rights.
	SyncWithBindingKey(key_ _bindings.BindingKey) (int32, error)
}
type ControlGetAttrWithBindingKey interface {
	// Acquires information about the node.
	//
	// This method does not require any rights.
	GetAttrWithBindingKey(key_ _bindings.BindingKey) (int32, fuchsiaio.NodeAttributes, error)
}
type ControlSetAttrWithBindingKey interface {
	// Updates information about the node.
	// `flags` may be any of `NODE_ATTRIBUTE_FLAG_*`.
	//
	// This method requires following rights: `OPEN_RIGHT_WRITABLE`.
	SetAttrWithBindingKey(flags uint32, attributes fuchsiaio.NodeAttributes, key_ _bindings.BindingKey) (int32, error)
}
type ControlNodeGetFlagsWithBindingKey interface {
	// Acquires the `Directory.Open` rights and flags used to access this file.
	//
	// This method does not require any rights.
	// This method has the same functionality as GetFlags for File and is
	// meant as an in-progress replacement.
	NodeGetFlagsWithBindingKey(key_ _bindings.BindingKey) (int32, uint32, error)
}
type ControlNodeSetFlagsWithBindingKey interface {
	// Changes the `Directory.Open` flags used to access the file.
	// Supported flags which can be turned on / off:
	// - `OPEN_FLAG_APPEND`
	//
	// This method does not require any rights.
	// This method has the same functionality as SetFlags for File and is
	// meant as an in-progress replacement.
	NodeSetFlagsWithBindingKey(flags uint32, key_ _bindings.BindingKey) (int32, error)
}
type ControlBindWithBindingKey interface {
	// Sets the local address used for the socket.
	BindWithBindingKey(addr []uint8, key_ _bindings.BindingKey) (int16, error)
}
type ControlConnectWithBindingKey interface {
	// Initiates a connection to a remote address.
	ConnectWithBindingKey(addr []uint8, key_ _bindings.BindingKey) (int16, error)
}
type ControlListenWithBindingKey interface {
	// Begins listening for new incoming connections. At most `backlog` connections will be
	// buffered.
	ListenWithBindingKey(backlog int16, key_ _bindings.BindingKey) (int16, error)
}
type ControlAcceptWithBindingKey interface {
	// Accepts a buffered incoming connection.
	AcceptWithBindingKey(flags int16, key_ _bindings.BindingKey) (int16, ControlInterface, error)
}
type ControlGetSockNameWithBindingKey interface {
	// Retrieves the local socket address.
	GetSockNameWithBindingKey(key_ _bindings.BindingKey) (int16, []uint8, error)
}
type ControlGetPeerNameWithBindingKey interface {
	// Retrieves the remote socket address.
	GetPeerNameWithBindingKey(key_ _bindings.BindingKey) (int16, []uint8, error)
}
type ControlSetSockOptWithBindingKey interface {
	// Sets the value of a socket option.
	SetSockOptWithBindingKey(level int16, optname int16, optval []uint8, key_ _bindings.BindingKey) (int16, error)
}
type ControlGetSockOptWithBindingKey interface {
	// Retrieves the value of a socket option.
	GetSockOptWithBindingKey(level int16, optname int16, key_ _bindings.BindingKey) (int16, []uint8, error)
}

type ControlTransitionalBase struct{}

func (_ *ControlTransitionalBase) NodeGetFlags() (int32, uint32, error) {
	panic("Not Implemented")
}
func (_ *ControlTransitionalBase) NodeSetFlags(flags uint32) (int32, error) {
	panic("Not Implemented")
}

type ControlInterfaceRequest _bindings.InterfaceRequest

func NewControlInterfaceRequest() (ControlInterfaceRequest, *ControlInterface, error) {
	req, cli, err := _bindings.NewInterfaceRequest()
	return ControlInterfaceRequest(req), (*ControlInterface)(cli), err
}

type ControlStub struct {
	Impl Control
}

func (s_ *ControlStub) DispatchImpl(ordinal_ uint64, ctx_ _bindings.MarshalerContext, key_ _bindings.BindingKey, data_ []byte, handles_ []_zx.Handle) (_bindings.Message, bool, error) {
	switch ordinal_ {
	case ControlCloneOrdinal:
		fallthrough
	case ControlCloneGenOrdinal:
		in_ := controlCloneRequest{}
		if _, _, err_ := _bindings.UnmarshalWithContext(ctx_, data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		err_ := func() error {
			if impl, ok := s_.Impl.(ControlCloneWithBindingKey); ok {
				return impl.CloneWithBindingKey(in_.Flags, in_.Object, key_)
			} else {
				return s_.Impl.Clone(in_.Flags, in_.Object)
			}
		}()
		return nil, false, err_
	case ControlCloseOrdinal:
		fallthrough
	case ControlCloseGenOrdinal:
		s, err_ := func() (int32, error) {
			if impl, ok := s_.Impl.(ControlCloseWithBindingKey); ok {
				return impl.CloseWithBindingKey(key_)
			} else {
				return s_.Impl.Close()
			}
		}()
		out_ := controlCloseResponse{}
		out_.S = s
		return &out_, true, err_
	case ControlDescribeOrdinal:
		fallthrough
	case ControlDescribeGenOrdinal:
		info, err_ := func() (fuchsiaio.NodeInfo, error) {
			if impl, ok := s_.Impl.(ControlDescribeWithBindingKey); ok {
				return impl.DescribeWithBindingKey(key_)
			} else {
				return s_.Impl.Describe()
			}
		}()
		out_ := controlDescribeResponse{}
		out_.Info = info
		return &out_, true, err_
	case ControlSyncOrdinal:
		fallthrough
	case ControlSyncGenOrdinal:
		s, err_ := func() (int32, error) {
			if impl, ok := s_.Impl.(ControlSyncWithBindingKey); ok {
				return impl.SyncWithBindingKey(key_)
			} else {
				return s_.Impl.Sync()
			}
		}()
		out_ := controlSyncResponse{}
		out_.S = s
		return &out_, true, err_
	case ControlGetAttrOrdinal:
		fallthrough
	case ControlGetAttrGenOrdinal:
		s, attributes, err_ := func() (int32, fuchsiaio.NodeAttributes, error) {
			if impl, ok := s_.Impl.(ControlGetAttrWithBindingKey); ok {
				return impl.GetAttrWithBindingKey(key_)
			} else {
				return s_.Impl.GetAttr()
			}
		}()
		out_ := controlGetAttrResponse{}
		out_.S = s
		out_.Attributes = attributes
		return &out_, true, err_
	case ControlSetAttrOrdinal:
		fallthrough
	case ControlSetAttrGenOrdinal:
		in_ := controlSetAttrRequest{}
		if _, _, err_ := _bindings.UnmarshalWithContext(ctx_, data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		s, err_ := func() (int32, error) {
			if impl, ok := s_.Impl.(ControlSetAttrWithBindingKey); ok {
				return impl.SetAttrWithBindingKey(in_.Flags, in_.Attributes, key_)
			} else {
				return s_.Impl.SetAttr(in_.Flags, in_.Attributes)
			}
		}()
		out_ := controlSetAttrResponse{}
		out_.S = s
		return &out_, true, err_
	case ControlNodeGetFlagsOrdinal:
		fallthrough
	case ControlNodeGetFlagsGenOrdinal:
		s, flags, err_ := func() (int32, uint32, error) {
			if impl, ok := s_.Impl.(ControlNodeGetFlagsWithBindingKey); ok {
				return impl.NodeGetFlagsWithBindingKey(key_)
			} else {
				return s_.Impl.NodeGetFlags()
			}
		}()
		out_ := controlNodeGetFlagsResponse{}
		out_.S = s
		out_.Flags = flags
		return &out_, true, err_
	case ControlNodeSetFlagsOrdinal:
		fallthrough
	case ControlNodeSetFlagsGenOrdinal:
		in_ := controlNodeSetFlagsRequest{}
		if _, _, err_ := _bindings.UnmarshalWithContext(ctx_, data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		s, err_ := func() (int32, error) {
			if impl, ok := s_.Impl.(ControlNodeSetFlagsWithBindingKey); ok {
				return impl.NodeSetFlagsWithBindingKey(in_.Flags, key_)
			} else {
				return s_.Impl.NodeSetFlags(in_.Flags)
			}
		}()
		out_ := controlNodeSetFlagsResponse{}
		out_.S = s
		return &out_, true, err_
	case ControlBindOrdinal:
		fallthrough
	case ControlBindGenOrdinal:
		in_ := controlBindRequest{}
		if _, _, err_ := _bindings.UnmarshalWithContext(ctx_, data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		code, err_ := func() (int16, error) {
			if impl, ok := s_.Impl.(ControlBindWithBindingKey); ok {
				return impl.BindWithBindingKey(in_.Addr, key_)
			} else {
				return s_.Impl.Bind(in_.Addr)
			}
		}()
		out_ := controlBindResponse{}
		out_.Code = code
		return &out_, true, err_
	case ControlConnectOrdinal:
		fallthrough
	case ControlConnectGenOrdinal:
		in_ := controlConnectRequest{}
		if _, _, err_ := _bindings.UnmarshalWithContext(ctx_, data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		code, err_ := func() (int16, error) {
			if impl, ok := s_.Impl.(ControlConnectWithBindingKey); ok {
				return impl.ConnectWithBindingKey(in_.Addr, key_)
			} else {
				return s_.Impl.Connect(in_.Addr)
			}
		}()
		out_ := controlConnectResponse{}
		out_.Code = code
		return &out_, true, err_
	case ControlListenOrdinal:
		fallthrough
	case ControlListenGenOrdinal:
		in_ := controlListenRequest{}
		if _, _, err_ := _bindings.UnmarshalWithContext(ctx_, data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		code, err_ := func() (int16, error) {
			if impl, ok := s_.Impl.(ControlListenWithBindingKey); ok {
				return impl.ListenWithBindingKey(in_.Backlog, key_)
			} else {
				return s_.Impl.Listen(in_.Backlog)
			}
		}()
		out_ := controlListenResponse{}
		out_.Code = code
		return &out_, true, err_
	case ControlAcceptOrdinal:
		fallthrough
	case ControlAcceptGenOrdinal:
		in_ := controlAcceptRequest{}
		if _, _, err_ := _bindings.UnmarshalWithContext(ctx_, data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		code, s, err_ := func() (int16, ControlInterface, error) {
			if impl, ok := s_.Impl.(ControlAcceptWithBindingKey); ok {
				return impl.AcceptWithBindingKey(in_.Flags, key_)
			} else {
				return s_.Impl.Accept(in_.Flags)
			}
		}()
		out_ := controlAcceptResponse{}
		out_.Code = code
		out_.S = s
		return &out_, true, err_
	case ControlGetSockNameOrdinal:
		fallthrough
	case ControlGetSockNameGenOrdinal:
		code, addr, err_ := func() (int16, []uint8, error) {
			if impl, ok := s_.Impl.(ControlGetSockNameWithBindingKey); ok {
				return impl.GetSockNameWithBindingKey(key_)
			} else {
				return s_.Impl.GetSockName()
			}
		}()
		out_ := controlGetSockNameResponse{}
		out_.Code = code
		out_.Addr = addr
		return &out_, true, err_
	case ControlGetPeerNameOrdinal:
		fallthrough
	case ControlGetPeerNameGenOrdinal:
		code, addr, err_ := func() (int16, []uint8, error) {
			if impl, ok := s_.Impl.(ControlGetPeerNameWithBindingKey); ok {
				return impl.GetPeerNameWithBindingKey(key_)
			} else {
				return s_.Impl.GetPeerName()
			}
		}()
		out_ := controlGetPeerNameResponse{}
		out_.Code = code
		out_.Addr = addr
		return &out_, true, err_
	case ControlSetSockOptOrdinal:
		fallthrough
	case ControlSetSockOptGenOrdinal:
		in_ := controlSetSockOptRequest{}
		if _, _, err_ := _bindings.UnmarshalWithContext(ctx_, data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		code, err_ := func() (int16, error) {
			if impl, ok := s_.Impl.(ControlSetSockOptWithBindingKey); ok {
				return impl.SetSockOptWithBindingKey(in_.Level, in_.Optname, in_.Optval, key_)
			} else {
				return s_.Impl.SetSockOpt(in_.Level, in_.Optname, in_.Optval)
			}
		}()
		out_ := controlSetSockOptResponse{}
		out_.Code = code
		return &out_, true, err_
	case ControlGetSockOptOrdinal:
		fallthrough
	case ControlGetSockOptGenOrdinal:
		in_ := controlGetSockOptRequest{}
		if _, _, err_ := _bindings.UnmarshalWithContext(ctx_, data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		code, optval, err_ := func() (int16, []uint8, error) {
			if impl, ok := s_.Impl.(ControlGetSockOptWithBindingKey); ok {
				return impl.GetSockOptWithBindingKey(in_.Level, in_.Optname, key_)
			} else {
				return s_.Impl.GetSockOpt(in_.Level, in_.Optname)
			}
		}()
		out_ := controlGetSockOptResponse{}
		out_.Code = code
		out_.Optval = optval
		return &out_, true, err_
	}
	return nil, false, _bindings.ErrUnknownOrdinal
}

func (s_ *ControlStub) DispatchImplWithCtx(ordinal_ uint64, ctx_ _bindings.MarshalerContext, data_ []byte, handles_ []_zx.Handle) (_bindings.Message, bool, error) {
	switch ordinal_ {
	case ControlCloneOrdinal:
		fallthrough
	case ControlCloneGenOrdinal:
		in_ := controlCloneRequest{}
		if _, _, err_ := _bindings.UnmarshalWithContext(ctx_, data_, handles_, &in_); err_ != nil {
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
		if _, _, err_ := _bindings.UnmarshalWithContext(ctx_, data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		s, err_ := s_.Impl.SetAttr(in_.Flags, in_.Attributes)
		out_ := controlSetAttrResponse{}
		out_.S = s
		return &out_, true, err_
	case ControlNodeGetFlagsOrdinal:
		fallthrough
	case ControlNodeGetFlagsGenOrdinal:
		s, flags, err_ := s_.Impl.NodeGetFlags()
		out_ := controlNodeGetFlagsResponse{}
		out_.S = s
		out_.Flags = flags
		return &out_, true, err_
	case ControlNodeSetFlagsOrdinal:
		fallthrough
	case ControlNodeSetFlagsGenOrdinal:
		in_ := controlNodeSetFlagsRequest{}
		if _, _, err_ := _bindings.UnmarshalWithContext(ctx_, data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		s, err_ := s_.Impl.NodeSetFlags(in_.Flags)
		out_ := controlNodeSetFlagsResponse{}
		out_.S = s
		return &out_, true, err_
	case ControlBindOrdinal:
		fallthrough
	case ControlBindGenOrdinal:
		in_ := controlBindRequest{}
		if _, _, err_ := _bindings.UnmarshalWithContext(ctx_, data_, handles_, &in_); err_ != nil {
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
		if _, _, err_ := _bindings.UnmarshalWithContext(ctx_, data_, handles_, &in_); err_ != nil {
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
		if _, _, err_ := _bindings.UnmarshalWithContext(ctx_, data_, handles_, &in_); err_ != nil {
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
		if _, _, err_ := _bindings.UnmarshalWithContext(ctx_, data_, handles_, &in_); err_ != nil {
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
		if _, _, err_ := _bindings.UnmarshalWithContext(ctx_, data_, handles_, &in_); err_ != nil {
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
		if _, _, err_ := _bindings.UnmarshalWithContext(ctx_, data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		code, optval, err_ := s_.Impl.GetSockOpt(in_.Level, in_.Optname)
		out_ := controlGetSockOptResponse{}
		out_.Code = code
		out_.Optval = optval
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
	_        struct{} `fidl:"s,8,0" fidl_size_v1:"8" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"0"`
	Domain   int16    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Type     int16    `fidl:"2" fidl_offset_v1:"2" fidl_offset_v1_no_ee:"2"`
	Protocol int16    `fidl:"4" fidl_offset_v1:"4" fidl_offset_v1_no_ee:"4"`
}

var _mproviderSocketRequest = _bindings.CreateLazyMarshaler(providerSocketRequest{})

func (msg *providerSocketRequest) Marshaler() _bindings.Marshaler {
	return _mproviderSocketRequest
}

type providerSocketResponse struct {
	_    struct{}         `fidl:"s,8,0" fidl_size_v1:"8" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"0"`
	Code int16            `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	S    ControlInterface `fidl:"4" fidl_offset_v1:"4" fidl_offset_v1_no_ee:"4"`
}

var _mproviderSocketResponse = _bindings.CreateLazyMarshaler(providerSocketResponse{})

func (msg *providerSocketResponse) Marshaler() _bindings.Marshaler {
	return _mproviderSocketResponse
}

type ProviderInterface _bindings.ChannelProxy

// Requests a socket with the specified parameters. Values for `code` are defined in errno.h.
func (p *ProviderInterface) Socket(domain int16, type_ int16, protocol int16) (int16, ControlInterface, error) {
	req_ := &providerSocketRequest{
		Domain:   domain,
		Type:     type_,
		Protocol: protocol,
	}
	resp_ := &providerSocketResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(ProviderSocketGenOrdinal, req_, resp_, ProviderSocketOrdinal, ProviderSocketGenOrdinal)
	return resp_.Code, resp_.S, err_
}

// Provider implements the POSIX sockets API.
type Provider interface {
	// Requests a socket with the specified parameters. Values for `code` are defined in errno.h.
	Socket(domain int16, type_ int16, protocol int16) (int16, ControlInterface, error)
}

type ProviderSocketWithBindingKey interface {
	// Requests a socket with the specified parameters. Values for `code` are defined in errno.h.
	SocketWithBindingKey(domain int16, type_ int16, protocol int16, key_ _bindings.BindingKey) (int16, ControlInterface, error)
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

func (s_ *ProviderStub) DispatchImpl(ordinal_ uint64, ctx_ _bindings.MarshalerContext, key_ _bindings.BindingKey, data_ []byte, handles_ []_zx.Handle) (_bindings.Message, bool, error) {
	switch ordinal_ {
	case ProviderSocketOrdinal:
		fallthrough
	case ProviderSocketGenOrdinal:
		in_ := providerSocketRequest{}
		if _, _, err_ := _bindings.UnmarshalWithContext(ctx_, data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		code, s, err_ := func() (int16, ControlInterface, error) {
			if impl, ok := s_.Impl.(ProviderSocketWithBindingKey); ok {
				return impl.SocketWithBindingKey(in_.Domain, in_.Type, in_.Protocol, key_)
			} else {
				return s_.Impl.Socket(in_.Domain, in_.Type, in_.Protocol)
			}
		}()
		out_ := providerSocketResponse{}
		out_.Code = code
		out_.S = s
		return &out_, true, err_
	}
	return nil, false, _bindings.ErrUnknownOrdinal
}

func (s_ *ProviderStub) DispatchImplWithCtx(ordinal_ uint64, ctx_ _bindings.MarshalerContext, data_ []byte, handles_ []_zx.Handle) (_bindings.Message, bool, error) {
	switch ordinal_ {
	case ProviderSocketOrdinal:
		fallthrough
	case ProviderSocketGenOrdinal:
		in_ := providerSocketRequest{}
		if _, _, err_ := _bindings.UnmarshalWithContext(ctx_, data_, handles_, &in_); err_ != nil {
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
