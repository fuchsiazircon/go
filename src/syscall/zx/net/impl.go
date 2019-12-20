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

type BaseSocketBindResponse struct {
	_ struct{} `fidl:"s,1,1" fidl_size_v1:"1" fidl_alignment_v1:"1" fidl_size_v1_no_ee:"1" fidl_alignment_v1_no_ee:"1"`
}

var _mBaseSocketBindResponse = _bindings.CreateLazyMarshaler(BaseSocketBindResponse{})

func (msg *BaseSocketBindResponse) Marshaler() _bindings.Marshaler {
	return _mBaseSocketBindResponse
}

type BaseSocketConnectResponse struct {
	_ struct{} `fidl:"s,1,1" fidl_size_v1:"1" fidl_alignment_v1:"1" fidl_size_v1_no_ee:"1" fidl_alignment_v1_no_ee:"1"`
}

var _mBaseSocketConnectResponse = _bindings.CreateLazyMarshaler(BaseSocketConnectResponse{})

func (msg *BaseSocketConnectResponse) Marshaler() _bindings.Marshaler {
	return _mBaseSocketConnectResponse
}

type BaseSocketGetSockNameResponse struct {
	_    struct{} `fidl:"s,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	Addr []uint8  `fidl:"0,128" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mBaseSocketGetSockNameResponse = _bindings.CreateLazyMarshaler(BaseSocketGetSockNameResponse{})

func (msg *BaseSocketGetSockNameResponse) Marshaler() _bindings.Marshaler {
	return _mBaseSocketGetSockNameResponse
}

type BaseSocketGetPeerNameResponse struct {
	_    struct{} `fidl:"s,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	Addr []uint8  `fidl:"0,128" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mBaseSocketGetPeerNameResponse = _bindings.CreateLazyMarshaler(BaseSocketGetPeerNameResponse{})

func (msg *BaseSocketGetPeerNameResponse) Marshaler() _bindings.Marshaler {
	return _mBaseSocketGetPeerNameResponse
}

type BaseSocketSetSockOptResponse struct {
	_ struct{} `fidl:"s,1,1" fidl_size_v1:"1" fidl_alignment_v1:"1" fidl_size_v1_no_ee:"1" fidl_alignment_v1_no_ee:"1"`
}

var _mBaseSocketSetSockOptResponse = _bindings.CreateLazyMarshaler(BaseSocketSetSockOptResponse{})

func (msg *BaseSocketSetSockOptResponse) Marshaler() _bindings.Marshaler {
	return _mBaseSocketSetSockOptResponse
}

type BaseSocketGetSockOptResponse struct {
	_      struct{} `fidl:"s,16,8" fidl_size_v1:"16" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"8"`
	Optval []uint8  `fidl:"0,900" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mBaseSocketGetSockOptResponse = _bindings.CreateLazyMarshaler(BaseSocketGetSockOptResponse{})

func (msg *BaseSocketGetSockOptResponse) Marshaler() _bindings.Marshaler {
	return _mBaseSocketGetSockOptResponse
}

type DatagramSocketShutdownResponse struct {
	_ struct{} `fidl:"s,1,1" fidl_size_v1:"1" fidl_alignment_v1:"1" fidl_size_v1_no_ee:"1" fidl_alignment_v1_no_ee:"1"`
}

var _mDatagramSocketShutdownResponse = _bindings.CreateLazyMarshaler(DatagramSocketShutdownResponse{})

func (msg *DatagramSocketShutdownResponse) Marshaler() _bindings.Marshaler {
	return _mDatagramSocketShutdownResponse
}

type DatagramSocketRecvMsgResponse struct {
	_         struct{} `fidl:"s,56,8" fidl_size_v1:"56" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"56" fidl_alignment_v1_no_ee:"8"`
	Addr      []uint8  `fidl:"0,128" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Data      []uint8  `fidl:"16," fidl_offset_v1:"16" fidl_offset_v1_no_ee:"16"`
	Control   []uint8  `fidl:"32," fidl_offset_v1:"32" fidl_offset_v1_no_ee:"32"`
	Truncated uint32   `fidl:"48" fidl_offset_v1:"48" fidl_offset_v1_no_ee:"48"`
}

var _mDatagramSocketRecvMsgResponse = _bindings.CreateLazyMarshaler(DatagramSocketRecvMsgResponse{})

func (msg *DatagramSocketRecvMsgResponse) Marshaler() _bindings.Marshaler {
	return _mDatagramSocketRecvMsgResponse
}

type DatagramSocketSendMsgResponse struct {
	_   struct{} `fidl:"s,8,8" fidl_size_v1:"8" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"8"`
	Len int64    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mDatagramSocketSendMsgResponse = _bindings.CreateLazyMarshaler(DatagramSocketSendMsgResponse{})

func (msg *DatagramSocketSendMsgResponse) Marshaler() _bindings.Marshaler {
	return _mDatagramSocketSendMsgResponse
}

type StreamSocketListenResponse struct {
	_ struct{} `fidl:"s,1,1" fidl_size_v1:"1" fidl_alignment_v1:"1" fidl_size_v1_no_ee:"1" fidl_alignment_v1_no_ee:"1"`
}

var _mStreamSocketListenResponse = _bindings.CreateLazyMarshaler(StreamSocketListenResponse{})

func (msg *StreamSocketListenResponse) Marshaler() _bindings.Marshaler {
	return _mStreamSocketListenResponse
}

type StreamSocketAcceptResponse struct {
	_ struct{}              `fidl:"s,4,4" fidl_size_v1:"4" fidl_alignment_v1:"4" fidl_size_v1_no_ee:"4" fidl_alignment_v1_no_ee:"4"`
	S StreamSocketInterface `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mStreamSocketAcceptResponse = _bindings.CreateLazyMarshaler(StreamSocketAcceptResponse{})

func (msg *StreamSocketAcceptResponse) Marshaler() _bindings.Marshaler {
	return _mStreamSocketAcceptResponse
}

type ProviderNewSocketResponse struct {
	_ struct{}            `fidl:"s,4,4" fidl_size_v1:"4" fidl_alignment_v1:"4" fidl_size_v1_no_ee:"4" fidl_alignment_v1_no_ee:"4"`
	S BaseSocketInterface `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mProviderNewSocketResponse = _bindings.CreateLazyMarshaler(ProviderNewSocketResponse{})

func (msg *ProviderNewSocketResponse) Marshaler() _bindings.Marshaler {
	return _mProviderNewSocketResponse
}

type I_baseSocketBindResultTag uint64

const (
	BaseSocketBindResultResponse = 1 // 0x00000001
	BaseSocketBindResultErr      = 2 // 0x00000002
)

type BaseSocketBindResult struct {
	I_baseSocketBindResultTag `fidl:"x!,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	Response                  BaseSocketBindResponse `fidl:"1"`
	Err                       int32                  `fidl:"2"`
}

func (_m *BaseSocketBindResult) Which() I_baseSocketBindResultTag {
	return _m.I_baseSocketBindResultTag
}

func (_m *BaseSocketBindResult) Ordinal() uint64 {
	return uint64(_m.I_baseSocketBindResultTag)
}

func (_m *BaseSocketBindResult) SetResponse(response BaseSocketBindResponse) {
	_m.I_baseSocketBindResultTag = BaseSocketBindResultResponse
	_m.Response = response
}

func BaseSocketBindResultWithResponse(response BaseSocketBindResponse) BaseSocketBindResult {
	var _u BaseSocketBindResult
	_u.SetResponse(response)
	return _u
}

func (_m *BaseSocketBindResult) SetErr(err int32) {
	_m.I_baseSocketBindResultTag = BaseSocketBindResultErr
	_m.Err = err
}

func BaseSocketBindResultWithErr(err int32) BaseSocketBindResult {
	var _u BaseSocketBindResult
	_u.SetErr(err)
	return _u
}

type I_baseSocketConnectResultTag uint64

const (
	BaseSocketConnectResultResponse = 1 // 0x00000001
	BaseSocketConnectResultErr      = 2 // 0x00000002
)

type BaseSocketConnectResult struct {
	I_baseSocketConnectResultTag `fidl:"x!,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	Response                     BaseSocketConnectResponse `fidl:"1"`
	Err                          int32                     `fidl:"2"`
}

func (_m *BaseSocketConnectResult) Which() I_baseSocketConnectResultTag {
	return _m.I_baseSocketConnectResultTag
}

func (_m *BaseSocketConnectResult) Ordinal() uint64 {
	return uint64(_m.I_baseSocketConnectResultTag)
}

func (_m *BaseSocketConnectResult) SetResponse(response BaseSocketConnectResponse) {
	_m.I_baseSocketConnectResultTag = BaseSocketConnectResultResponse
	_m.Response = response
}

func BaseSocketConnectResultWithResponse(response BaseSocketConnectResponse) BaseSocketConnectResult {
	var _u BaseSocketConnectResult
	_u.SetResponse(response)
	return _u
}

func (_m *BaseSocketConnectResult) SetErr(err int32) {
	_m.I_baseSocketConnectResultTag = BaseSocketConnectResultErr
	_m.Err = err
}

func BaseSocketConnectResultWithErr(err int32) BaseSocketConnectResult {
	var _u BaseSocketConnectResult
	_u.SetErr(err)
	return _u
}

type I_baseSocketGetSockNameResultTag uint64

const (
	BaseSocketGetSockNameResultResponse = 1 // 0x00000001
	BaseSocketGetSockNameResultErr      = 2 // 0x00000002
)

type BaseSocketGetSockNameResult struct {
	I_baseSocketGetSockNameResultTag `fidl:"x!,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	Response                         BaseSocketGetSockNameResponse `fidl:"1"`
	Err                              int32                         `fidl:"2"`
}

func (_m *BaseSocketGetSockNameResult) Which() I_baseSocketGetSockNameResultTag {
	return _m.I_baseSocketGetSockNameResultTag
}

func (_m *BaseSocketGetSockNameResult) Ordinal() uint64 {
	return uint64(_m.I_baseSocketGetSockNameResultTag)
}

func (_m *BaseSocketGetSockNameResult) SetResponse(response BaseSocketGetSockNameResponse) {
	_m.I_baseSocketGetSockNameResultTag = BaseSocketGetSockNameResultResponse
	_m.Response = response
}

func BaseSocketGetSockNameResultWithResponse(response BaseSocketGetSockNameResponse) BaseSocketGetSockNameResult {
	var _u BaseSocketGetSockNameResult
	_u.SetResponse(response)
	return _u
}

func (_m *BaseSocketGetSockNameResult) SetErr(err int32) {
	_m.I_baseSocketGetSockNameResultTag = BaseSocketGetSockNameResultErr
	_m.Err = err
}

func BaseSocketGetSockNameResultWithErr(err int32) BaseSocketGetSockNameResult {
	var _u BaseSocketGetSockNameResult
	_u.SetErr(err)
	return _u
}

type I_baseSocketGetPeerNameResultTag uint64

const (
	BaseSocketGetPeerNameResultResponse = 1 // 0x00000001
	BaseSocketGetPeerNameResultErr      = 2 // 0x00000002
)

type BaseSocketGetPeerNameResult struct {
	I_baseSocketGetPeerNameResultTag `fidl:"x!,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	Response                         BaseSocketGetPeerNameResponse `fidl:"1"`
	Err                              int32                         `fidl:"2"`
}

func (_m *BaseSocketGetPeerNameResult) Which() I_baseSocketGetPeerNameResultTag {
	return _m.I_baseSocketGetPeerNameResultTag
}

func (_m *BaseSocketGetPeerNameResult) Ordinal() uint64 {
	return uint64(_m.I_baseSocketGetPeerNameResultTag)
}

func (_m *BaseSocketGetPeerNameResult) SetResponse(response BaseSocketGetPeerNameResponse) {
	_m.I_baseSocketGetPeerNameResultTag = BaseSocketGetPeerNameResultResponse
	_m.Response = response
}

func BaseSocketGetPeerNameResultWithResponse(response BaseSocketGetPeerNameResponse) BaseSocketGetPeerNameResult {
	var _u BaseSocketGetPeerNameResult
	_u.SetResponse(response)
	return _u
}

func (_m *BaseSocketGetPeerNameResult) SetErr(err int32) {
	_m.I_baseSocketGetPeerNameResultTag = BaseSocketGetPeerNameResultErr
	_m.Err = err
}

func BaseSocketGetPeerNameResultWithErr(err int32) BaseSocketGetPeerNameResult {
	var _u BaseSocketGetPeerNameResult
	_u.SetErr(err)
	return _u
}

type I_baseSocketSetSockOptResultTag uint64

const (
	BaseSocketSetSockOptResultResponse = 1 // 0x00000001
	BaseSocketSetSockOptResultErr      = 2 // 0x00000002
)

type BaseSocketSetSockOptResult struct {
	I_baseSocketSetSockOptResultTag `fidl:"x!,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	Response                        BaseSocketSetSockOptResponse `fidl:"1"`
	Err                             int32                        `fidl:"2"`
}

func (_m *BaseSocketSetSockOptResult) Which() I_baseSocketSetSockOptResultTag {
	return _m.I_baseSocketSetSockOptResultTag
}

func (_m *BaseSocketSetSockOptResult) Ordinal() uint64 {
	return uint64(_m.I_baseSocketSetSockOptResultTag)
}

func (_m *BaseSocketSetSockOptResult) SetResponse(response BaseSocketSetSockOptResponse) {
	_m.I_baseSocketSetSockOptResultTag = BaseSocketSetSockOptResultResponse
	_m.Response = response
}

func BaseSocketSetSockOptResultWithResponse(response BaseSocketSetSockOptResponse) BaseSocketSetSockOptResult {
	var _u BaseSocketSetSockOptResult
	_u.SetResponse(response)
	return _u
}

func (_m *BaseSocketSetSockOptResult) SetErr(err int32) {
	_m.I_baseSocketSetSockOptResultTag = BaseSocketSetSockOptResultErr
	_m.Err = err
}

func BaseSocketSetSockOptResultWithErr(err int32) BaseSocketSetSockOptResult {
	var _u BaseSocketSetSockOptResult
	_u.SetErr(err)
	return _u
}

type I_baseSocketGetSockOptResultTag uint64

const (
	BaseSocketGetSockOptResultResponse = 1 // 0x00000001
	BaseSocketGetSockOptResultErr      = 2 // 0x00000002
)

type BaseSocketGetSockOptResult struct {
	I_baseSocketGetSockOptResultTag `fidl:"x!,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	Response                        BaseSocketGetSockOptResponse `fidl:"1"`
	Err                             int32                        `fidl:"2"`
}

func (_m *BaseSocketGetSockOptResult) Which() I_baseSocketGetSockOptResultTag {
	return _m.I_baseSocketGetSockOptResultTag
}

func (_m *BaseSocketGetSockOptResult) Ordinal() uint64 {
	return uint64(_m.I_baseSocketGetSockOptResultTag)
}

func (_m *BaseSocketGetSockOptResult) SetResponse(response BaseSocketGetSockOptResponse) {
	_m.I_baseSocketGetSockOptResultTag = BaseSocketGetSockOptResultResponse
	_m.Response = response
}

func BaseSocketGetSockOptResultWithResponse(response BaseSocketGetSockOptResponse) BaseSocketGetSockOptResult {
	var _u BaseSocketGetSockOptResult
	_u.SetResponse(response)
	return _u
}

func (_m *BaseSocketGetSockOptResult) SetErr(err int32) {
	_m.I_baseSocketGetSockOptResultTag = BaseSocketGetSockOptResultErr
	_m.Err = err
}

func BaseSocketGetSockOptResultWithErr(err int32) BaseSocketGetSockOptResult {
	var _u BaseSocketGetSockOptResult
	_u.SetErr(err)
	return _u
}

type I_datagramSocketShutdownResultTag uint64

const (
	DatagramSocketShutdownResultResponse = 1 // 0x00000001
	DatagramSocketShutdownResultErr      = 2 // 0x00000002
)

type DatagramSocketShutdownResult struct {
	I_datagramSocketShutdownResultTag `fidl:"x!,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	Response                          DatagramSocketShutdownResponse `fidl:"1"`
	Err                               int32                          `fidl:"2"`
}

func (_m *DatagramSocketShutdownResult) Which() I_datagramSocketShutdownResultTag {
	return _m.I_datagramSocketShutdownResultTag
}

func (_m *DatagramSocketShutdownResult) Ordinal() uint64 {
	return uint64(_m.I_datagramSocketShutdownResultTag)
}

func (_m *DatagramSocketShutdownResult) SetResponse(response DatagramSocketShutdownResponse) {
	_m.I_datagramSocketShutdownResultTag = DatagramSocketShutdownResultResponse
	_m.Response = response
}

func DatagramSocketShutdownResultWithResponse(response DatagramSocketShutdownResponse) DatagramSocketShutdownResult {
	var _u DatagramSocketShutdownResult
	_u.SetResponse(response)
	return _u
}

func (_m *DatagramSocketShutdownResult) SetErr(err int32) {
	_m.I_datagramSocketShutdownResultTag = DatagramSocketShutdownResultErr
	_m.Err = err
}

func DatagramSocketShutdownResultWithErr(err int32) DatagramSocketShutdownResult {
	var _u DatagramSocketShutdownResult
	_u.SetErr(err)
	return _u
}

type I_datagramSocketRecvMsgResultTag uint64

const (
	DatagramSocketRecvMsgResultResponse = 1 // 0x00000001
	DatagramSocketRecvMsgResultErr      = 2 // 0x00000002
)

type DatagramSocketRecvMsgResult struct {
	I_datagramSocketRecvMsgResultTag `fidl:"x!,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	Response                         DatagramSocketRecvMsgResponse `fidl:"1"`
	Err                              int32                         `fidl:"2"`
}

func (_m *DatagramSocketRecvMsgResult) Which() I_datagramSocketRecvMsgResultTag {
	return _m.I_datagramSocketRecvMsgResultTag
}

func (_m *DatagramSocketRecvMsgResult) Ordinal() uint64 {
	return uint64(_m.I_datagramSocketRecvMsgResultTag)
}

func (_m *DatagramSocketRecvMsgResult) SetResponse(response DatagramSocketRecvMsgResponse) {
	_m.I_datagramSocketRecvMsgResultTag = DatagramSocketRecvMsgResultResponse
	_m.Response = response
}

func DatagramSocketRecvMsgResultWithResponse(response DatagramSocketRecvMsgResponse) DatagramSocketRecvMsgResult {
	var _u DatagramSocketRecvMsgResult
	_u.SetResponse(response)
	return _u
}

func (_m *DatagramSocketRecvMsgResult) SetErr(err int32) {
	_m.I_datagramSocketRecvMsgResultTag = DatagramSocketRecvMsgResultErr
	_m.Err = err
}

func DatagramSocketRecvMsgResultWithErr(err int32) DatagramSocketRecvMsgResult {
	var _u DatagramSocketRecvMsgResult
	_u.SetErr(err)
	return _u
}

type I_datagramSocketSendMsgResultTag uint64

const (
	DatagramSocketSendMsgResultResponse = 1 // 0x00000001
	DatagramSocketSendMsgResultErr      = 2 // 0x00000002
)

type DatagramSocketSendMsgResult struct {
	I_datagramSocketSendMsgResultTag `fidl:"x!,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	Response                         DatagramSocketSendMsgResponse `fidl:"1"`
	Err                              int32                         `fidl:"2"`
}

func (_m *DatagramSocketSendMsgResult) Which() I_datagramSocketSendMsgResultTag {
	return _m.I_datagramSocketSendMsgResultTag
}

func (_m *DatagramSocketSendMsgResult) Ordinal() uint64 {
	return uint64(_m.I_datagramSocketSendMsgResultTag)
}

func (_m *DatagramSocketSendMsgResult) SetResponse(response DatagramSocketSendMsgResponse) {
	_m.I_datagramSocketSendMsgResultTag = DatagramSocketSendMsgResultResponse
	_m.Response = response
}

func DatagramSocketSendMsgResultWithResponse(response DatagramSocketSendMsgResponse) DatagramSocketSendMsgResult {
	var _u DatagramSocketSendMsgResult
	_u.SetResponse(response)
	return _u
}

func (_m *DatagramSocketSendMsgResult) SetErr(err int32) {
	_m.I_datagramSocketSendMsgResultTag = DatagramSocketSendMsgResultErr
	_m.Err = err
}

func DatagramSocketSendMsgResultWithErr(err int32) DatagramSocketSendMsgResult {
	var _u DatagramSocketSendMsgResult
	_u.SetErr(err)
	return _u
}

type I_streamSocketListenResultTag uint64

const (
	StreamSocketListenResultResponse = 1 // 0x00000001
	StreamSocketListenResultErr      = 2 // 0x00000002
)

type StreamSocketListenResult struct {
	I_streamSocketListenResultTag `fidl:"x!,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	Response                      StreamSocketListenResponse `fidl:"1"`
	Err                           int32                      `fidl:"2"`
}

func (_m *StreamSocketListenResult) Which() I_streamSocketListenResultTag {
	return _m.I_streamSocketListenResultTag
}

func (_m *StreamSocketListenResult) Ordinal() uint64 {
	return uint64(_m.I_streamSocketListenResultTag)
}

func (_m *StreamSocketListenResult) SetResponse(response StreamSocketListenResponse) {
	_m.I_streamSocketListenResultTag = StreamSocketListenResultResponse
	_m.Response = response
}

func StreamSocketListenResultWithResponse(response StreamSocketListenResponse) StreamSocketListenResult {
	var _u StreamSocketListenResult
	_u.SetResponse(response)
	return _u
}

func (_m *StreamSocketListenResult) SetErr(err int32) {
	_m.I_streamSocketListenResultTag = StreamSocketListenResultErr
	_m.Err = err
}

func StreamSocketListenResultWithErr(err int32) StreamSocketListenResult {
	var _u StreamSocketListenResult
	_u.SetErr(err)
	return _u
}

type I_streamSocketAcceptResultTag uint64

const (
	StreamSocketAcceptResultResponse = 1 // 0x00000001
	StreamSocketAcceptResultErr      = 2 // 0x00000002
)

type StreamSocketAcceptResult struct {
	I_streamSocketAcceptResultTag `fidl:"x!,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	Response                      StreamSocketAcceptResponse `fidl:"1"`
	Err                           int32                      `fidl:"2"`
}

func (_m *StreamSocketAcceptResult) Which() I_streamSocketAcceptResultTag {
	return _m.I_streamSocketAcceptResultTag
}

func (_m *StreamSocketAcceptResult) Ordinal() uint64 {
	return uint64(_m.I_streamSocketAcceptResultTag)
}

func (_m *StreamSocketAcceptResult) SetResponse(response StreamSocketAcceptResponse) {
	_m.I_streamSocketAcceptResultTag = StreamSocketAcceptResultResponse
	_m.Response = response
}

func StreamSocketAcceptResultWithResponse(response StreamSocketAcceptResponse) StreamSocketAcceptResult {
	var _u StreamSocketAcceptResult
	_u.SetResponse(response)
	return _u
}

func (_m *StreamSocketAcceptResult) SetErr(err int32) {
	_m.I_streamSocketAcceptResultTag = StreamSocketAcceptResultErr
	_m.Err = err
}

func StreamSocketAcceptResultWithErr(err int32) StreamSocketAcceptResult {
	var _u StreamSocketAcceptResult
	_u.SetErr(err)
	return _u
}

type I_providerNewSocketResultTag uint64

const (
	ProviderNewSocketResultResponse = 1 // 0x00000001
	ProviderNewSocketResultErr      = 2 // 0x00000002
)

type ProviderNewSocketResult struct {
	I_providerNewSocketResultTag `fidl:"x!,24,8" fidl_size_v1:"24" fidl_alignment_v1:"8" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"8"`
	Response                     ProviderNewSocketResponse `fidl:"1"`
	Err                          int32                     `fidl:"2"`
}

func (_m *ProviderNewSocketResult) Which() I_providerNewSocketResultTag {
	return _m.I_providerNewSocketResultTag
}

func (_m *ProviderNewSocketResult) Ordinal() uint64 {
	return uint64(_m.I_providerNewSocketResultTag)
}

func (_m *ProviderNewSocketResult) SetResponse(response ProviderNewSocketResponse) {
	_m.I_providerNewSocketResultTag = ProviderNewSocketResultResponse
	_m.Response = response
}

func ProviderNewSocketResultWithResponse(response ProviderNewSocketResponse) ProviderNewSocketResult {
	var _u ProviderNewSocketResult
	_u.SetResponse(response)
	return _u
}

func (_m *ProviderNewSocketResult) SetErr(err int32) {
	_m.I_providerNewSocketResultTag = ProviderNewSocketResultErr
	_m.Err = err
}

func ProviderNewSocketResultWithErr(err int32) ProviderNewSocketResult {
	var _u ProviderNewSocketResult
	_u.SetErr(err)
	return _u
}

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
	BaseSocketCloneOrdinal           uint64 = 0x17fe6a4c00000000
	BaseSocketCloneGenOrdinal        uint64 = 0x5a61678f293ce16f
	BaseSocketCloseOrdinal           uint64 = 0x52b9568700000000
	BaseSocketCloseGenOrdinal        uint64 = 0x5309c5bd1c33dc44
	BaseSocketDescribeOrdinal        uint64 = 0x1f62df5e00000000
	BaseSocketDescribeGenOrdinal     uint64 = 0xffcec215078dea0
	BaseSocketOnOpenOrdinal          uint64 = 0x4700a7bd00000000
	BaseSocketOnOpenGenOrdinal       uint64 = 0x7fc7bbb1dbfd1972
	BaseSocketSyncOrdinal            uint64 = 0x62423faa00000000
	BaseSocketSyncGenOrdinal         uint64 = 0x189d88326c18b519
	BaseSocketGetAttrOrdinal         uint64 = 0x4585e7c800000000
	BaseSocketGetAttrGenOrdinal      uint64 = 0x78985e216314dafd
	BaseSocketSetAttrOrdinal         uint64 = 0xbd5559a00000000
	BaseSocketSetAttrGenOrdinal      uint64 = 0x4186c0f40d938f46
	BaseSocketNodeGetFlagsOrdinal    uint64 = 0x3c24c22300000000
	BaseSocketNodeGetFlagsGenOrdinal uint64 = 0x5b88fffb8eda3aa1
	BaseSocketNodeSetFlagsOrdinal    uint64 = 0x46940c1600000000
	BaseSocketNodeSetFlagsGenOrdinal uint64 = 0x5295b76c71fde733
	BaseSocketBindOrdinal            uint64 = 0x11ebbc3c00000000
	BaseSocketBindGenOrdinal         uint64 = 0xf8457e6b05e15bc
	BaseSocketConnectOrdinal         uint64 = 0x62cb94300000000
	BaseSocketConnectGenOrdinal      uint64 = 0x17abeee0b9843bb1
	BaseSocketGetSockNameOrdinal     uint64 = 0x7c14255c00000000
	BaseSocketGetSockNameGenOrdinal  uint64 = 0x41a618ef19a91f9d
	BaseSocketGetPeerNameOrdinal     uint64 = 0x4beee9b000000000
	BaseSocketGetPeerNameGenOrdinal  uint64 = 0x4009d08a4beb5e95
	BaseSocketSetSockOptOrdinal      uint64 = 0x497c444100000000
	BaseSocketSetSockOptGenOrdinal   uint64 = 0x93c6f802203e6f1
	BaseSocketGetSockOptOrdinal      uint64 = 0x3b2b8b3d00000000
	BaseSocketGetSockOptGenOrdinal   uint64 = 0x6dfaf70f0ed40544
)

type baseSocketCloneRequest struct {
	_      struct{}                       `fidl:"s,8,0" fidl_size_v1:"8" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"0"`
	Flags  uint32                         `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Object fuchsiaio.NodeInterfaceRequest `fidl:"4,0" fidl_offset_v1:"4" fidl_offset_v1_no_ee:"4"`
}

var _mbaseSocketCloneRequest = _bindings.CreateLazyMarshaler(baseSocketCloneRequest{})

func (msg *baseSocketCloneRequest) Marshaler() _bindings.Marshaler {
	return _mbaseSocketCloneRequest
}

type baseSocketCloseResponse struct {
	_ struct{} `fidl:"s,8,0" fidl_size_v1:"8" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"0"`
	S int32    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mbaseSocketCloseResponse = _bindings.CreateLazyMarshaler(baseSocketCloseResponse{})

func (msg *baseSocketCloseResponse) Marshaler() _bindings.Marshaler {
	return _mbaseSocketCloseResponse
}

type baseSocketDescribeResponse struct {
	_    struct{}           `fidl:"s,32,0" fidl_size_v1:"24" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"0"`
	Info fuchsiaio.NodeInfo `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mbaseSocketDescribeResponse = _bindings.CreateLazyMarshaler(baseSocketDescribeResponse{})

func (msg *baseSocketDescribeResponse) Marshaler() _bindings.Marshaler {
	return _mbaseSocketDescribeResponse
}

type baseSocketOnOpenResponse struct {
	_    struct{}            `fidl:"s,16,0" fidl_size_v1:"32" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"32" fidl_alignment_v1_no_ee:"0"`
	S    int32               `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Info *fuchsiaio.NodeInfo `fidl:"8" fidl_offset_v1:"8" fidl_offset_v1_no_ee:"8"`
}

var _mbaseSocketOnOpenResponse = _bindings.CreateLazyMarshaler(baseSocketOnOpenResponse{})

func (msg *baseSocketOnOpenResponse) Marshaler() _bindings.Marshaler {
	return _mbaseSocketOnOpenResponse
}

type baseSocketSyncResponse struct {
	_ struct{} `fidl:"s,8,0" fidl_size_v1:"8" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"0"`
	S int32    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mbaseSocketSyncResponse = _bindings.CreateLazyMarshaler(baseSocketSyncResponse{})

func (msg *baseSocketSyncResponse) Marshaler() _bindings.Marshaler {
	return _mbaseSocketSyncResponse
}

type baseSocketGetAttrResponse struct {
	_          struct{}                 `fidl:"s,64,0" fidl_size_v1:"64" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"64" fidl_alignment_v1_no_ee:"0"`
	S          int32                    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Attributes fuchsiaio.NodeAttributes `fidl:"8" fidl_offset_v1:"8" fidl_offset_v1_no_ee:"8"`
}

var _mbaseSocketGetAttrResponse = _bindings.CreateLazyMarshaler(baseSocketGetAttrResponse{})

func (msg *baseSocketGetAttrResponse) Marshaler() _bindings.Marshaler {
	return _mbaseSocketGetAttrResponse
}

type baseSocketSetAttrRequest struct {
	_          struct{}                 `fidl:"s,64,0" fidl_size_v1:"64" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"64" fidl_alignment_v1_no_ee:"0"`
	Flags      uint32                   `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Attributes fuchsiaio.NodeAttributes `fidl:"8" fidl_offset_v1:"8" fidl_offset_v1_no_ee:"8"`
}

var _mbaseSocketSetAttrRequest = _bindings.CreateLazyMarshaler(baseSocketSetAttrRequest{})

func (msg *baseSocketSetAttrRequest) Marshaler() _bindings.Marshaler {
	return _mbaseSocketSetAttrRequest
}

type baseSocketSetAttrResponse struct {
	_ struct{} `fidl:"s,8,0" fidl_size_v1:"8" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"0"`
	S int32    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mbaseSocketSetAttrResponse = _bindings.CreateLazyMarshaler(baseSocketSetAttrResponse{})

func (msg *baseSocketSetAttrResponse) Marshaler() _bindings.Marshaler {
	return _mbaseSocketSetAttrResponse
}

type baseSocketNodeGetFlagsResponse struct {
	_     struct{} `fidl:"s,8,0" fidl_size_v1:"8" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"0"`
	S     int32    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Flags uint32   `fidl:"4" fidl_offset_v1:"4" fidl_offset_v1_no_ee:"4"`
}

var _mbaseSocketNodeGetFlagsResponse = _bindings.CreateLazyMarshaler(baseSocketNodeGetFlagsResponse{})

func (msg *baseSocketNodeGetFlagsResponse) Marshaler() _bindings.Marshaler {
	return _mbaseSocketNodeGetFlagsResponse
}

type baseSocketNodeSetFlagsRequest struct {
	_     struct{} `fidl:"s,8,0" fidl_size_v1:"8" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"0"`
	Flags uint32   `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mbaseSocketNodeSetFlagsRequest = _bindings.CreateLazyMarshaler(baseSocketNodeSetFlagsRequest{})

func (msg *baseSocketNodeSetFlagsRequest) Marshaler() _bindings.Marshaler {
	return _mbaseSocketNodeSetFlagsRequest
}

type baseSocketNodeSetFlagsResponse struct {
	_ struct{} `fidl:"s,8,0" fidl_size_v1:"8" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"0"`
	S int32    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mbaseSocketNodeSetFlagsResponse = _bindings.CreateLazyMarshaler(baseSocketNodeSetFlagsResponse{})

func (msg *baseSocketNodeSetFlagsResponse) Marshaler() _bindings.Marshaler {
	return _mbaseSocketNodeSetFlagsResponse
}

type baseSocketBindRequest struct {
	_    struct{} `fidl:"s,16,0" fidl_size_v1:"16" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"0"`
	Addr []uint8  `fidl:"0,128" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mbaseSocketBindRequest = _bindings.CreateLazyMarshaler(baseSocketBindRequest{})

func (msg *baseSocketBindRequest) Marshaler() _bindings.Marshaler {
	return _mbaseSocketBindRequest
}

type baseSocketBindResponse struct {
	_      struct{}             `fidl:"s,8,0" fidl_size_v1:"24" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"0"`
	Result BaseSocketBindResult `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mbaseSocketBindResponse = _bindings.CreateLazyMarshaler(baseSocketBindResponse{})

func (msg *baseSocketBindResponse) Marshaler() _bindings.Marshaler {
	return _mbaseSocketBindResponse
}

type baseSocketConnectRequest struct {
	_    struct{} `fidl:"s,16,0" fidl_size_v1:"16" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"0"`
	Addr []uint8  `fidl:"0,128" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mbaseSocketConnectRequest = _bindings.CreateLazyMarshaler(baseSocketConnectRequest{})

func (msg *baseSocketConnectRequest) Marshaler() _bindings.Marshaler {
	return _mbaseSocketConnectRequest
}

type baseSocketConnectResponse struct {
	_      struct{}                `fidl:"s,8,0" fidl_size_v1:"24" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"0"`
	Result BaseSocketConnectResult `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mbaseSocketConnectResponse = _bindings.CreateLazyMarshaler(baseSocketConnectResponse{})

func (msg *baseSocketConnectResponse) Marshaler() _bindings.Marshaler {
	return _mbaseSocketConnectResponse
}

type baseSocketGetSockNameResponse struct {
	_      struct{}                    `fidl:"s,24,0" fidl_size_v1:"24" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"0"`
	Result BaseSocketGetSockNameResult `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mbaseSocketGetSockNameResponse = _bindings.CreateLazyMarshaler(baseSocketGetSockNameResponse{})

func (msg *baseSocketGetSockNameResponse) Marshaler() _bindings.Marshaler {
	return _mbaseSocketGetSockNameResponse
}

type baseSocketGetPeerNameResponse struct {
	_      struct{}                    `fidl:"s,24,0" fidl_size_v1:"24" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"0"`
	Result BaseSocketGetPeerNameResult `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mbaseSocketGetPeerNameResponse = _bindings.CreateLazyMarshaler(baseSocketGetPeerNameResponse{})

func (msg *baseSocketGetPeerNameResponse) Marshaler() _bindings.Marshaler {
	return _mbaseSocketGetPeerNameResponse
}

type baseSocketSetSockOptRequest struct {
	_       struct{} `fidl:"s,24,0" fidl_size_v1:"24" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"0"`
	Level   int16    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Optname int16    `fidl:"2" fidl_offset_v1:"2" fidl_offset_v1_no_ee:"2"`
	Optval  []uint8  `fidl:"8,900" fidl_offset_v1:"8" fidl_offset_v1_no_ee:"8"`
}

var _mbaseSocketSetSockOptRequest = _bindings.CreateLazyMarshaler(baseSocketSetSockOptRequest{})

func (msg *baseSocketSetSockOptRequest) Marshaler() _bindings.Marshaler {
	return _mbaseSocketSetSockOptRequest
}

type baseSocketSetSockOptResponse struct {
	_      struct{}                   `fidl:"s,8,0" fidl_size_v1:"24" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"0"`
	Result BaseSocketSetSockOptResult `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mbaseSocketSetSockOptResponse = _bindings.CreateLazyMarshaler(baseSocketSetSockOptResponse{})

func (msg *baseSocketSetSockOptResponse) Marshaler() _bindings.Marshaler {
	return _mbaseSocketSetSockOptResponse
}

type baseSocketGetSockOptRequest struct {
	_       struct{} `fidl:"s,8,0" fidl_size_v1:"8" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"0"`
	Level   int16    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Optname int16    `fidl:"2" fidl_offset_v1:"2" fidl_offset_v1_no_ee:"2"`
}

var _mbaseSocketGetSockOptRequest = _bindings.CreateLazyMarshaler(baseSocketGetSockOptRequest{})

func (msg *baseSocketGetSockOptRequest) Marshaler() _bindings.Marshaler {
	return _mbaseSocketGetSockOptRequest
}

type baseSocketGetSockOptResponse struct {
	_      struct{}                   `fidl:"s,24,0" fidl_size_v1:"24" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"0"`
	Result BaseSocketGetSockOptResult `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mbaseSocketGetSockOptResponse = _bindings.CreateLazyMarshaler(baseSocketGetSockOptResponse{})

func (msg *baseSocketGetSockOptResponse) Marshaler() _bindings.Marshaler {
	return _mbaseSocketGetSockOptResponse
}

type BaseSocketInterface _bindings.ChannelProxy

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
func (p *BaseSocketInterface) Clone(flags uint32, object fuchsiaio.NodeInterfaceRequest) error {
	req_ := &baseSocketCloneRequest{
		Flags:  flags,
		Object: object,
	}
	err_ := ((*_bindings.ChannelProxy)(p)).Send(BaseSocketCloneGenOrdinal, req_)
	return err_
}

// Terminates connection with object.
//
// This method does not require any rights.
func (p *BaseSocketInterface) Close() (int32, error) {
	var req_ _bindings.Message
	resp_ := &baseSocketCloseResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(BaseSocketCloseGenOrdinal, req_, resp_, BaseSocketCloseOrdinal, BaseSocketCloseGenOrdinal)
	return resp_.S, err_
}

// Returns extra information about the type of the object.
// If the `Describe` operation fails, the connection is closed.
//
// This method does not require any rights.
func (p *BaseSocketInterface) Describe() (fuchsiaio.NodeInfo, error) {
	var req_ _bindings.Message
	resp_ := &baseSocketDescribeResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(BaseSocketDescribeGenOrdinal, req_, resp_, BaseSocketDescribeOrdinal, BaseSocketDescribeGenOrdinal)
	return resp_.Info, err_
}

// An event produced eagerly by a FIDL server if requested by `OPEN_FLAG_DESCRIBE`.
//
// Indicates the success or failure of the open operation, and optionally describes the
// object. If the status is `ZX_OK`, `info` contains descriptive information about the object
// (the same as would be returned by `Describe`).
func (p *BaseSocketInterface) ExpectOnOpen() (int32, *fuchsiaio.NodeInfo, error) {
	resp_ := &baseSocketOnOpenResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Recv(BaseSocketOnOpenOrdinal, resp_, BaseSocketOnOpenGenOrdinal)
	return resp_.S, resp_.Info, err_
}

// Synchronizes updates to the node to the underlying media, if it exists.
//
// This method does not require any rights.
func (p *BaseSocketInterface) Sync() (int32, error) {
	var req_ _bindings.Message
	resp_ := &baseSocketSyncResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(BaseSocketSyncGenOrdinal, req_, resp_, BaseSocketSyncOrdinal, BaseSocketSyncGenOrdinal)
	return resp_.S, err_
}

// Acquires information about the node.
//
// This method does not require any rights.
func (p *BaseSocketInterface) GetAttr() (int32, fuchsiaio.NodeAttributes, error) {
	var req_ _bindings.Message
	resp_ := &baseSocketGetAttrResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(BaseSocketGetAttrGenOrdinal, req_, resp_, BaseSocketGetAttrOrdinal, BaseSocketGetAttrGenOrdinal)
	return resp_.S, resp_.Attributes, err_
}

// Updates information about the node.
// `flags` may be any of `NODE_ATTRIBUTE_FLAG_*`.
//
// This method requires following rights: `OPEN_RIGHT_WRITABLE`.
func (p *BaseSocketInterface) SetAttr(flags uint32, attributes fuchsiaio.NodeAttributes) (int32, error) {
	req_ := &baseSocketSetAttrRequest{
		Flags:      flags,
		Attributes: attributes,
	}
	resp_ := &baseSocketSetAttrResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(BaseSocketSetAttrGenOrdinal, req_, resp_, BaseSocketSetAttrOrdinal, BaseSocketSetAttrGenOrdinal)
	return resp_.S, err_
}

// Acquires the `Directory.Open` rights and flags used to access this file.
//
// This method does not require any rights.
// This method has the same functionality as GetFlags for File and is
// meant as an in-progress replacement.
func (p *BaseSocketInterface) NodeGetFlags() (int32, uint32, error) {
	var req_ _bindings.Message
	resp_ := &baseSocketNodeGetFlagsResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(BaseSocketNodeGetFlagsGenOrdinal, req_, resp_, BaseSocketNodeGetFlagsOrdinal, BaseSocketNodeGetFlagsGenOrdinal)
	return resp_.S, resp_.Flags, err_
}

// Changes the `Directory.Open` flags used to access the file.
// Supported flags which can be turned on / off:
// - `OPEN_FLAG_APPEND`
//
// This method does not require any rights.
// This method has the same functionality as SetFlags for File and is
// meant as an in-progress replacement.
func (p *BaseSocketInterface) NodeSetFlags(flags uint32) (int32, error) {
	req_ := &baseSocketNodeSetFlagsRequest{
		Flags: flags,
	}
	resp_ := &baseSocketNodeSetFlagsResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(BaseSocketNodeSetFlagsGenOrdinal, req_, resp_, BaseSocketNodeSetFlagsOrdinal, BaseSocketNodeSetFlagsGenOrdinal)
	return resp_.S, err_
}

// Sets the local address used for the socket.
func (p *BaseSocketInterface) Bind(addr []uint8) (BaseSocketBindResult, error) {
	req_ := &baseSocketBindRequest{
		Addr: addr,
	}
	resp_ := &baseSocketBindResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(BaseSocketBindGenOrdinal, req_, resp_, BaseSocketBindOrdinal, BaseSocketBindGenOrdinal)
	return resp_.Result, err_
}

// Initiates a connection to a remote address.
func (p *BaseSocketInterface) Connect(addr []uint8) (BaseSocketConnectResult, error) {
	req_ := &baseSocketConnectRequest{
		Addr: addr,
	}
	resp_ := &baseSocketConnectResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(BaseSocketConnectGenOrdinal, req_, resp_, BaseSocketConnectOrdinal, BaseSocketConnectGenOrdinal)
	return resp_.Result, err_
}

// Retrieves the local socket address.
func (p *BaseSocketInterface) GetSockName() (BaseSocketGetSockNameResult, error) {
	var req_ _bindings.Message
	resp_ := &baseSocketGetSockNameResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(BaseSocketGetSockNameGenOrdinal, req_, resp_, BaseSocketGetSockNameOrdinal, BaseSocketGetSockNameGenOrdinal)
	return resp_.Result, err_
}

// Retrieves the remote socket address.
func (p *BaseSocketInterface) GetPeerName() (BaseSocketGetPeerNameResult, error) {
	var req_ _bindings.Message
	resp_ := &baseSocketGetPeerNameResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(BaseSocketGetPeerNameGenOrdinal, req_, resp_, BaseSocketGetPeerNameOrdinal, BaseSocketGetPeerNameGenOrdinal)
	return resp_.Result, err_
}

// Sets the value of a socket option.
func (p *BaseSocketInterface) SetSockOpt(level int16, optname int16, optval []uint8) (BaseSocketSetSockOptResult, error) {
	req_ := &baseSocketSetSockOptRequest{
		Level:   level,
		Optname: optname,
		Optval:  optval,
	}
	resp_ := &baseSocketSetSockOptResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(BaseSocketSetSockOptGenOrdinal, req_, resp_, BaseSocketSetSockOptOrdinal, BaseSocketSetSockOptGenOrdinal)
	return resp_.Result, err_
}

// Retrieves the value of a socket option.
func (p *BaseSocketInterface) GetSockOpt(level int16, optname int16) (BaseSocketGetSockOptResult, error) {
	req_ := &baseSocketGetSockOptRequest{
		Level:   level,
		Optname: optname,
	}
	resp_ := &baseSocketGetSockOptResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(BaseSocketGetSockOptGenOrdinal, req_, resp_, BaseSocketGetSockOptOrdinal, BaseSocketGetSockOptGenOrdinal)
	return resp_.Result, err_
}

// A network socket.
//
// Once a socket has been retrieved from a `Provider`, this interface is then used to further
// configure and use the socket. This interface is essentially POSIX. Its implementation must
// support Linux-specific arguments to {Get,Set}SockOpt.
//
// All methods on this type are nonblocking; their exact behaviors match their Linux counterparts.
//
// *Warning:* This protocol is not yet ready for direct use by clients. Instead, clients should
// use the BSD sockets API to interact with sockets. We plan to change this protocol substantially
// and clients that couple directly to this protocol will make those changes more difficult.
type BaseSocket interface {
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
	Bind(addr []uint8) (BaseSocketBindResult, error)
	// Initiates a connection to a remote address.
	Connect(addr []uint8) (BaseSocketConnectResult, error)
	// Retrieves the local socket address.
	GetSockName() (BaseSocketGetSockNameResult, error)
	// Retrieves the remote socket address.
	GetPeerName() (BaseSocketGetPeerNameResult, error)
	// Sets the value of a socket option.
	SetSockOpt(level int16, optname int16, optval []uint8) (BaseSocketSetSockOptResult, error)
	// Retrieves the value of a socket option.
	GetSockOpt(level int16, optname int16) (BaseSocketGetSockOptResult, error)
}

type BaseSocketTransitionalBase struct{}

func (_ *BaseSocketTransitionalBase) NodeGetFlags() (int32, uint32, error) {
	panic("Not Implemented")
}
func (_ *BaseSocketTransitionalBase) NodeSetFlags(flags uint32) (int32, error) {
	panic("Not Implemented")
}

type BaseSocketInterfaceRequest _bindings.InterfaceRequest

func NewBaseSocketInterfaceRequest() (BaseSocketInterfaceRequest, *BaseSocketInterface, error) {
	req, cli, err := _bindings.NewInterfaceRequest()
	return BaseSocketInterfaceRequest(req), (*BaseSocketInterface)(cli), err
}

type BaseSocketStub struct {
	Impl BaseSocket
}

func (s_ *BaseSocketStub) DispatchImplWithCtx(ordinal_ uint64, ctx_ _bindings.MarshalerContext, data_ []byte, handles_ []_zx.Handle) (_bindings.Message, bool, error) {
	switch ordinal_ {
	case BaseSocketCloneOrdinal:
		fallthrough
	case BaseSocketCloneGenOrdinal:
		in_ := baseSocketCloneRequest{}
		if _, _, err_ := _bindings.UnmarshalWithContext(ctx_, data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		err_ := s_.Impl.Clone(in_.Flags, in_.Object)
		return nil, false, err_
	case BaseSocketCloseOrdinal:
		fallthrough
	case BaseSocketCloseGenOrdinal:
		s, err_ := s_.Impl.Close()
		out_ := baseSocketCloseResponse{}
		out_.S = s
		return &out_, true, err_
	case BaseSocketDescribeOrdinal:
		fallthrough
	case BaseSocketDescribeGenOrdinal:
		info, err_ := s_.Impl.Describe()
		out_ := baseSocketDescribeResponse{}
		out_.Info = info
		return &out_, true, err_
	case BaseSocketSyncOrdinal:
		fallthrough
	case BaseSocketSyncGenOrdinal:
		s, err_ := s_.Impl.Sync()
		out_ := baseSocketSyncResponse{}
		out_.S = s
		return &out_, true, err_
	case BaseSocketGetAttrOrdinal:
		fallthrough
	case BaseSocketGetAttrGenOrdinal:
		s, attributes, err_ := s_.Impl.GetAttr()
		out_ := baseSocketGetAttrResponse{}
		out_.S = s
		out_.Attributes = attributes
		return &out_, true, err_
	case BaseSocketSetAttrOrdinal:
		fallthrough
	case BaseSocketSetAttrGenOrdinal:
		in_ := baseSocketSetAttrRequest{}
		if _, _, err_ := _bindings.UnmarshalWithContext(ctx_, data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		s, err_ := s_.Impl.SetAttr(in_.Flags, in_.Attributes)
		out_ := baseSocketSetAttrResponse{}
		out_.S = s
		return &out_, true, err_
	case BaseSocketNodeGetFlagsOrdinal:
		fallthrough
	case BaseSocketNodeGetFlagsGenOrdinal:
		s, flags, err_ := s_.Impl.NodeGetFlags()
		out_ := baseSocketNodeGetFlagsResponse{}
		out_.S = s
		out_.Flags = flags
		return &out_, true, err_
	case BaseSocketNodeSetFlagsOrdinal:
		fallthrough
	case BaseSocketNodeSetFlagsGenOrdinal:
		in_ := baseSocketNodeSetFlagsRequest{}
		if _, _, err_ := _bindings.UnmarshalWithContext(ctx_, data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		s, err_ := s_.Impl.NodeSetFlags(in_.Flags)
		out_ := baseSocketNodeSetFlagsResponse{}
		out_.S = s
		return &out_, true, err_
	case BaseSocketBindOrdinal:
		fallthrough
	case BaseSocketBindGenOrdinal:
		in_ := baseSocketBindRequest{}
		if _, _, err_ := _bindings.UnmarshalWithContext(ctx_, data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		result, err_ := s_.Impl.Bind(in_.Addr)
		out_ := baseSocketBindResponse{}
		out_.Result = result
		return &out_, true, err_
	case BaseSocketConnectOrdinal:
		fallthrough
	case BaseSocketConnectGenOrdinal:
		in_ := baseSocketConnectRequest{}
		if _, _, err_ := _bindings.UnmarshalWithContext(ctx_, data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		result, err_ := s_.Impl.Connect(in_.Addr)
		out_ := baseSocketConnectResponse{}
		out_.Result = result
		return &out_, true, err_
	case BaseSocketGetSockNameOrdinal:
		fallthrough
	case BaseSocketGetSockNameGenOrdinal:
		result, err_ := s_.Impl.GetSockName()
		out_ := baseSocketGetSockNameResponse{}
		out_.Result = result
		return &out_, true, err_
	case BaseSocketGetPeerNameOrdinal:
		fallthrough
	case BaseSocketGetPeerNameGenOrdinal:
		result, err_ := s_.Impl.GetPeerName()
		out_ := baseSocketGetPeerNameResponse{}
		out_.Result = result
		return &out_, true, err_
	case BaseSocketSetSockOptOrdinal:
		fallthrough
	case BaseSocketSetSockOptGenOrdinal:
		in_ := baseSocketSetSockOptRequest{}
		if _, _, err_ := _bindings.UnmarshalWithContext(ctx_, data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		result, err_ := s_.Impl.SetSockOpt(in_.Level, in_.Optname, in_.Optval)
		out_ := baseSocketSetSockOptResponse{}
		out_.Result = result
		return &out_, true, err_
	case BaseSocketGetSockOptOrdinal:
		fallthrough
	case BaseSocketGetSockOptGenOrdinal:
		in_ := baseSocketGetSockOptRequest{}
		if _, _, err_ := _bindings.UnmarshalWithContext(ctx_, data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		result, err_ := s_.Impl.GetSockOpt(in_.Level, in_.Optname)
		out_ := baseSocketGetSockOptResponse{}
		out_.Result = result
		return &out_, true, err_
	}
	return nil, false, _bindings.ErrUnknownOrdinal
}

type BaseSocketService struct {
	_bindings.BindingSet
}

func (s *BaseSocketService) Add(impl BaseSocket, c _zx.Channel, onError func(error)) (_bindings.BindingKey, error) {
	return s.BindingSet.Add(&BaseSocketStub{Impl: impl}, c, onError)
}

func (s *BaseSocketService) EventProxyFor(key _bindings.BindingKey) (*BaseSocketEventProxy, bool) {
	pxy, err := s.BindingSet.ProxyFor(key)
	return (*BaseSocketEventProxy)(pxy), err
}

type BaseSocketEventProxy _bindings.ChannelProxy

func (p *BaseSocketEventProxy) OnOpen(s int32, info *fuchsiaio.NodeInfo) error {
	event_ := &baseSocketOnOpenResponse{
		S:    s,
		Info: info,
	}
	return ((*_bindings.ChannelProxy)(p)).Send(BaseSocketOnOpenGenOrdinal, event_)
}

const (
	DatagramSocketCloneOrdinal           uint64 = 0x17fe6a4c00000000
	DatagramSocketCloneGenOrdinal        uint64 = 0x5a61678f293ce16f
	DatagramSocketCloseOrdinal           uint64 = 0x52b9568700000000
	DatagramSocketCloseGenOrdinal        uint64 = 0x5309c5bd1c33dc44
	DatagramSocketDescribeOrdinal        uint64 = 0x1f62df5e00000000
	DatagramSocketDescribeGenOrdinal     uint64 = 0xffcec215078dea0
	DatagramSocketOnOpenOrdinal          uint64 = 0x4700a7bd00000000
	DatagramSocketOnOpenGenOrdinal       uint64 = 0x7fc7bbb1dbfd1972
	DatagramSocketSyncOrdinal            uint64 = 0x62423faa00000000
	DatagramSocketSyncGenOrdinal         uint64 = 0x189d88326c18b519
	DatagramSocketGetAttrOrdinal         uint64 = 0x4585e7c800000000
	DatagramSocketGetAttrGenOrdinal      uint64 = 0x78985e216314dafd
	DatagramSocketSetAttrOrdinal         uint64 = 0xbd5559a00000000
	DatagramSocketSetAttrGenOrdinal      uint64 = 0x4186c0f40d938f46
	DatagramSocketNodeGetFlagsOrdinal    uint64 = 0x3c24c22300000000
	DatagramSocketNodeGetFlagsGenOrdinal uint64 = 0x5b88fffb8eda3aa1
	DatagramSocketNodeSetFlagsOrdinal    uint64 = 0x46940c1600000000
	DatagramSocketNodeSetFlagsGenOrdinal uint64 = 0x5295b76c71fde733
	DatagramSocketBindOrdinal            uint64 = 0x11ebbc3c00000000
	DatagramSocketBindGenOrdinal         uint64 = 0xf8457e6b05e15bc
	DatagramSocketConnectOrdinal         uint64 = 0x62cb94300000000
	DatagramSocketConnectGenOrdinal      uint64 = 0x17abeee0b9843bb1
	DatagramSocketGetSockNameOrdinal     uint64 = 0x7c14255c00000000
	DatagramSocketGetSockNameGenOrdinal  uint64 = 0x41a618ef19a91f9d
	DatagramSocketGetPeerNameOrdinal     uint64 = 0x4beee9b000000000
	DatagramSocketGetPeerNameGenOrdinal  uint64 = 0x4009d08a4beb5e95
	DatagramSocketSetSockOptOrdinal      uint64 = 0x497c444100000000
	DatagramSocketSetSockOptGenOrdinal   uint64 = 0x93c6f802203e6f1
	DatagramSocketGetSockOptOrdinal      uint64 = 0x3b2b8b3d00000000
	DatagramSocketGetSockOptGenOrdinal   uint64 = 0x6dfaf70f0ed40544
	DatagramSocketShutdownOrdinal        uint64 = 0x6d3a731c00000000
	DatagramSocketShutdownGenOrdinal     uint64 = 0x3c6058976bced940
	DatagramSocketRecvMsgOrdinal         uint64 = 0x50d7e5d00000000
	DatagramSocketRecvMsgGenOrdinal      uint64 = 0x715341bb02f02b7a
	DatagramSocketSendMsgOrdinal         uint64 = 0x3e2187f300000000
	DatagramSocketSendMsgGenOrdinal      uint64 = 0x359b626d62a7f17b
)

type datagramSocketCloneRequest struct {
	_      struct{}                       `fidl:"s,8,0" fidl_size_v1:"8" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"0"`
	Flags  uint32                         `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Object fuchsiaio.NodeInterfaceRequest `fidl:"4,0" fidl_offset_v1:"4" fidl_offset_v1_no_ee:"4"`
}

var _mdatagramSocketCloneRequest = _bindings.CreateLazyMarshaler(datagramSocketCloneRequest{})

func (msg *datagramSocketCloneRequest) Marshaler() _bindings.Marshaler {
	return _mdatagramSocketCloneRequest
}

type datagramSocketCloseResponse struct {
	_ struct{} `fidl:"s,8,0" fidl_size_v1:"8" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"0"`
	S int32    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mdatagramSocketCloseResponse = _bindings.CreateLazyMarshaler(datagramSocketCloseResponse{})

func (msg *datagramSocketCloseResponse) Marshaler() _bindings.Marshaler {
	return _mdatagramSocketCloseResponse
}

type datagramSocketDescribeResponse struct {
	_    struct{}           `fidl:"s,32,0" fidl_size_v1:"24" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"0"`
	Info fuchsiaio.NodeInfo `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mdatagramSocketDescribeResponse = _bindings.CreateLazyMarshaler(datagramSocketDescribeResponse{})

func (msg *datagramSocketDescribeResponse) Marshaler() _bindings.Marshaler {
	return _mdatagramSocketDescribeResponse
}

type datagramSocketOnOpenResponse struct {
	_    struct{}            `fidl:"s,16,0" fidl_size_v1:"32" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"32" fidl_alignment_v1_no_ee:"0"`
	S    int32               `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Info *fuchsiaio.NodeInfo `fidl:"8" fidl_offset_v1:"8" fidl_offset_v1_no_ee:"8"`
}

var _mdatagramSocketOnOpenResponse = _bindings.CreateLazyMarshaler(datagramSocketOnOpenResponse{})

func (msg *datagramSocketOnOpenResponse) Marshaler() _bindings.Marshaler {
	return _mdatagramSocketOnOpenResponse
}

type datagramSocketSyncResponse struct {
	_ struct{} `fidl:"s,8,0" fidl_size_v1:"8" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"0"`
	S int32    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mdatagramSocketSyncResponse = _bindings.CreateLazyMarshaler(datagramSocketSyncResponse{})

func (msg *datagramSocketSyncResponse) Marshaler() _bindings.Marshaler {
	return _mdatagramSocketSyncResponse
}

type datagramSocketGetAttrResponse struct {
	_          struct{}                 `fidl:"s,64,0" fidl_size_v1:"64" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"64" fidl_alignment_v1_no_ee:"0"`
	S          int32                    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Attributes fuchsiaio.NodeAttributes `fidl:"8" fidl_offset_v1:"8" fidl_offset_v1_no_ee:"8"`
}

var _mdatagramSocketGetAttrResponse = _bindings.CreateLazyMarshaler(datagramSocketGetAttrResponse{})

func (msg *datagramSocketGetAttrResponse) Marshaler() _bindings.Marshaler {
	return _mdatagramSocketGetAttrResponse
}

type datagramSocketSetAttrRequest struct {
	_          struct{}                 `fidl:"s,64,0" fidl_size_v1:"64" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"64" fidl_alignment_v1_no_ee:"0"`
	Flags      uint32                   `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Attributes fuchsiaio.NodeAttributes `fidl:"8" fidl_offset_v1:"8" fidl_offset_v1_no_ee:"8"`
}

var _mdatagramSocketSetAttrRequest = _bindings.CreateLazyMarshaler(datagramSocketSetAttrRequest{})

func (msg *datagramSocketSetAttrRequest) Marshaler() _bindings.Marshaler {
	return _mdatagramSocketSetAttrRequest
}

type datagramSocketSetAttrResponse struct {
	_ struct{} `fidl:"s,8,0" fidl_size_v1:"8" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"0"`
	S int32    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mdatagramSocketSetAttrResponse = _bindings.CreateLazyMarshaler(datagramSocketSetAttrResponse{})

func (msg *datagramSocketSetAttrResponse) Marshaler() _bindings.Marshaler {
	return _mdatagramSocketSetAttrResponse
}

type datagramSocketNodeGetFlagsResponse struct {
	_     struct{} `fidl:"s,8,0" fidl_size_v1:"8" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"0"`
	S     int32    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Flags uint32   `fidl:"4" fidl_offset_v1:"4" fidl_offset_v1_no_ee:"4"`
}

var _mdatagramSocketNodeGetFlagsResponse = _bindings.CreateLazyMarshaler(datagramSocketNodeGetFlagsResponse{})

func (msg *datagramSocketNodeGetFlagsResponse) Marshaler() _bindings.Marshaler {
	return _mdatagramSocketNodeGetFlagsResponse
}

type datagramSocketNodeSetFlagsRequest struct {
	_     struct{} `fidl:"s,8,0" fidl_size_v1:"8" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"0"`
	Flags uint32   `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mdatagramSocketNodeSetFlagsRequest = _bindings.CreateLazyMarshaler(datagramSocketNodeSetFlagsRequest{})

func (msg *datagramSocketNodeSetFlagsRequest) Marshaler() _bindings.Marshaler {
	return _mdatagramSocketNodeSetFlagsRequest
}

type datagramSocketNodeSetFlagsResponse struct {
	_ struct{} `fidl:"s,8,0" fidl_size_v1:"8" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"0"`
	S int32    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mdatagramSocketNodeSetFlagsResponse = _bindings.CreateLazyMarshaler(datagramSocketNodeSetFlagsResponse{})

func (msg *datagramSocketNodeSetFlagsResponse) Marshaler() _bindings.Marshaler {
	return _mdatagramSocketNodeSetFlagsResponse
}

type datagramSocketBindRequest struct {
	_    struct{} `fidl:"s,16,0" fidl_size_v1:"16" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"0"`
	Addr []uint8  `fidl:"0,128" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mdatagramSocketBindRequest = _bindings.CreateLazyMarshaler(datagramSocketBindRequest{})

func (msg *datagramSocketBindRequest) Marshaler() _bindings.Marshaler {
	return _mdatagramSocketBindRequest
}

type datagramSocketBindResponse struct {
	_      struct{}             `fidl:"s,8,0" fidl_size_v1:"24" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"0"`
	Result BaseSocketBindResult `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mdatagramSocketBindResponse = _bindings.CreateLazyMarshaler(datagramSocketBindResponse{})

func (msg *datagramSocketBindResponse) Marshaler() _bindings.Marshaler {
	return _mdatagramSocketBindResponse
}

type datagramSocketConnectRequest struct {
	_    struct{} `fidl:"s,16,0" fidl_size_v1:"16" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"0"`
	Addr []uint8  `fidl:"0,128" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mdatagramSocketConnectRequest = _bindings.CreateLazyMarshaler(datagramSocketConnectRequest{})

func (msg *datagramSocketConnectRequest) Marshaler() _bindings.Marshaler {
	return _mdatagramSocketConnectRequest
}

type datagramSocketConnectResponse struct {
	_      struct{}                `fidl:"s,8,0" fidl_size_v1:"24" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"0"`
	Result BaseSocketConnectResult `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mdatagramSocketConnectResponse = _bindings.CreateLazyMarshaler(datagramSocketConnectResponse{})

func (msg *datagramSocketConnectResponse) Marshaler() _bindings.Marshaler {
	return _mdatagramSocketConnectResponse
}

type datagramSocketGetSockNameResponse struct {
	_      struct{}                    `fidl:"s,24,0" fidl_size_v1:"24" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"0"`
	Result BaseSocketGetSockNameResult `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mdatagramSocketGetSockNameResponse = _bindings.CreateLazyMarshaler(datagramSocketGetSockNameResponse{})

func (msg *datagramSocketGetSockNameResponse) Marshaler() _bindings.Marshaler {
	return _mdatagramSocketGetSockNameResponse
}

type datagramSocketGetPeerNameResponse struct {
	_      struct{}                    `fidl:"s,24,0" fidl_size_v1:"24" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"0"`
	Result BaseSocketGetPeerNameResult `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mdatagramSocketGetPeerNameResponse = _bindings.CreateLazyMarshaler(datagramSocketGetPeerNameResponse{})

func (msg *datagramSocketGetPeerNameResponse) Marshaler() _bindings.Marshaler {
	return _mdatagramSocketGetPeerNameResponse
}

type datagramSocketSetSockOptRequest struct {
	_       struct{} `fidl:"s,24,0" fidl_size_v1:"24" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"0"`
	Level   int16    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Optname int16    `fidl:"2" fidl_offset_v1:"2" fidl_offset_v1_no_ee:"2"`
	Optval  []uint8  `fidl:"8,900" fidl_offset_v1:"8" fidl_offset_v1_no_ee:"8"`
}

var _mdatagramSocketSetSockOptRequest = _bindings.CreateLazyMarshaler(datagramSocketSetSockOptRequest{})

func (msg *datagramSocketSetSockOptRequest) Marshaler() _bindings.Marshaler {
	return _mdatagramSocketSetSockOptRequest
}

type datagramSocketSetSockOptResponse struct {
	_      struct{}                   `fidl:"s,8,0" fidl_size_v1:"24" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"0"`
	Result BaseSocketSetSockOptResult `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mdatagramSocketSetSockOptResponse = _bindings.CreateLazyMarshaler(datagramSocketSetSockOptResponse{})

func (msg *datagramSocketSetSockOptResponse) Marshaler() _bindings.Marshaler {
	return _mdatagramSocketSetSockOptResponse
}

type datagramSocketGetSockOptRequest struct {
	_       struct{} `fidl:"s,8,0" fidl_size_v1:"8" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"0"`
	Level   int16    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Optname int16    `fidl:"2" fidl_offset_v1:"2" fidl_offset_v1_no_ee:"2"`
}

var _mdatagramSocketGetSockOptRequest = _bindings.CreateLazyMarshaler(datagramSocketGetSockOptRequest{})

func (msg *datagramSocketGetSockOptRequest) Marshaler() _bindings.Marshaler {
	return _mdatagramSocketGetSockOptRequest
}

type datagramSocketGetSockOptResponse struct {
	_      struct{}                   `fidl:"s,24,0" fidl_size_v1:"24" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"0"`
	Result BaseSocketGetSockOptResult `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mdatagramSocketGetSockOptResponse = _bindings.CreateLazyMarshaler(datagramSocketGetSockOptResponse{})

func (msg *datagramSocketGetSockOptResponse) Marshaler() _bindings.Marshaler {
	return _mdatagramSocketGetSockOptResponse
}

type datagramSocketShutdownRequest struct {
	_   struct{} `fidl:"s,8,0" fidl_size_v1:"8" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"0"`
	How int16    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mdatagramSocketShutdownRequest = _bindings.CreateLazyMarshaler(datagramSocketShutdownRequest{})

func (msg *datagramSocketShutdownRequest) Marshaler() _bindings.Marshaler {
	return _mdatagramSocketShutdownRequest
}

type datagramSocketShutdownResponse struct {
	_      struct{}                     `fidl:"s,8,0" fidl_size_v1:"24" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"0"`
	Result DatagramSocketShutdownResult `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mdatagramSocketShutdownResponse = _bindings.CreateLazyMarshaler(datagramSocketShutdownResponse{})

func (msg *datagramSocketShutdownResponse) Marshaler() _bindings.Marshaler {
	return _mdatagramSocketShutdownResponse
}

type datagramSocketRecvMsgRequest struct {
	_          struct{} `fidl:"s,16,0" fidl_size_v1:"16" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"0"`
	AddrLen    uint32   `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	DataLen    uint32   `fidl:"4" fidl_offset_v1:"4" fidl_offset_v1_no_ee:"4"`
	ControlLen uint32   `fidl:"8" fidl_offset_v1:"8" fidl_offset_v1_no_ee:"8"`
	Flags      int16    `fidl:"12" fidl_offset_v1:"12" fidl_offset_v1_no_ee:"12"`
}

var _mdatagramSocketRecvMsgRequest = _bindings.CreateLazyMarshaler(datagramSocketRecvMsgRequest{})

func (msg *datagramSocketRecvMsgRequest) Marshaler() _bindings.Marshaler {
	return _mdatagramSocketRecvMsgRequest
}

type datagramSocketRecvMsgResponse struct {
	_      struct{}                    `fidl:"s,64,0" fidl_size_v1:"24" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"0"`
	Result DatagramSocketRecvMsgResult `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mdatagramSocketRecvMsgResponse = _bindings.CreateLazyMarshaler(datagramSocketRecvMsgResponse{})

func (msg *datagramSocketRecvMsgResponse) Marshaler() _bindings.Marshaler {
	return _mdatagramSocketRecvMsgResponse
}

type datagramSocketSendMsgRequest struct {
	_       struct{} `fidl:"s,56,0" fidl_size_v1:"56" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"56" fidl_alignment_v1_no_ee:"0"`
	Addr    []uint8  `fidl:"0,128" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Data    []uint8  `fidl:"16," fidl_offset_v1:"16" fidl_offset_v1_no_ee:"16"`
	Control []uint8  `fidl:"32," fidl_offset_v1:"32" fidl_offset_v1_no_ee:"32"`
	Flags   int16    `fidl:"48" fidl_offset_v1:"48" fidl_offset_v1_no_ee:"48"`
}

var _mdatagramSocketSendMsgRequest = _bindings.CreateLazyMarshaler(datagramSocketSendMsgRequest{})

func (msg *datagramSocketSendMsgRequest) Marshaler() _bindings.Marshaler {
	return _mdatagramSocketSendMsgRequest
}

type datagramSocketSendMsgResponse struct {
	_      struct{}                    `fidl:"s,16,0" fidl_size_v1:"24" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"0"`
	Result DatagramSocketSendMsgResult `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mdatagramSocketSendMsgResponse = _bindings.CreateLazyMarshaler(datagramSocketSendMsgResponse{})

func (msg *datagramSocketSendMsgResponse) Marshaler() _bindings.Marshaler {
	return _mdatagramSocketSendMsgResponse
}

type DatagramSocketInterface _bindings.ChannelProxy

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
func (p *DatagramSocketInterface) Clone(flags uint32, object fuchsiaio.NodeInterfaceRequest) error {
	req_ := &datagramSocketCloneRequest{
		Flags:  flags,
		Object: object,
	}
	err_ := ((*_bindings.ChannelProxy)(p)).Send(DatagramSocketCloneGenOrdinal, req_)
	return err_
}

// Terminates connection with object.
//
// This method does not require any rights.
func (p *DatagramSocketInterface) Close() (int32, error) {
	var req_ _bindings.Message
	resp_ := &datagramSocketCloseResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(DatagramSocketCloseGenOrdinal, req_, resp_, DatagramSocketCloseOrdinal, DatagramSocketCloseGenOrdinal)
	return resp_.S, err_
}

// Returns extra information about the type of the object.
// If the `Describe` operation fails, the connection is closed.
//
// This method does not require any rights.
func (p *DatagramSocketInterface) Describe() (fuchsiaio.NodeInfo, error) {
	var req_ _bindings.Message
	resp_ := &datagramSocketDescribeResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(DatagramSocketDescribeGenOrdinal, req_, resp_, DatagramSocketDescribeOrdinal, DatagramSocketDescribeGenOrdinal)
	return resp_.Info, err_
}

// An event produced eagerly by a FIDL server if requested by `OPEN_FLAG_DESCRIBE`.
//
// Indicates the success or failure of the open operation, and optionally describes the
// object. If the status is `ZX_OK`, `info` contains descriptive information about the object
// (the same as would be returned by `Describe`).
func (p *DatagramSocketInterface) ExpectOnOpen() (int32, *fuchsiaio.NodeInfo, error) {
	resp_ := &datagramSocketOnOpenResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Recv(DatagramSocketOnOpenOrdinal, resp_, DatagramSocketOnOpenGenOrdinal)
	return resp_.S, resp_.Info, err_
}

// Synchronizes updates to the node to the underlying media, if it exists.
//
// This method does not require any rights.
func (p *DatagramSocketInterface) Sync() (int32, error) {
	var req_ _bindings.Message
	resp_ := &datagramSocketSyncResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(DatagramSocketSyncGenOrdinal, req_, resp_, DatagramSocketSyncOrdinal, DatagramSocketSyncGenOrdinal)
	return resp_.S, err_
}

// Acquires information about the node.
//
// This method does not require any rights.
func (p *DatagramSocketInterface) GetAttr() (int32, fuchsiaio.NodeAttributes, error) {
	var req_ _bindings.Message
	resp_ := &datagramSocketGetAttrResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(DatagramSocketGetAttrGenOrdinal, req_, resp_, DatagramSocketGetAttrOrdinal, DatagramSocketGetAttrGenOrdinal)
	return resp_.S, resp_.Attributes, err_
}

// Updates information about the node.
// `flags` may be any of `NODE_ATTRIBUTE_FLAG_*`.
//
// This method requires following rights: `OPEN_RIGHT_WRITABLE`.
func (p *DatagramSocketInterface) SetAttr(flags uint32, attributes fuchsiaio.NodeAttributes) (int32, error) {
	req_ := &datagramSocketSetAttrRequest{
		Flags:      flags,
		Attributes: attributes,
	}
	resp_ := &datagramSocketSetAttrResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(DatagramSocketSetAttrGenOrdinal, req_, resp_, DatagramSocketSetAttrOrdinal, DatagramSocketSetAttrGenOrdinal)
	return resp_.S, err_
}

// Acquires the `Directory.Open` rights and flags used to access this file.
//
// This method does not require any rights.
// This method has the same functionality as GetFlags for File and is
// meant as an in-progress replacement.
func (p *DatagramSocketInterface) NodeGetFlags() (int32, uint32, error) {
	var req_ _bindings.Message
	resp_ := &datagramSocketNodeGetFlagsResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(DatagramSocketNodeGetFlagsGenOrdinal, req_, resp_, DatagramSocketNodeGetFlagsOrdinal, DatagramSocketNodeGetFlagsGenOrdinal)
	return resp_.S, resp_.Flags, err_
}

// Changes the `Directory.Open` flags used to access the file.
// Supported flags which can be turned on / off:
// - `OPEN_FLAG_APPEND`
//
// This method does not require any rights.
// This method has the same functionality as SetFlags for File and is
// meant as an in-progress replacement.
func (p *DatagramSocketInterface) NodeSetFlags(flags uint32) (int32, error) {
	req_ := &datagramSocketNodeSetFlagsRequest{
		Flags: flags,
	}
	resp_ := &datagramSocketNodeSetFlagsResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(DatagramSocketNodeSetFlagsGenOrdinal, req_, resp_, DatagramSocketNodeSetFlagsOrdinal, DatagramSocketNodeSetFlagsGenOrdinal)
	return resp_.S, err_
}

// Sets the local address used for the socket.
func (p *DatagramSocketInterface) Bind(addr []uint8) (BaseSocketBindResult, error) {
	req_ := &datagramSocketBindRequest{
		Addr: addr,
	}
	resp_ := &datagramSocketBindResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(DatagramSocketBindGenOrdinal, req_, resp_, DatagramSocketBindOrdinal, DatagramSocketBindGenOrdinal)
	return resp_.Result, err_
}

// Initiates a connection to a remote address.
func (p *DatagramSocketInterface) Connect(addr []uint8) (BaseSocketConnectResult, error) {
	req_ := &datagramSocketConnectRequest{
		Addr: addr,
	}
	resp_ := &datagramSocketConnectResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(DatagramSocketConnectGenOrdinal, req_, resp_, DatagramSocketConnectOrdinal, DatagramSocketConnectGenOrdinal)
	return resp_.Result, err_
}

// Retrieves the local socket address.
func (p *DatagramSocketInterface) GetSockName() (BaseSocketGetSockNameResult, error) {
	var req_ _bindings.Message
	resp_ := &datagramSocketGetSockNameResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(DatagramSocketGetSockNameGenOrdinal, req_, resp_, DatagramSocketGetSockNameOrdinal, DatagramSocketGetSockNameGenOrdinal)
	return resp_.Result, err_
}

// Retrieves the remote socket address.
func (p *DatagramSocketInterface) GetPeerName() (BaseSocketGetPeerNameResult, error) {
	var req_ _bindings.Message
	resp_ := &datagramSocketGetPeerNameResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(DatagramSocketGetPeerNameGenOrdinal, req_, resp_, DatagramSocketGetPeerNameOrdinal, DatagramSocketGetPeerNameGenOrdinal)
	return resp_.Result, err_
}

// Sets the value of a socket option.
func (p *DatagramSocketInterface) SetSockOpt(level int16, optname int16, optval []uint8) (BaseSocketSetSockOptResult, error) {
	req_ := &datagramSocketSetSockOptRequest{
		Level:   level,
		Optname: optname,
		Optval:  optval,
	}
	resp_ := &datagramSocketSetSockOptResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(DatagramSocketSetSockOptGenOrdinal, req_, resp_, DatagramSocketSetSockOptOrdinal, DatagramSocketSetSockOptGenOrdinal)
	return resp_.Result, err_
}

// Retrieves the value of a socket option.
func (p *DatagramSocketInterface) GetSockOpt(level int16, optname int16) (BaseSocketGetSockOptResult, error) {
	req_ := &datagramSocketGetSockOptRequest{
		Level:   level,
		Optname: optname,
	}
	resp_ := &datagramSocketGetSockOptResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(DatagramSocketGetSockOptGenOrdinal, req_, resp_, DatagramSocketGetSockOptOrdinal, DatagramSocketGetSockOptGenOrdinal)
	return resp_.Result, err_
}

// Shuts down part of the socket.
func (p *DatagramSocketInterface) Shutdown(how int16) (DatagramSocketShutdownResult, error) {
	req_ := &datagramSocketShutdownRequest{
		How: how,
	}
	resp_ := &datagramSocketShutdownResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(DatagramSocketShutdownGenOrdinal, req_, resp_, DatagramSocketShutdownOrdinal, DatagramSocketShutdownGenOrdinal)
	return resp_.Result, err_
}

// Receives a message from the socket.
func (p *DatagramSocketInterface) RecvMsg(addrLen uint32, dataLen uint32, controlLen uint32, flags int16) (DatagramSocketRecvMsgResult, error) {
	req_ := &datagramSocketRecvMsgRequest{
		AddrLen:    addrLen,
		DataLen:    dataLen,
		ControlLen: controlLen,
		Flags:      flags,
	}
	resp_ := &datagramSocketRecvMsgResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(DatagramSocketRecvMsgGenOrdinal, req_, resp_, DatagramSocketRecvMsgOrdinal, DatagramSocketRecvMsgGenOrdinal)
	return resp_.Result, err_
}

// Sends a message on the socket.
func (p *DatagramSocketInterface) SendMsg(addr []uint8, data []uint8, control []uint8, flags int16) (DatagramSocketSendMsgResult, error) {
	req_ := &datagramSocketSendMsgRequest{
		Addr:    addr,
		Data:    data,
		Control: control,
		Flags:   flags,
	}
	resp_ := &datagramSocketSendMsgResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(DatagramSocketSendMsgGenOrdinal, req_, resp_, DatagramSocketSendMsgOrdinal, DatagramSocketSendMsgGenOrdinal)
	return resp_.Result, err_
}

// A datagram socket.
//
// This type's [`fuchsia.io.Node/Describe`] method returns an eventpair which is used to signal
// additional information about the state of the socket such as readiness or shutdown-ness.
//
// All methods on this type are nonblocking; their exact behaviors match their Linux counterparts.
type DatagramSocket interface {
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
	Bind(addr []uint8) (BaseSocketBindResult, error)
	// Initiates a connection to a remote address.
	Connect(addr []uint8) (BaseSocketConnectResult, error)
	// Retrieves the local socket address.
	GetSockName() (BaseSocketGetSockNameResult, error)
	// Retrieves the remote socket address.
	GetPeerName() (BaseSocketGetPeerNameResult, error)
	// Sets the value of a socket option.
	SetSockOpt(level int16, optname int16, optval []uint8) (BaseSocketSetSockOptResult, error)
	// Retrieves the value of a socket option.
	GetSockOpt(level int16, optname int16) (BaseSocketGetSockOptResult, error)
	// Shuts down part of the socket.
	Shutdown(how int16) (DatagramSocketShutdownResult, error)
	// Receives a message from the socket.
	RecvMsg(addrLen uint32, dataLen uint32, controlLen uint32, flags int16) (DatagramSocketRecvMsgResult, error)
	// Sends a message on the socket.
	SendMsg(addr []uint8, data []uint8, control []uint8, flags int16) (DatagramSocketSendMsgResult, error)
}

type DatagramSocketTransitionalBase struct{}

func (_ *DatagramSocketTransitionalBase) NodeGetFlags() (int32, uint32, error) {
	panic("Not Implemented")
}
func (_ *DatagramSocketTransitionalBase) NodeSetFlags(flags uint32) (int32, error) {
	panic("Not Implemented")
}

type DatagramSocketInterfaceRequest _bindings.InterfaceRequest

func NewDatagramSocketInterfaceRequest() (DatagramSocketInterfaceRequest, *DatagramSocketInterface, error) {
	req, cli, err := _bindings.NewInterfaceRequest()
	return DatagramSocketInterfaceRequest(req), (*DatagramSocketInterface)(cli), err
}

type DatagramSocketStub struct {
	Impl DatagramSocket
}

func (s_ *DatagramSocketStub) DispatchImplWithCtx(ordinal_ uint64, ctx_ _bindings.MarshalerContext, data_ []byte, handles_ []_zx.Handle) (_bindings.Message, bool, error) {
	switch ordinal_ {
	case DatagramSocketCloneOrdinal:
		fallthrough
	case DatagramSocketCloneGenOrdinal:
		in_ := datagramSocketCloneRequest{}
		if _, _, err_ := _bindings.UnmarshalWithContext(ctx_, data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		err_ := s_.Impl.Clone(in_.Flags, in_.Object)
		return nil, false, err_
	case DatagramSocketCloseOrdinal:
		fallthrough
	case DatagramSocketCloseGenOrdinal:
		s, err_ := s_.Impl.Close()
		out_ := datagramSocketCloseResponse{}
		out_.S = s
		return &out_, true, err_
	case DatagramSocketDescribeOrdinal:
		fallthrough
	case DatagramSocketDescribeGenOrdinal:
		info, err_ := s_.Impl.Describe()
		out_ := datagramSocketDescribeResponse{}
		out_.Info = info
		return &out_, true, err_
	case DatagramSocketSyncOrdinal:
		fallthrough
	case DatagramSocketSyncGenOrdinal:
		s, err_ := s_.Impl.Sync()
		out_ := datagramSocketSyncResponse{}
		out_.S = s
		return &out_, true, err_
	case DatagramSocketGetAttrOrdinal:
		fallthrough
	case DatagramSocketGetAttrGenOrdinal:
		s, attributes, err_ := s_.Impl.GetAttr()
		out_ := datagramSocketGetAttrResponse{}
		out_.S = s
		out_.Attributes = attributes
		return &out_, true, err_
	case DatagramSocketSetAttrOrdinal:
		fallthrough
	case DatagramSocketSetAttrGenOrdinal:
		in_ := datagramSocketSetAttrRequest{}
		if _, _, err_ := _bindings.UnmarshalWithContext(ctx_, data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		s, err_ := s_.Impl.SetAttr(in_.Flags, in_.Attributes)
		out_ := datagramSocketSetAttrResponse{}
		out_.S = s
		return &out_, true, err_
	case DatagramSocketNodeGetFlagsOrdinal:
		fallthrough
	case DatagramSocketNodeGetFlagsGenOrdinal:
		s, flags, err_ := s_.Impl.NodeGetFlags()
		out_ := datagramSocketNodeGetFlagsResponse{}
		out_.S = s
		out_.Flags = flags
		return &out_, true, err_
	case DatagramSocketNodeSetFlagsOrdinal:
		fallthrough
	case DatagramSocketNodeSetFlagsGenOrdinal:
		in_ := datagramSocketNodeSetFlagsRequest{}
		if _, _, err_ := _bindings.UnmarshalWithContext(ctx_, data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		s, err_ := s_.Impl.NodeSetFlags(in_.Flags)
		out_ := datagramSocketNodeSetFlagsResponse{}
		out_.S = s
		return &out_, true, err_
	case DatagramSocketBindOrdinal:
		fallthrough
	case DatagramSocketBindGenOrdinal:
		in_ := datagramSocketBindRequest{}
		if _, _, err_ := _bindings.UnmarshalWithContext(ctx_, data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		result, err_ := s_.Impl.Bind(in_.Addr)
		out_ := datagramSocketBindResponse{}
		out_.Result = result
		return &out_, true, err_
	case DatagramSocketConnectOrdinal:
		fallthrough
	case DatagramSocketConnectGenOrdinal:
		in_ := datagramSocketConnectRequest{}
		if _, _, err_ := _bindings.UnmarshalWithContext(ctx_, data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		result, err_ := s_.Impl.Connect(in_.Addr)
		out_ := datagramSocketConnectResponse{}
		out_.Result = result
		return &out_, true, err_
	case DatagramSocketGetSockNameOrdinal:
		fallthrough
	case DatagramSocketGetSockNameGenOrdinal:
		result, err_ := s_.Impl.GetSockName()
		out_ := datagramSocketGetSockNameResponse{}
		out_.Result = result
		return &out_, true, err_
	case DatagramSocketGetPeerNameOrdinal:
		fallthrough
	case DatagramSocketGetPeerNameGenOrdinal:
		result, err_ := s_.Impl.GetPeerName()
		out_ := datagramSocketGetPeerNameResponse{}
		out_.Result = result
		return &out_, true, err_
	case DatagramSocketSetSockOptOrdinal:
		fallthrough
	case DatagramSocketSetSockOptGenOrdinal:
		in_ := datagramSocketSetSockOptRequest{}
		if _, _, err_ := _bindings.UnmarshalWithContext(ctx_, data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		result, err_ := s_.Impl.SetSockOpt(in_.Level, in_.Optname, in_.Optval)
		out_ := datagramSocketSetSockOptResponse{}
		out_.Result = result
		return &out_, true, err_
	case DatagramSocketGetSockOptOrdinal:
		fallthrough
	case DatagramSocketGetSockOptGenOrdinal:
		in_ := datagramSocketGetSockOptRequest{}
		if _, _, err_ := _bindings.UnmarshalWithContext(ctx_, data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		result, err_ := s_.Impl.GetSockOpt(in_.Level, in_.Optname)
		out_ := datagramSocketGetSockOptResponse{}
		out_.Result = result
		return &out_, true, err_
	case DatagramSocketShutdownOrdinal:
		fallthrough
	case DatagramSocketShutdownGenOrdinal:
		in_ := datagramSocketShutdownRequest{}
		if _, _, err_ := _bindings.UnmarshalWithContext(ctx_, data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		result, err_ := s_.Impl.Shutdown(in_.How)
		out_ := datagramSocketShutdownResponse{}
		out_.Result = result
		return &out_, true, err_
	case DatagramSocketRecvMsgOrdinal:
		fallthrough
	case DatagramSocketRecvMsgGenOrdinal:
		in_ := datagramSocketRecvMsgRequest{}
		if _, _, err_ := _bindings.UnmarshalWithContext(ctx_, data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		result, err_ := s_.Impl.RecvMsg(in_.AddrLen, in_.DataLen, in_.ControlLen, in_.Flags)
		out_ := datagramSocketRecvMsgResponse{}
		out_.Result = result
		return &out_, true, err_
	case DatagramSocketSendMsgOrdinal:
		fallthrough
	case DatagramSocketSendMsgGenOrdinal:
		in_ := datagramSocketSendMsgRequest{}
		if _, _, err_ := _bindings.UnmarshalWithContext(ctx_, data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		result, err_ := s_.Impl.SendMsg(in_.Addr, in_.Data, in_.Control, in_.Flags)
		out_ := datagramSocketSendMsgResponse{}
		out_.Result = result
		return &out_, true, err_
	}
	return nil, false, _bindings.ErrUnknownOrdinal
}

type DatagramSocketService struct {
	_bindings.BindingSet
}

func (s *DatagramSocketService) Add(impl DatagramSocket, c _zx.Channel, onError func(error)) (_bindings.BindingKey, error) {
	return s.BindingSet.Add(&DatagramSocketStub{Impl: impl}, c, onError)
}

func (s *DatagramSocketService) EventProxyFor(key _bindings.BindingKey) (*DatagramSocketEventProxy, bool) {
	pxy, err := s.BindingSet.ProxyFor(key)
	return (*DatagramSocketEventProxy)(pxy), err
}

type DatagramSocketEventProxy _bindings.ChannelProxy

func (p *DatagramSocketEventProxy) OnOpen(s int32, info *fuchsiaio.NodeInfo) error {
	event_ := &datagramSocketOnOpenResponse{
		S:    s,
		Info: info,
	}
	return ((*_bindings.ChannelProxy)(p)).Send(DatagramSocketOnOpenGenOrdinal, event_)
}

const (
	StreamSocketCloneOrdinal           uint64 = 0x17fe6a4c00000000
	StreamSocketCloneGenOrdinal        uint64 = 0x5a61678f293ce16f
	StreamSocketCloseOrdinal           uint64 = 0x52b9568700000000
	StreamSocketCloseGenOrdinal        uint64 = 0x5309c5bd1c33dc44
	StreamSocketDescribeOrdinal        uint64 = 0x1f62df5e00000000
	StreamSocketDescribeGenOrdinal     uint64 = 0xffcec215078dea0
	StreamSocketOnOpenOrdinal          uint64 = 0x4700a7bd00000000
	StreamSocketOnOpenGenOrdinal       uint64 = 0x7fc7bbb1dbfd1972
	StreamSocketSyncOrdinal            uint64 = 0x62423faa00000000
	StreamSocketSyncGenOrdinal         uint64 = 0x189d88326c18b519
	StreamSocketGetAttrOrdinal         uint64 = 0x4585e7c800000000
	StreamSocketGetAttrGenOrdinal      uint64 = 0x78985e216314dafd
	StreamSocketSetAttrOrdinal         uint64 = 0xbd5559a00000000
	StreamSocketSetAttrGenOrdinal      uint64 = 0x4186c0f40d938f46
	StreamSocketNodeGetFlagsOrdinal    uint64 = 0x3c24c22300000000
	StreamSocketNodeGetFlagsGenOrdinal uint64 = 0x5b88fffb8eda3aa1
	StreamSocketNodeSetFlagsOrdinal    uint64 = 0x46940c1600000000
	StreamSocketNodeSetFlagsGenOrdinal uint64 = 0x5295b76c71fde733
	StreamSocketBindOrdinal            uint64 = 0x11ebbc3c00000000
	StreamSocketBindGenOrdinal         uint64 = 0xf8457e6b05e15bc
	StreamSocketConnectOrdinal         uint64 = 0x62cb94300000000
	StreamSocketConnectGenOrdinal      uint64 = 0x17abeee0b9843bb1
	StreamSocketGetSockNameOrdinal     uint64 = 0x7c14255c00000000
	StreamSocketGetSockNameGenOrdinal  uint64 = 0x41a618ef19a91f9d
	StreamSocketGetPeerNameOrdinal     uint64 = 0x4beee9b000000000
	StreamSocketGetPeerNameGenOrdinal  uint64 = 0x4009d08a4beb5e95
	StreamSocketSetSockOptOrdinal      uint64 = 0x497c444100000000
	StreamSocketSetSockOptGenOrdinal   uint64 = 0x93c6f802203e6f1
	StreamSocketGetSockOptOrdinal      uint64 = 0x3b2b8b3d00000000
	StreamSocketGetSockOptGenOrdinal   uint64 = 0x6dfaf70f0ed40544
	StreamSocketListenOrdinal          uint64 = 0x29346af600000000
	StreamSocketListenGenOrdinal       uint64 = 0x3d0a65ced3d10108
	StreamSocketAcceptOrdinal          uint64 = 0x4c59510900000000
	StreamSocketAcceptGenOrdinal       uint64 = 0x5ab7ad620424c163
)

type streamSocketCloneRequest struct {
	_      struct{}                       `fidl:"s,8,0" fidl_size_v1:"8" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"0"`
	Flags  uint32                         `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Object fuchsiaio.NodeInterfaceRequest `fidl:"4,0" fidl_offset_v1:"4" fidl_offset_v1_no_ee:"4"`
}

var _mstreamSocketCloneRequest = _bindings.CreateLazyMarshaler(streamSocketCloneRequest{})

func (msg *streamSocketCloneRequest) Marshaler() _bindings.Marshaler {
	return _mstreamSocketCloneRequest
}

type streamSocketCloseResponse struct {
	_ struct{} `fidl:"s,8,0" fidl_size_v1:"8" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"0"`
	S int32    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mstreamSocketCloseResponse = _bindings.CreateLazyMarshaler(streamSocketCloseResponse{})

func (msg *streamSocketCloseResponse) Marshaler() _bindings.Marshaler {
	return _mstreamSocketCloseResponse
}

type streamSocketDescribeResponse struct {
	_    struct{}           `fidl:"s,32,0" fidl_size_v1:"24" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"0"`
	Info fuchsiaio.NodeInfo `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mstreamSocketDescribeResponse = _bindings.CreateLazyMarshaler(streamSocketDescribeResponse{})

func (msg *streamSocketDescribeResponse) Marshaler() _bindings.Marshaler {
	return _mstreamSocketDescribeResponse
}

type streamSocketOnOpenResponse struct {
	_    struct{}            `fidl:"s,16,0" fidl_size_v1:"32" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"32" fidl_alignment_v1_no_ee:"0"`
	S    int32               `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Info *fuchsiaio.NodeInfo `fidl:"8" fidl_offset_v1:"8" fidl_offset_v1_no_ee:"8"`
}

var _mstreamSocketOnOpenResponse = _bindings.CreateLazyMarshaler(streamSocketOnOpenResponse{})

func (msg *streamSocketOnOpenResponse) Marshaler() _bindings.Marshaler {
	return _mstreamSocketOnOpenResponse
}

type streamSocketSyncResponse struct {
	_ struct{} `fidl:"s,8,0" fidl_size_v1:"8" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"0"`
	S int32    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mstreamSocketSyncResponse = _bindings.CreateLazyMarshaler(streamSocketSyncResponse{})

func (msg *streamSocketSyncResponse) Marshaler() _bindings.Marshaler {
	return _mstreamSocketSyncResponse
}

type streamSocketGetAttrResponse struct {
	_          struct{}                 `fidl:"s,64,0" fidl_size_v1:"64" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"64" fidl_alignment_v1_no_ee:"0"`
	S          int32                    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Attributes fuchsiaio.NodeAttributes `fidl:"8" fidl_offset_v1:"8" fidl_offset_v1_no_ee:"8"`
}

var _mstreamSocketGetAttrResponse = _bindings.CreateLazyMarshaler(streamSocketGetAttrResponse{})

func (msg *streamSocketGetAttrResponse) Marshaler() _bindings.Marshaler {
	return _mstreamSocketGetAttrResponse
}

type streamSocketSetAttrRequest struct {
	_          struct{}                 `fidl:"s,64,0" fidl_size_v1:"64" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"64" fidl_alignment_v1_no_ee:"0"`
	Flags      uint32                   `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Attributes fuchsiaio.NodeAttributes `fidl:"8" fidl_offset_v1:"8" fidl_offset_v1_no_ee:"8"`
}

var _mstreamSocketSetAttrRequest = _bindings.CreateLazyMarshaler(streamSocketSetAttrRequest{})

func (msg *streamSocketSetAttrRequest) Marshaler() _bindings.Marshaler {
	return _mstreamSocketSetAttrRequest
}

type streamSocketSetAttrResponse struct {
	_ struct{} `fidl:"s,8,0" fidl_size_v1:"8" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"0"`
	S int32    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mstreamSocketSetAttrResponse = _bindings.CreateLazyMarshaler(streamSocketSetAttrResponse{})

func (msg *streamSocketSetAttrResponse) Marshaler() _bindings.Marshaler {
	return _mstreamSocketSetAttrResponse
}

type streamSocketNodeGetFlagsResponse struct {
	_     struct{} `fidl:"s,8,0" fidl_size_v1:"8" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"0"`
	S     int32    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Flags uint32   `fidl:"4" fidl_offset_v1:"4" fidl_offset_v1_no_ee:"4"`
}

var _mstreamSocketNodeGetFlagsResponse = _bindings.CreateLazyMarshaler(streamSocketNodeGetFlagsResponse{})

func (msg *streamSocketNodeGetFlagsResponse) Marshaler() _bindings.Marshaler {
	return _mstreamSocketNodeGetFlagsResponse
}

type streamSocketNodeSetFlagsRequest struct {
	_     struct{} `fidl:"s,8,0" fidl_size_v1:"8" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"0"`
	Flags uint32   `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mstreamSocketNodeSetFlagsRequest = _bindings.CreateLazyMarshaler(streamSocketNodeSetFlagsRequest{})

func (msg *streamSocketNodeSetFlagsRequest) Marshaler() _bindings.Marshaler {
	return _mstreamSocketNodeSetFlagsRequest
}

type streamSocketNodeSetFlagsResponse struct {
	_ struct{} `fidl:"s,8,0" fidl_size_v1:"8" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"0"`
	S int32    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mstreamSocketNodeSetFlagsResponse = _bindings.CreateLazyMarshaler(streamSocketNodeSetFlagsResponse{})

func (msg *streamSocketNodeSetFlagsResponse) Marshaler() _bindings.Marshaler {
	return _mstreamSocketNodeSetFlagsResponse
}

type streamSocketBindRequest struct {
	_    struct{} `fidl:"s,16,0" fidl_size_v1:"16" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"0"`
	Addr []uint8  `fidl:"0,128" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mstreamSocketBindRequest = _bindings.CreateLazyMarshaler(streamSocketBindRequest{})

func (msg *streamSocketBindRequest) Marshaler() _bindings.Marshaler {
	return _mstreamSocketBindRequest
}

type streamSocketBindResponse struct {
	_      struct{}             `fidl:"s,8,0" fidl_size_v1:"24" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"0"`
	Result BaseSocketBindResult `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mstreamSocketBindResponse = _bindings.CreateLazyMarshaler(streamSocketBindResponse{})

func (msg *streamSocketBindResponse) Marshaler() _bindings.Marshaler {
	return _mstreamSocketBindResponse
}

type streamSocketConnectRequest struct {
	_    struct{} `fidl:"s,16,0" fidl_size_v1:"16" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"16" fidl_alignment_v1_no_ee:"0"`
	Addr []uint8  `fidl:"0,128" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mstreamSocketConnectRequest = _bindings.CreateLazyMarshaler(streamSocketConnectRequest{})

func (msg *streamSocketConnectRequest) Marshaler() _bindings.Marshaler {
	return _mstreamSocketConnectRequest
}

type streamSocketConnectResponse struct {
	_      struct{}                `fidl:"s,8,0" fidl_size_v1:"24" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"0"`
	Result BaseSocketConnectResult `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mstreamSocketConnectResponse = _bindings.CreateLazyMarshaler(streamSocketConnectResponse{})

func (msg *streamSocketConnectResponse) Marshaler() _bindings.Marshaler {
	return _mstreamSocketConnectResponse
}

type streamSocketGetSockNameResponse struct {
	_      struct{}                    `fidl:"s,24,0" fidl_size_v1:"24" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"0"`
	Result BaseSocketGetSockNameResult `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mstreamSocketGetSockNameResponse = _bindings.CreateLazyMarshaler(streamSocketGetSockNameResponse{})

func (msg *streamSocketGetSockNameResponse) Marshaler() _bindings.Marshaler {
	return _mstreamSocketGetSockNameResponse
}

type streamSocketGetPeerNameResponse struct {
	_      struct{}                    `fidl:"s,24,0" fidl_size_v1:"24" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"0"`
	Result BaseSocketGetPeerNameResult `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mstreamSocketGetPeerNameResponse = _bindings.CreateLazyMarshaler(streamSocketGetPeerNameResponse{})

func (msg *streamSocketGetPeerNameResponse) Marshaler() _bindings.Marshaler {
	return _mstreamSocketGetPeerNameResponse
}

type streamSocketSetSockOptRequest struct {
	_       struct{} `fidl:"s,24,0" fidl_size_v1:"24" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"0"`
	Level   int16    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Optname int16    `fidl:"2" fidl_offset_v1:"2" fidl_offset_v1_no_ee:"2"`
	Optval  []uint8  `fidl:"8,900" fidl_offset_v1:"8" fidl_offset_v1_no_ee:"8"`
}

var _mstreamSocketSetSockOptRequest = _bindings.CreateLazyMarshaler(streamSocketSetSockOptRequest{})

func (msg *streamSocketSetSockOptRequest) Marshaler() _bindings.Marshaler {
	return _mstreamSocketSetSockOptRequest
}

type streamSocketSetSockOptResponse struct {
	_      struct{}                   `fidl:"s,8,0" fidl_size_v1:"24" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"0"`
	Result BaseSocketSetSockOptResult `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mstreamSocketSetSockOptResponse = _bindings.CreateLazyMarshaler(streamSocketSetSockOptResponse{})

func (msg *streamSocketSetSockOptResponse) Marshaler() _bindings.Marshaler {
	return _mstreamSocketSetSockOptResponse
}

type streamSocketGetSockOptRequest struct {
	_       struct{} `fidl:"s,8,0" fidl_size_v1:"8" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"0"`
	Level   int16    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Optname int16    `fidl:"2" fidl_offset_v1:"2" fidl_offset_v1_no_ee:"2"`
}

var _mstreamSocketGetSockOptRequest = _bindings.CreateLazyMarshaler(streamSocketGetSockOptRequest{})

func (msg *streamSocketGetSockOptRequest) Marshaler() _bindings.Marshaler {
	return _mstreamSocketGetSockOptRequest
}

type streamSocketGetSockOptResponse struct {
	_      struct{}                   `fidl:"s,24,0" fidl_size_v1:"24" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"0"`
	Result BaseSocketGetSockOptResult `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mstreamSocketGetSockOptResponse = _bindings.CreateLazyMarshaler(streamSocketGetSockOptResponse{})

func (msg *streamSocketGetSockOptResponse) Marshaler() _bindings.Marshaler {
	return _mstreamSocketGetSockOptResponse
}

type streamSocketListenRequest struct {
	_       struct{} `fidl:"s,8,0" fidl_size_v1:"8" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"0"`
	Backlog int16    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mstreamSocketListenRequest = _bindings.CreateLazyMarshaler(streamSocketListenRequest{})

func (msg *streamSocketListenRequest) Marshaler() _bindings.Marshaler {
	return _mstreamSocketListenRequest
}

type streamSocketListenResponse struct {
	_      struct{}                 `fidl:"s,8,0" fidl_size_v1:"24" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"0"`
	Result StreamSocketListenResult `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mstreamSocketListenResponse = _bindings.CreateLazyMarshaler(streamSocketListenResponse{})

func (msg *streamSocketListenResponse) Marshaler() _bindings.Marshaler {
	return _mstreamSocketListenResponse
}

type streamSocketAcceptRequest struct {
	_     struct{} `fidl:"s,8,0" fidl_size_v1:"8" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"0"`
	Flags int16    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mstreamSocketAcceptRequest = _bindings.CreateLazyMarshaler(streamSocketAcceptRequest{})

func (msg *streamSocketAcceptRequest) Marshaler() _bindings.Marshaler {
	return _mstreamSocketAcceptRequest
}

type streamSocketAcceptResponse struct {
	_      struct{}                 `fidl:"s,8,0" fidl_size_v1:"24" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"0"`
	Result StreamSocketAcceptResult `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mstreamSocketAcceptResponse = _bindings.CreateLazyMarshaler(streamSocketAcceptResponse{})

func (msg *streamSocketAcceptResponse) Marshaler() _bindings.Marshaler {
	return _mstreamSocketAcceptResponse
}

type StreamSocketInterface _bindings.ChannelProxy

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
func (p *StreamSocketInterface) Clone(flags uint32, object fuchsiaio.NodeInterfaceRequest) error {
	req_ := &streamSocketCloneRequest{
		Flags:  flags,
		Object: object,
	}
	err_ := ((*_bindings.ChannelProxy)(p)).Send(StreamSocketCloneGenOrdinal, req_)
	return err_
}

// Terminates connection with object.
//
// This method does not require any rights.
func (p *StreamSocketInterface) Close() (int32, error) {
	var req_ _bindings.Message
	resp_ := &streamSocketCloseResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(StreamSocketCloseGenOrdinal, req_, resp_, StreamSocketCloseOrdinal, StreamSocketCloseGenOrdinal)
	return resp_.S, err_
}

// Returns extra information about the type of the object.
// If the `Describe` operation fails, the connection is closed.
//
// This method does not require any rights.
func (p *StreamSocketInterface) Describe() (fuchsiaio.NodeInfo, error) {
	var req_ _bindings.Message
	resp_ := &streamSocketDescribeResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(StreamSocketDescribeGenOrdinal, req_, resp_, StreamSocketDescribeOrdinal, StreamSocketDescribeGenOrdinal)
	return resp_.Info, err_
}

// An event produced eagerly by a FIDL server if requested by `OPEN_FLAG_DESCRIBE`.
//
// Indicates the success or failure of the open operation, and optionally describes the
// object. If the status is `ZX_OK`, `info` contains descriptive information about the object
// (the same as would be returned by `Describe`).
func (p *StreamSocketInterface) ExpectOnOpen() (int32, *fuchsiaio.NodeInfo, error) {
	resp_ := &streamSocketOnOpenResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Recv(StreamSocketOnOpenOrdinal, resp_, StreamSocketOnOpenGenOrdinal)
	return resp_.S, resp_.Info, err_
}

// Synchronizes updates to the node to the underlying media, if it exists.
//
// This method does not require any rights.
func (p *StreamSocketInterface) Sync() (int32, error) {
	var req_ _bindings.Message
	resp_ := &streamSocketSyncResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(StreamSocketSyncGenOrdinal, req_, resp_, StreamSocketSyncOrdinal, StreamSocketSyncGenOrdinal)
	return resp_.S, err_
}

// Acquires information about the node.
//
// This method does not require any rights.
func (p *StreamSocketInterface) GetAttr() (int32, fuchsiaio.NodeAttributes, error) {
	var req_ _bindings.Message
	resp_ := &streamSocketGetAttrResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(StreamSocketGetAttrGenOrdinal, req_, resp_, StreamSocketGetAttrOrdinal, StreamSocketGetAttrGenOrdinal)
	return resp_.S, resp_.Attributes, err_
}

// Updates information about the node.
// `flags` may be any of `NODE_ATTRIBUTE_FLAG_*`.
//
// This method requires following rights: `OPEN_RIGHT_WRITABLE`.
func (p *StreamSocketInterface) SetAttr(flags uint32, attributes fuchsiaio.NodeAttributes) (int32, error) {
	req_ := &streamSocketSetAttrRequest{
		Flags:      flags,
		Attributes: attributes,
	}
	resp_ := &streamSocketSetAttrResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(StreamSocketSetAttrGenOrdinal, req_, resp_, StreamSocketSetAttrOrdinal, StreamSocketSetAttrGenOrdinal)
	return resp_.S, err_
}

// Acquires the `Directory.Open` rights and flags used to access this file.
//
// This method does not require any rights.
// This method has the same functionality as GetFlags for File and is
// meant as an in-progress replacement.
func (p *StreamSocketInterface) NodeGetFlags() (int32, uint32, error) {
	var req_ _bindings.Message
	resp_ := &streamSocketNodeGetFlagsResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(StreamSocketNodeGetFlagsGenOrdinal, req_, resp_, StreamSocketNodeGetFlagsOrdinal, StreamSocketNodeGetFlagsGenOrdinal)
	return resp_.S, resp_.Flags, err_
}

// Changes the `Directory.Open` flags used to access the file.
// Supported flags which can be turned on / off:
// - `OPEN_FLAG_APPEND`
//
// This method does not require any rights.
// This method has the same functionality as SetFlags for File and is
// meant as an in-progress replacement.
func (p *StreamSocketInterface) NodeSetFlags(flags uint32) (int32, error) {
	req_ := &streamSocketNodeSetFlagsRequest{
		Flags: flags,
	}
	resp_ := &streamSocketNodeSetFlagsResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(StreamSocketNodeSetFlagsGenOrdinal, req_, resp_, StreamSocketNodeSetFlagsOrdinal, StreamSocketNodeSetFlagsGenOrdinal)
	return resp_.S, err_
}

// Sets the local address used for the socket.
func (p *StreamSocketInterface) Bind(addr []uint8) (BaseSocketBindResult, error) {
	req_ := &streamSocketBindRequest{
		Addr: addr,
	}
	resp_ := &streamSocketBindResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(StreamSocketBindGenOrdinal, req_, resp_, StreamSocketBindOrdinal, StreamSocketBindGenOrdinal)
	return resp_.Result, err_
}

// Initiates a connection to a remote address.
func (p *StreamSocketInterface) Connect(addr []uint8) (BaseSocketConnectResult, error) {
	req_ := &streamSocketConnectRequest{
		Addr: addr,
	}
	resp_ := &streamSocketConnectResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(StreamSocketConnectGenOrdinal, req_, resp_, StreamSocketConnectOrdinal, StreamSocketConnectGenOrdinal)
	return resp_.Result, err_
}

// Retrieves the local socket address.
func (p *StreamSocketInterface) GetSockName() (BaseSocketGetSockNameResult, error) {
	var req_ _bindings.Message
	resp_ := &streamSocketGetSockNameResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(StreamSocketGetSockNameGenOrdinal, req_, resp_, StreamSocketGetSockNameOrdinal, StreamSocketGetSockNameGenOrdinal)
	return resp_.Result, err_
}

// Retrieves the remote socket address.
func (p *StreamSocketInterface) GetPeerName() (BaseSocketGetPeerNameResult, error) {
	var req_ _bindings.Message
	resp_ := &streamSocketGetPeerNameResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(StreamSocketGetPeerNameGenOrdinal, req_, resp_, StreamSocketGetPeerNameOrdinal, StreamSocketGetPeerNameGenOrdinal)
	return resp_.Result, err_
}

// Sets the value of a socket option.
func (p *StreamSocketInterface) SetSockOpt(level int16, optname int16, optval []uint8) (BaseSocketSetSockOptResult, error) {
	req_ := &streamSocketSetSockOptRequest{
		Level:   level,
		Optname: optname,
		Optval:  optval,
	}
	resp_ := &streamSocketSetSockOptResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(StreamSocketSetSockOptGenOrdinal, req_, resp_, StreamSocketSetSockOptOrdinal, StreamSocketSetSockOptGenOrdinal)
	return resp_.Result, err_
}

// Retrieves the value of a socket option.
func (p *StreamSocketInterface) GetSockOpt(level int16, optname int16) (BaseSocketGetSockOptResult, error) {
	req_ := &streamSocketGetSockOptRequest{
		Level:   level,
		Optname: optname,
	}
	resp_ := &streamSocketGetSockOptResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(StreamSocketGetSockOptGenOrdinal, req_, resp_, StreamSocketGetSockOptOrdinal, StreamSocketGetSockOptGenOrdinal)
	return resp_.Result, err_
}

// Begins listening for new incoming connections. At most `backlog` connections will be
// buffered.
func (p *StreamSocketInterface) Listen(backlog int16) (StreamSocketListenResult, error) {
	req_ := &streamSocketListenRequest{
		Backlog: backlog,
	}
	resp_ := &streamSocketListenResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(StreamSocketListenGenOrdinal, req_, resp_, StreamSocketListenOrdinal, StreamSocketListenGenOrdinal)
	return resp_.Result, err_
}

// Accepts a buffered incoming connection.
func (p *StreamSocketInterface) Accept(flags int16) (StreamSocketAcceptResult, error) {
	req_ := &streamSocketAcceptRequest{
		Flags: flags,
	}
	resp_ := &streamSocketAcceptResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(StreamSocketAcceptGenOrdinal, req_, resp_, StreamSocketAcceptOrdinal, StreamSocketAcceptGenOrdinal)
	return resp_.Result, err_
}

// A stream socket.
//
// This type's [`fuchsia.io.Node/Describe`] method returns a socket which is used to transfer data
// to and from the client. Signals are used to communicate additional information about the state
// of the socket such as connectedness and the presence of incoming connections in the case of a
// listening socket.
//
// All methods on this type are nonblocking; their exact behaviors match their Linux counterparts.
type StreamSocket interface {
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
	Bind(addr []uint8) (BaseSocketBindResult, error)
	// Initiates a connection to a remote address.
	Connect(addr []uint8) (BaseSocketConnectResult, error)
	// Retrieves the local socket address.
	GetSockName() (BaseSocketGetSockNameResult, error)
	// Retrieves the remote socket address.
	GetPeerName() (BaseSocketGetPeerNameResult, error)
	// Sets the value of a socket option.
	SetSockOpt(level int16, optname int16, optval []uint8) (BaseSocketSetSockOptResult, error)
	// Retrieves the value of a socket option.
	GetSockOpt(level int16, optname int16) (BaseSocketGetSockOptResult, error)
	// Begins listening for new incoming connections. At most `backlog` connections will be
	// buffered.
	Listen(backlog int16) (StreamSocketListenResult, error)
	// Accepts a buffered incoming connection.
	Accept(flags int16) (StreamSocketAcceptResult, error)
}

type StreamSocketTransitionalBase struct{}

func (_ *StreamSocketTransitionalBase) NodeGetFlags() (int32, uint32, error) {
	panic("Not Implemented")
}
func (_ *StreamSocketTransitionalBase) NodeSetFlags(flags uint32) (int32, error) {
	panic("Not Implemented")
}

type StreamSocketInterfaceRequest _bindings.InterfaceRequest

func NewStreamSocketInterfaceRequest() (StreamSocketInterfaceRequest, *StreamSocketInterface, error) {
	req, cli, err := _bindings.NewInterfaceRequest()
	return StreamSocketInterfaceRequest(req), (*StreamSocketInterface)(cli), err
}

type StreamSocketStub struct {
	Impl StreamSocket
}

func (s_ *StreamSocketStub) DispatchImplWithCtx(ordinal_ uint64, ctx_ _bindings.MarshalerContext, data_ []byte, handles_ []_zx.Handle) (_bindings.Message, bool, error) {
	switch ordinal_ {
	case StreamSocketCloneOrdinal:
		fallthrough
	case StreamSocketCloneGenOrdinal:
		in_ := streamSocketCloneRequest{}
		if _, _, err_ := _bindings.UnmarshalWithContext(ctx_, data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		err_ := s_.Impl.Clone(in_.Flags, in_.Object)
		return nil, false, err_
	case StreamSocketCloseOrdinal:
		fallthrough
	case StreamSocketCloseGenOrdinal:
		s, err_ := s_.Impl.Close()
		out_ := streamSocketCloseResponse{}
		out_.S = s
		return &out_, true, err_
	case StreamSocketDescribeOrdinal:
		fallthrough
	case StreamSocketDescribeGenOrdinal:
		info, err_ := s_.Impl.Describe()
		out_ := streamSocketDescribeResponse{}
		out_.Info = info
		return &out_, true, err_
	case StreamSocketSyncOrdinal:
		fallthrough
	case StreamSocketSyncGenOrdinal:
		s, err_ := s_.Impl.Sync()
		out_ := streamSocketSyncResponse{}
		out_.S = s
		return &out_, true, err_
	case StreamSocketGetAttrOrdinal:
		fallthrough
	case StreamSocketGetAttrGenOrdinal:
		s, attributes, err_ := s_.Impl.GetAttr()
		out_ := streamSocketGetAttrResponse{}
		out_.S = s
		out_.Attributes = attributes
		return &out_, true, err_
	case StreamSocketSetAttrOrdinal:
		fallthrough
	case StreamSocketSetAttrGenOrdinal:
		in_ := streamSocketSetAttrRequest{}
		if _, _, err_ := _bindings.UnmarshalWithContext(ctx_, data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		s, err_ := s_.Impl.SetAttr(in_.Flags, in_.Attributes)
		out_ := streamSocketSetAttrResponse{}
		out_.S = s
		return &out_, true, err_
	case StreamSocketNodeGetFlagsOrdinal:
		fallthrough
	case StreamSocketNodeGetFlagsGenOrdinal:
		s, flags, err_ := s_.Impl.NodeGetFlags()
		out_ := streamSocketNodeGetFlagsResponse{}
		out_.S = s
		out_.Flags = flags
		return &out_, true, err_
	case StreamSocketNodeSetFlagsOrdinal:
		fallthrough
	case StreamSocketNodeSetFlagsGenOrdinal:
		in_ := streamSocketNodeSetFlagsRequest{}
		if _, _, err_ := _bindings.UnmarshalWithContext(ctx_, data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		s, err_ := s_.Impl.NodeSetFlags(in_.Flags)
		out_ := streamSocketNodeSetFlagsResponse{}
		out_.S = s
		return &out_, true, err_
	case StreamSocketBindOrdinal:
		fallthrough
	case StreamSocketBindGenOrdinal:
		in_ := streamSocketBindRequest{}
		if _, _, err_ := _bindings.UnmarshalWithContext(ctx_, data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		result, err_ := s_.Impl.Bind(in_.Addr)
		out_ := streamSocketBindResponse{}
		out_.Result = result
		return &out_, true, err_
	case StreamSocketConnectOrdinal:
		fallthrough
	case StreamSocketConnectGenOrdinal:
		in_ := streamSocketConnectRequest{}
		if _, _, err_ := _bindings.UnmarshalWithContext(ctx_, data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		result, err_ := s_.Impl.Connect(in_.Addr)
		out_ := streamSocketConnectResponse{}
		out_.Result = result
		return &out_, true, err_
	case StreamSocketGetSockNameOrdinal:
		fallthrough
	case StreamSocketGetSockNameGenOrdinal:
		result, err_ := s_.Impl.GetSockName()
		out_ := streamSocketGetSockNameResponse{}
		out_.Result = result
		return &out_, true, err_
	case StreamSocketGetPeerNameOrdinal:
		fallthrough
	case StreamSocketGetPeerNameGenOrdinal:
		result, err_ := s_.Impl.GetPeerName()
		out_ := streamSocketGetPeerNameResponse{}
		out_.Result = result
		return &out_, true, err_
	case StreamSocketSetSockOptOrdinal:
		fallthrough
	case StreamSocketSetSockOptGenOrdinal:
		in_ := streamSocketSetSockOptRequest{}
		if _, _, err_ := _bindings.UnmarshalWithContext(ctx_, data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		result, err_ := s_.Impl.SetSockOpt(in_.Level, in_.Optname, in_.Optval)
		out_ := streamSocketSetSockOptResponse{}
		out_.Result = result
		return &out_, true, err_
	case StreamSocketGetSockOptOrdinal:
		fallthrough
	case StreamSocketGetSockOptGenOrdinal:
		in_ := streamSocketGetSockOptRequest{}
		if _, _, err_ := _bindings.UnmarshalWithContext(ctx_, data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		result, err_ := s_.Impl.GetSockOpt(in_.Level, in_.Optname)
		out_ := streamSocketGetSockOptResponse{}
		out_.Result = result
		return &out_, true, err_
	case StreamSocketListenOrdinal:
		fallthrough
	case StreamSocketListenGenOrdinal:
		in_ := streamSocketListenRequest{}
		if _, _, err_ := _bindings.UnmarshalWithContext(ctx_, data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		result, err_ := s_.Impl.Listen(in_.Backlog)
		out_ := streamSocketListenResponse{}
		out_.Result = result
		return &out_, true, err_
	case StreamSocketAcceptOrdinal:
		fallthrough
	case StreamSocketAcceptGenOrdinal:
		in_ := streamSocketAcceptRequest{}
		if _, _, err_ := _bindings.UnmarshalWithContext(ctx_, data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		result, err_ := s_.Impl.Accept(in_.Flags)
		out_ := streamSocketAcceptResponse{}
		out_.Result = result
		return &out_, true, err_
	}
	return nil, false, _bindings.ErrUnknownOrdinal
}

type StreamSocketService struct {
	_bindings.BindingSet
}

func (s *StreamSocketService) Add(impl StreamSocket, c _zx.Channel, onError func(error)) (_bindings.BindingKey, error) {
	return s.BindingSet.Add(&StreamSocketStub{Impl: impl}, c, onError)
}

func (s *StreamSocketService) EventProxyFor(key _bindings.BindingKey) (*StreamSocketEventProxy, bool) {
	pxy, err := s.BindingSet.ProxyFor(key)
	return (*StreamSocketEventProxy)(pxy), err
}

type StreamSocketEventProxy _bindings.ChannelProxy

func (p *StreamSocketEventProxy) OnOpen(s int32, info *fuchsiaio.NodeInfo) error {
	event_ := &streamSocketOnOpenResponse{
		S:    s,
		Info: info,
	}
	return ((*_bindings.ChannelProxy)(p)).Send(StreamSocketOnOpenGenOrdinal, event_)
}

const (
	ProviderSocketOrdinal       uint64 = 0x4d07378200000000
	ProviderSocketGenOrdinal    uint64 = 0x3c53fd7d5afacab8
	ProviderNewSocketOrdinal    uint64 = 0x118110fa00000000
	ProviderNewSocketGenOrdinal uint64 = 0x4cc05b07cc0fa7b9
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

type providerNewSocketRequest struct {
	_        struct{} `fidl:"s,8,0" fidl_size_v1:"8" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"8" fidl_alignment_v1_no_ee:"0"`
	Domain   int16    `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
	Type     int16    `fidl:"2" fidl_offset_v1:"2" fidl_offset_v1_no_ee:"2"`
	Protocol int16    `fidl:"4" fidl_offset_v1:"4" fidl_offset_v1_no_ee:"4"`
}

var _mproviderNewSocketRequest = _bindings.CreateLazyMarshaler(providerNewSocketRequest{})

func (msg *providerNewSocketRequest) Marshaler() _bindings.Marshaler {
	return _mproviderNewSocketRequest
}

type providerNewSocketResponse struct {
	_      struct{}                `fidl:"s,8,0" fidl_size_v1:"24" fidl_alignment_v1:"0" fidl_size_v1_no_ee:"24" fidl_alignment_v1_no_ee:"0"`
	Result ProviderNewSocketResult `fidl:"0" fidl_offset_v1:"0" fidl_offset_v1_no_ee:"0"`
}

var _mproviderNewSocketResponse = _bindings.CreateLazyMarshaler(providerNewSocketResponse{})

func (msg *providerNewSocketResponse) Marshaler() _bindings.Marshaler {
	return _mproviderNewSocketResponse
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

// Requests a socket with the specified parameters. Error values are defined in errno.h.
func (p *ProviderInterface) NewSocket(domain int16, type_ int16, protocol int16) (ProviderNewSocketResult, error) {
	req_ := &providerNewSocketRequest{
		Domain:   domain,
		Type:     type_,
		Protocol: protocol,
	}
	resp_ := &providerNewSocketResponse{}
	err_ := ((*_bindings.ChannelProxy)(p)).Call(ProviderNewSocketGenOrdinal, req_, resp_, ProviderNewSocketOrdinal, ProviderNewSocketGenOrdinal)
	return resp_.Result, err_
}

// Provider implements the POSIX sockets API.
type Provider interface {
	// Requests a socket with the specified parameters. Values for `code` are defined in errno.h.
	Socket(domain int16, type_ int16, protocol int16) (int16, ControlInterface, error)
	// Requests a socket with the specified parameters. Error values are defined in errno.h.
	NewSocket(domain int16, type_ int16, protocol int16) (ProviderNewSocketResult, error)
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
	case ProviderNewSocketOrdinal:
		fallthrough
	case ProviderNewSocketGenOrdinal:
		in_ := providerNewSocketRequest{}
		if _, _, err_ := _bindings.UnmarshalWithContext(ctx_, data_, handles_, &in_); err_ != nil {
			return nil, false, err_
		}
		result, err_ := s_.Impl.NewSocket(in_.Domain, in_.Type, in_.Protocol)
		out_ := providerNewSocketResponse{}
		out_.Result = result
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
