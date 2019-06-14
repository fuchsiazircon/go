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
	MaxAddr   uint64 = 128
	MaxBuffer uint64 = 900
)

type LookupError uint32

const (
	LookupErrorNotFound      LookupError = 1
	LookupErrorTransient     LookupError = 2
	LookupErrorInvalidArgs   LookupError = 3
	LookupErrorInternalError LookupError = 4
)

func (x LookupError) String() string {
	switch x {
	case 1:
		return "NotFound"
	case 2:
		return "Transient"
	case 3:
		return "InvalidArgs"
	case 4:
		return "InternalError"
	}
	return "Unknown"
}

type AddrInfoStatus uint32

const (
	AddrInfoStatusOk             AddrInfoStatus = 0
	AddrInfoStatusBadFlags       AddrInfoStatus = 1
	AddrInfoStatusNoName         AddrInfoStatus = 2
	AddrInfoStatusAgain          AddrInfoStatus = 3
	AddrInfoStatusFail           AddrInfoStatus = 4
	AddrInfoStatusNoData         AddrInfoStatus = 5
	AddrInfoStatusBufferOverflow AddrInfoStatus = 6
	AddrInfoStatusSystemError    AddrInfoStatus = 7
)

func (x AddrInfoStatus) String() string {
	switch x {
	case 0:
		return "Ok"
	case 1:
		return "BadFlags"
	case 2:
		return "NoName"
	case 3:
		return "Again"
	case 4:
		return "Fail"
	case 5:
		return "NoData"
	case 6:
		return "BufferOverflow"
	case 7:
		return "SystemError"
	}
	return "Unknown"
}

type NameLookupLookupIpResponse struct {
	_    struct{} `fidl2:"s,48,8"`
	Addr IpAddressInfo
}

var _mNameLookupLookupIpResponse = _bindings.CreateLazyMarshaler(NameLookupLookupIpResponse{})

func (msg *NameLookupLookupIpResponse) Marshaler() _bindings.Marshaler {
	return _mNameLookupLookupIpResponse
}

type NameLookupLookupHostnameResponse struct {
	_        struct{} `fidl2:"s,16,8"`
	Hostname string
}

var _mNameLookupLookupHostnameResponse = _bindings.CreateLazyMarshaler(NameLookupLookupHostnameResponse{})

func (msg *NameLookupLookupHostnameResponse) Marshaler() _bindings.Marshaler {
	return _mNameLookupLookupHostnameResponse
}

type IpAddressInfo struct {
	_ struct{} `fidl2:"s,48,8"`
	// All of the IPv4 addresses for the requested hostname.
	Ipv4Addrs []Ipv4Address
	// All of the IPv6 addresses for the requested hostname.
	Ipv6Addrs []Ipv6Address
	// The canonical name of the requested hostname (usually the DNS CNAME record, if one exists).
	CanonicalName *string
}

var _mIpAddressInfo = _bindings.CreateLazyMarshaler(IpAddressInfo{})

func (msg *IpAddressInfo) Marshaler() _bindings.Marshaler {
	return _mIpAddressInfo
}

// Ipv4Address is expressed in network byte order, so the most significant byte
// ("127" in the address "127.0.0.1") will be at index 0.
type Ipv4Address struct {
	_    struct{} `fidl2:"s,4,1"`
	Addr [4]uint8
}

var _mIpv4Address = _bindings.CreateLazyMarshaler(Ipv4Address{})

func (msg *Ipv4Address) Marshaler() _bindings.Marshaler {
	return _mIpv4Address
}

// Ipv6Address is expressed in network byte order, so the most significant byte
// ("ff" in the address "ff02::1") will be at index 0.
type Ipv6Address struct {
	_    struct{} `fidl2:"s,16,1"`
	Addr [16]uint8
}

var _mIpv6Address = _bindings.CreateLazyMarshaler(Ipv6Address{})

func (msg *Ipv6Address) Marshaler() _bindings.Marshaler {
	return _mIpv6Address
}

// Endpoint describes an IP address and port. The network protocol associated
// with the Endpoint will be known from context or communicated through
// additional structures.
type Endpoint struct {
	_ struct{} `fidl2:"s,24,4"`
	// The IP address of the endpoint.
	Addr IpAddress
	// The port number of the endpoint.
	Port uint16
}

var _mEndpoint = _bindings.CreateLazyMarshaler(Endpoint{})

func (msg *Endpoint) Marshaler() _bindings.Marshaler {
	return _mEndpoint
}

// Subnet describes an IP subnetwork, where all host IP addresses share the same most significant
// bits.
type Subnet struct {
	_ struct{} `fidl2:"s,24,4"`
	// The Ipv4 or Ipv6 address. Only the |prefix_len| most significant bits may be set in |addr|;
	// all bits in the host portion of the address must be zero.
	Addr IpAddress
	// The prefix length of the netmask. E.g. for 192.168.1.0/24, the prefix
	// length is 24, corresponding to a netmask of 255.255.255.0.
	// For Ipv4, prefix_len must be in the range [0, 32].
	// For Ipv6, prefix_len must be in the range [0, 128].
	PrefixLen uint8
}

var _mSubnet = _bindings.CreateLazyMarshaler(Subnet{})

func (msg *Subnet) Marshaler() _bindings.Marshaler {
	return _mSubnet
}

// A MAC address used to identify a network interface on the data link layer within the network.
type MacAddress struct {
	_      struct{} `fidl2:"s,6,1"`
	Octets [6]uint8
}

var _mMacAddress = _bindings.CreateLazyMarshaler(MacAddress{})

func (msg *MacAddress) Marshaler() _bindings.Marshaler {
	return _mMacAddress
}

type AddrInfoHints struct {
	_        struct{} `fidl2:"s,16,4"`
	Flags    int32
	Family   int32
	SockType int32
	Protocol int32
}

var _mAddrInfoHints = _bindings.CreateLazyMarshaler(AddrInfoHints{})

func (msg *AddrInfoHints) Marshaler() _bindings.Marshaler {
	return _mAddrInfoHints
}

type AddrStorage struct {
	_   struct{} `fidl2:"s,20,4"`
	Val [16]uint8
	Len uint32
}

var _mAddrStorage = _bindings.CreateLazyMarshaler(AddrStorage{})

func (msg *AddrStorage) Marshaler() _bindings.Marshaler {
	return _mAddrStorage
}

type AddrInfo struct {
	_        struct{} `fidl2:"s,40,4"`
	Flags    int32
	Family   int32
	SockType int32
	Protocol int32
	Addr     AddrStorage
	Port     uint16
}

var _mAddrInfo = _bindings.CreateLazyMarshaler(AddrInfo{})

func (msg *AddrInfo) Marshaler() _bindings.Marshaler {
	return _mAddrInfo
}

type NameLookupLookupIpResultTag uint32

const (
	_ NameLookupLookupIpResultTag = iota
	NameLookupLookupIpResultResponse
	NameLookupLookupIpResultErr
)

type NameLookupLookupIpResult struct {
	NameLookupLookupIpResultTag `fidl:"tag" fidl2:"u,56,8"`
	Response                    NameLookupLookupIpResponse
	Err                         LookupError
}

func (u *NameLookupLookupIpResult) Which() NameLookupLookupIpResultTag {
	return u.NameLookupLookupIpResultTag
}

func (u *NameLookupLookupIpResult) SetResponse(response NameLookupLookupIpResponse) {
	u.NameLookupLookupIpResultTag = NameLookupLookupIpResultResponse
	u.Response = response
}

func (u *NameLookupLookupIpResult) SetErr(err LookupError) {
	u.NameLookupLookupIpResultTag = NameLookupLookupIpResultErr
	u.Err = err
}

type NameLookupLookupHostnameResultTag uint32

const (
	_ NameLookupLookupHostnameResultTag = iota
	NameLookupLookupHostnameResultResponse
	NameLookupLookupHostnameResultErr
)

type NameLookupLookupHostnameResult struct {
	NameLookupLookupHostnameResultTag `fidl:"tag" fidl2:"u,24,8"`
	Response                          NameLookupLookupHostnameResponse
	Err                               LookupError
}

func (u *NameLookupLookupHostnameResult) Which() NameLookupLookupHostnameResultTag {
	return u.NameLookupLookupHostnameResultTag
}

func (u *NameLookupLookupHostnameResult) SetResponse(response NameLookupLookupHostnameResponse) {
	u.NameLookupLookupHostnameResultTag = NameLookupLookupHostnameResultResponse
	u.Response = response
}

func (u *NameLookupLookupHostnameResult) SetErr(err LookupError) {
	u.NameLookupLookupHostnameResultTag = NameLookupLookupHostnameResultErr
	u.Err = err
}

type IpAddressTag uint32

const (
	_ IpAddressTag = iota
	IpAddressIpv4
	IpAddressIpv6
)

// Represents an IP address that may be either v4 or v6.
type IpAddress struct {
	IpAddressTag `fidl:"tag" fidl2:"u,20,4"`
	Ipv4         Ipv4Address
	Ipv6         Ipv6Address
}

func (u *IpAddress) Which() IpAddressTag {
	return u.IpAddressTag
}

func (u *IpAddress) SetIpv4(ipv4 Ipv4Address) {
	u.IpAddressTag = IpAddressIpv4
	u.Ipv4 = ipv4
}

func (u *IpAddress) SetIpv6(ipv6 Ipv6Address) {
	u.IpAddressTag = IpAddressIpv6
	u.Ipv6 = ipv6
}

type LookupIpOptions struct {
	_ struct{} `fidl2:"t,16,8"`
	// If the lookup should return IPv4 addresses.
	// Defaults to true.
	V4Addrs        bool `fidl:"1" fidl2:"1"`
	V4AddrsPresent bool
	// If the lookup should return IPv6 addresses.
	// Defaults to true.
	V6Addrs        bool `fidl:"2" fidl2:"2"`
	V6AddrsPresent bool
	// If the lookup should return a canonical_name, if one exists.
	// Defaults to false.
	CnameLookup        bool `fidl:"3" fidl2:"3"`
	CnameLookupPresent bool
}

func (u *LookupIpOptions) SetV4Addrs(v4Addrs bool) {
	u.V4Addrs = v4Addrs
	u.V4AddrsPresent = true
}

func (u *LookupIpOptions) GetV4Addrs() bool {
	return u.V4Addrs
}

func (u *LookupIpOptions) GetV4AddrsWithDefault(_default bool) bool {
	if !u.HasV4Addrs() {
		return _default
	}
	return u.V4Addrs
}

func (u *LookupIpOptions) HasV4Addrs() bool {
	return u.V4AddrsPresent
}

func (u *LookupIpOptions) ClearV4Addrs() {
	u.V4AddrsPresent = false
}

func (u *LookupIpOptions) SetV6Addrs(v6Addrs bool) {
	u.V6Addrs = v6Addrs
	u.V6AddrsPresent = true
}

func (u *LookupIpOptions) GetV6Addrs() bool {
	return u.V6Addrs
}

func (u *LookupIpOptions) GetV6AddrsWithDefault(_default bool) bool {
	if !u.HasV6Addrs() {
		return _default
	}
	return u.V6Addrs
}

func (u *LookupIpOptions) HasV6Addrs() bool {
	return u.V6AddrsPresent
}

func (u *LookupIpOptions) ClearV6Addrs() {
	u.V6AddrsPresent = false
}

func (u *LookupIpOptions) SetCnameLookup(cnameLookup bool) {
	u.CnameLookup = cnameLookup
	u.CnameLookupPresent = true
}

func (u *LookupIpOptions) GetCnameLookup() bool {
	return u.CnameLookup
}

func (u *LookupIpOptions) GetCnameLookupWithDefault(_default bool) bool {
	if !u.HasCnameLookup() {
		return _default
	}
	return u.CnameLookup
}

func (u *LookupIpOptions) HasCnameLookup() bool {
	return u.CnameLookupPresent
}

func (u *LookupIpOptions) ClearCnameLookup() {
	u.CnameLookupPresent = false
}

const (
	ConnectivityOnNetworkReachableOrdinal    uint64 = 1703348424 << 32
	ConnectivityOnNetworkReachableGenOrdinal uint64 = 1703348424 << 32
)

type connectivityOnNetworkReachableResponse struct {
	_         struct{} `fidl2:"s,8,0"`
	Reachable bool
}

var _mconnectivityOnNetworkReachableResponse = _bindings.CreateLazyMarshaler(connectivityOnNetworkReachableResponse{})

func (msg *connectivityOnNetworkReachableResponse) Marshaler() _bindings.Marshaler {
	return _mconnectivityOnNetworkReachableResponse
}

type ConnectivityInterface _bindings.ChannelProxy

// This is triggered on a state change in network reachability. Clients
// should expect that network requests will succeed when |reachable| is
// true.
func (p *ConnectivityInterface) ExpectOnNetworkReachable() (bool, error) {
	resp_ := &connectivityOnNetworkReachableResponse{}
	err := ((*_bindings.ChannelProxy)(p)).Recv(ConnectivityOnNetworkReachableOrdinal, resp_)
	return resp_.Reachable, err
}

type Connectivity interface {
	// This is triggered on a state change in network reachability. Clients
	// should expect that network requests will succeed when |reachable| is
	// true.
}

type ConnectivityTransitionalBase struct{}

type ConnectivityInterfaceRequest _bindings.InterfaceRequest

func NewConnectivityInterfaceRequest() (ConnectivityInterfaceRequest, *ConnectivityInterface, error) {
	req, cli, err := _bindings.NewInterfaceRequest()
	return ConnectivityInterfaceRequest(req), (*ConnectivityInterface)(cli), err
}

// Implements ServiceRequest.
func (_ ConnectivityInterfaceRequest) Name() string {
	return "fuchsia.net.Connectivity"
}
func (c ConnectivityInterfaceRequest) ToChannel() _zx.Channel {
	return c.Channel
}

const ConnectivityName = "fuchsia.net.Connectivity"

type ConnectivityStub struct {
	Impl Connectivity
}

func (s_ *ConnectivityStub) Dispatch(ordinal_ uint64, data_ []byte, handles_ []_zx.Handle) (_bindings.Message, error) {
	switch ordinal_ {
	}
	return nil, _bindings.ErrUnknownOrdinal
}

type ConnectivityService struct {
	_bindings.BindingSet
}

func (s *ConnectivityService) Add(impl Connectivity, c _zx.Channel, onError func(error)) (_bindings.BindingKey, error) {
	return s.BindingSet.Add(&ConnectivityStub{Impl: impl}, c, onError)
}

func (s *ConnectivityService) EventProxyFor(key _bindings.BindingKey) (*ConnectivityEventProxy, bool) {
	pxy, err := s.BindingSet.ProxyFor(key)
	return (*ConnectivityEventProxy)(pxy), err
}

type ConnectivityEventProxy _bindings.ChannelProxy

func (p *ConnectivityEventProxy) OnNetworkReachable(reachable bool) error {
	event_ := &connectivityOnNetworkReachableResponse{
		Reachable: reachable,
	}
	return ((*_bindings.ChannelProxy)(p)).Send(ConnectivityOnNetworkReachableOrdinal, event_)
}

const (
	NameLookupLookupIpOrdinal          uint64 = 818031436 << 32
	NameLookupLookupIpGenOrdinal       uint64 = 818031436 << 32
	NameLookupLookupHostnameOrdinal    uint64 = 391654548 << 32
	NameLookupLookupHostnameGenOrdinal uint64 = 391654548 << 32
)

type nameLookupLookupIpRequest struct {
	_        struct{} `fidl2:"s,32,0"`
	Hostname string
	Options  LookupIpOptions
}

var _mnameLookupLookupIpRequest = _bindings.CreateLazyMarshaler(nameLookupLookupIpRequest{})

func (msg *nameLookupLookupIpRequest) Marshaler() _bindings.Marshaler {
	return _mnameLookupLookupIpRequest
}

type nameLookupLookupIpResponse struct {
	_      struct{} `fidl2:"s,56,0"`
	Result NameLookupLookupIpResult
}

var _mnameLookupLookupIpResponse = _bindings.CreateLazyMarshaler(nameLookupLookupIpResponse{})

func (msg *nameLookupLookupIpResponse) Marshaler() _bindings.Marshaler {
	return _mnameLookupLookupIpResponse
}

type nameLookupLookupHostnameRequest struct {
	_    struct{} `fidl2:"s,24,0"`
	Addr IpAddress
}

var _mnameLookupLookupHostnameRequest = _bindings.CreateLazyMarshaler(nameLookupLookupHostnameRequest{})

func (msg *nameLookupLookupHostnameRequest) Marshaler() _bindings.Marshaler {
	return _mnameLookupLookupHostnameRequest
}

type nameLookupLookupHostnameResponse struct {
	_      struct{} `fidl2:"s,24,0"`
	Result NameLookupLookupHostnameResult
}

var _mnameLookupLookupHostnameResponse = _bindings.CreateLazyMarshaler(nameLookupLookupHostnameResponse{})

func (msg *nameLookupLookupHostnameResponse) Marshaler() _bindings.Marshaler {
	return _mnameLookupLookupHostnameResponse
}

type NameLookupInterface _bindings.ChannelProxy

// Look up a list of IP addresses by hostname.
//
// If |hostname| is an Internationalized Domain Name, it must be encoded as per RFC 3490.
func (p *NameLookupInterface) LookupIp(hostname string, options LookupIpOptions) (NameLookupLookupIpResult, error) {
	req_ := &nameLookupLookupIpRequest{
		Hostname: hostname,
		Options:  options,
	}
	resp_ := &nameLookupLookupIpResponse{}
	err := ((*_bindings.ChannelProxy)(p)).Call(NameLookupLookupIpOrdinal, req_, resp_)
	return resp_.Result, err
}

// Look up a hostname by IP address.
func (p *NameLookupInterface) LookupHostname(addr IpAddress) (NameLookupLookupHostnameResult, error) {
	req_ := &nameLookupLookupHostnameRequest{
		Addr: addr,
	}
	resp_ := &nameLookupLookupHostnameResponse{}
	err := ((*_bindings.ChannelProxy)(p)).Call(NameLookupLookupHostnameOrdinal, req_, resp_)
	return resp_.Result, err
}

type NameLookup interface {
	// Look up a list of IP addresses by hostname.
	//
	// If |hostname| is an Internationalized Domain Name, it must be encoded as per RFC 3490.
	LookupIp(hostname string, options LookupIpOptions) (NameLookupLookupIpResult, error)
	// Look up a hostname by IP address.
	LookupHostname(addr IpAddress) (NameLookupLookupHostnameResult, error)
}

type NameLookupTransitionalBase struct{}

type NameLookupInterfaceRequest _bindings.InterfaceRequest

func NewNameLookupInterfaceRequest() (NameLookupInterfaceRequest, *NameLookupInterface, error) {
	req, cli, err := _bindings.NewInterfaceRequest()
	return NameLookupInterfaceRequest(req), (*NameLookupInterface)(cli), err
}

// Implements ServiceRequest.
func (_ NameLookupInterfaceRequest) Name() string {
	return "fuchsia.net.NameLookup"
}
func (c NameLookupInterfaceRequest) ToChannel() _zx.Channel {
	return c.Channel
}

const NameLookupName = "fuchsia.net.NameLookup"

type NameLookupStub struct {
	Impl NameLookup
}

func (s_ *NameLookupStub) Dispatch(ordinal_ uint64, data_ []byte, handles_ []_zx.Handle) (_bindings.Message, error) {
	switch ordinal_ {
	case NameLookupLookupIpOrdinal:
		in_ := nameLookupLookupIpRequest{}
		if _, _, err_ := _bindings.Unmarshal(data_, handles_, &in_); err_ != nil {
			return nil, err_
		}
		result, err_ := s_.Impl.LookupIp(in_.Hostname, in_.Options)
		out_ := nameLookupLookupIpResponse{}
		out_.Result = result
		return &out_, err_
	case NameLookupLookupHostnameOrdinal:
		in_ := nameLookupLookupHostnameRequest{}
		if _, _, err_ := _bindings.Unmarshal(data_, handles_, &in_); err_ != nil {
			return nil, err_
		}
		result, err_ := s_.Impl.LookupHostname(in_.Addr)
		out_ := nameLookupLookupHostnameResponse{}
		out_.Result = result
		return &out_, err_
	}
	return nil, _bindings.ErrUnknownOrdinal
}

type NameLookupService struct {
	_bindings.BindingSet
}

func (s *NameLookupService) Add(impl NameLookup, c _zx.Channel, onError func(error)) (_bindings.BindingKey, error) {
	return s.BindingSet.Add(&NameLookupStub{Impl: impl}, c, onError)
}

func (s *NameLookupService) EventProxyFor(key _bindings.BindingKey) (*NameLookupEventProxy, bool) {
	pxy, err := s.BindingSet.ProxyFor(key)
	return (*NameLookupEventProxy)(pxy), err
}

type NameLookupEventProxy _bindings.ChannelProxy

const (
	SocketCloneOrdinal          uint64 = 402549324 << 32
	SocketCloneGenOrdinal       uint64 = 402549324 << 32
	SocketCloseOrdinal          uint64 = 1387878023 << 32
	SocketCloseGenOrdinal       uint64 = 1387878023 << 32
	SocketDescribeOrdinal       uint64 = 526573406 << 32
	SocketDescribeGenOrdinal    uint64 = 526573406 << 32
	SocketOnOpenOrdinal         uint64 = 1191225277 << 32
	SocketOnOpenGenOrdinal      uint64 = 1191225277 << 32
	SocketSyncOrdinal           uint64 = 1648508842 << 32
	SocketSyncGenOrdinal        uint64 = 1648508842 << 32
	SocketGetAttrOrdinal        uint64 = 1166403528 << 32
	SocketGetAttrGenOrdinal     uint64 = 1166403528 << 32
	SocketSetAttrOrdinal        uint64 = 198530458 << 32
	SocketSetAttrGenOrdinal     uint64 = 198530458 << 32
	SocketIoctlOrdinal          uint64 = 905161895 << 32
	SocketIoctlGenOrdinal       uint64 = 905161895 << 32
	SocketBindOrdinal           uint64 = 2107785807 << 32
	SocketBindGenOrdinal        uint64 = 2107785807 << 32
	SocketConnectOrdinal        uint64 = 1836248485 << 32
	SocketConnectGenOrdinal     uint64 = 1836248485 << 32
	SocketListenOrdinal         uint64 = 2002279753 << 32
	SocketListenGenOrdinal      uint64 = 2002279753 << 32
	SocketAcceptOrdinal         uint64 = 1248811905 << 32
	SocketAcceptGenOrdinal      uint64 = 1248811905 << 32
	SocketClosePosixOrdinal     uint64 = 293098429 << 32
	SocketClosePosixGenOrdinal  uint64 = 293098429 << 32
	SocketGetSockNameOrdinal    uint64 = 437124354 << 32
	SocketGetSockNameGenOrdinal uint64 = 437124354 << 32
	SocketGetPeerNameOrdinal    uint64 = 417621512 << 32
	SocketGetPeerNameGenOrdinal uint64 = 417621512 << 32
	SocketSetSockOptOrdinal     uint64 = 1962895592 << 32
	SocketSetSockOptGenOrdinal  uint64 = 1962895592 << 32
	SocketGetSockOptOrdinal     uint64 = 1669394291 << 32
	SocketGetSockOptGenOrdinal  uint64 = 1669394291 << 32
	SocketIoctlPosixOrdinal     uint64 = 135381039 << 32
	SocketIoctlPosixGenOrdinal  uint64 = 135381039 << 32
)

type socketCloneRequest struct {
	_      struct{} `fidl2:"s,8,0"`
	Flags  uint32
	Object fuchsiaio.NodeInterfaceRequest `fidl2:"0"`
}

var _msocketCloneRequest = _bindings.CreateLazyMarshaler(socketCloneRequest{})

func (msg *socketCloneRequest) Marshaler() _bindings.Marshaler {
	return _msocketCloneRequest
}

type socketCloseResponse struct {
	_ struct{} `fidl2:"s,8,0"`
	S int32
}

var _msocketCloseResponse = _bindings.CreateLazyMarshaler(socketCloseResponse{})

func (msg *socketCloseResponse) Marshaler() _bindings.Marshaler {
	return _msocketCloseResponse
}

type socketDescribeResponse struct {
	_    struct{} `fidl2:"s,32,0"`
	Info fuchsiaio.NodeInfo
}

var _msocketDescribeResponse = _bindings.CreateLazyMarshaler(socketDescribeResponse{})

func (msg *socketDescribeResponse) Marshaler() _bindings.Marshaler {
	return _msocketDescribeResponse
}

type socketOnOpenResponse struct {
	_    struct{} `fidl2:"s,16,0"`
	S    int32
	Info *fuchsiaio.NodeInfo
}

var _msocketOnOpenResponse = _bindings.CreateLazyMarshaler(socketOnOpenResponse{})

func (msg *socketOnOpenResponse) Marshaler() _bindings.Marshaler {
	return _msocketOnOpenResponse
}

type socketSyncResponse struct {
	_ struct{} `fidl2:"s,8,0"`
	S int32
}

var _msocketSyncResponse = _bindings.CreateLazyMarshaler(socketSyncResponse{})

func (msg *socketSyncResponse) Marshaler() _bindings.Marshaler {
	return _msocketSyncResponse
}

type socketGetAttrResponse struct {
	_          struct{} `fidl2:"s,64,0"`
	S          int32
	Attributes fuchsiaio.NodeAttributes
}

var _msocketGetAttrResponse = _bindings.CreateLazyMarshaler(socketGetAttrResponse{})

func (msg *socketGetAttrResponse) Marshaler() _bindings.Marshaler {
	return _msocketGetAttrResponse
}

type socketSetAttrRequest struct {
	_          struct{} `fidl2:"s,64,0"`
	Flags      uint32
	Attributes fuchsiaio.NodeAttributes
}

var _msocketSetAttrRequest = _bindings.CreateLazyMarshaler(socketSetAttrRequest{})

func (msg *socketSetAttrRequest) Marshaler() _bindings.Marshaler {
	return _msocketSetAttrRequest
}

type socketSetAttrResponse struct {
	_ struct{} `fidl2:"s,8,0"`
	S int32
}

var _msocketSetAttrResponse = _bindings.CreateLazyMarshaler(socketSetAttrResponse{})

func (msg *socketSetAttrResponse) Marshaler() _bindings.Marshaler {
	return _msocketSetAttrResponse
}

type socketIoctlRequest struct {
	_       struct{} `fidl2:"s,48,0"`
	Opcode  uint32
	MaxOut  uint64
	Handles []_zx.Handle `fidl:"2" fidl2:"2,0"`
	In      []uint8      `fidl:"8192" fidl2:"8192"`
}

var _msocketIoctlRequest = _bindings.CreateLazyMarshaler(socketIoctlRequest{})

func (msg *socketIoctlRequest) Marshaler() _bindings.Marshaler {
	return _msocketIoctlRequest
}

type socketIoctlResponse struct {
	_       struct{} `fidl2:"s,40,0"`
	S       int32
	Handles []_zx.Handle `fidl:"2" fidl2:"2,0"`
	Out     []uint8      `fidl:"8192" fidl2:"8192"`
}

var _msocketIoctlResponse = _bindings.CreateLazyMarshaler(socketIoctlResponse{})

func (msg *socketIoctlResponse) Marshaler() _bindings.Marshaler {
	return _msocketIoctlResponse
}

type socketBindRequest struct {
	_    struct{} `fidl2:"s,16,0"`
	Addr []uint8  `fidl:"128" fidl2:"128"`
}

var _msocketBindRequest = _bindings.CreateLazyMarshaler(socketBindRequest{})

func (msg *socketBindRequest) Marshaler() _bindings.Marshaler {
	return _msocketBindRequest
}

type socketBindResponse struct {
	_    struct{} `fidl2:"s,8,0"`
	Code int16
}

var _msocketBindResponse = _bindings.CreateLazyMarshaler(socketBindResponse{})

func (msg *socketBindResponse) Marshaler() _bindings.Marshaler {
	return _msocketBindResponse
}

type socketConnectRequest struct {
	_    struct{} `fidl2:"s,16,0"`
	Addr []uint8  `fidl:"128" fidl2:"128"`
}

var _msocketConnectRequest = _bindings.CreateLazyMarshaler(socketConnectRequest{})

func (msg *socketConnectRequest) Marshaler() _bindings.Marshaler {
	return _msocketConnectRequest
}

type socketConnectResponse struct {
	_    struct{} `fidl2:"s,8,0"`
	Code int16
}

var _msocketConnectResponse = _bindings.CreateLazyMarshaler(socketConnectResponse{})

func (msg *socketConnectResponse) Marshaler() _bindings.Marshaler {
	return _msocketConnectResponse
}

type socketListenRequest struct {
	_       struct{} `fidl2:"s,8,0"`
	Backlog int16
}

var _msocketListenRequest = _bindings.CreateLazyMarshaler(socketListenRequest{})

func (msg *socketListenRequest) Marshaler() _bindings.Marshaler {
	return _msocketListenRequest
}

type socketListenResponse struct {
	_    struct{} `fidl2:"s,8,0"`
	Code int16
}

var _msocketListenResponse = _bindings.CreateLazyMarshaler(socketListenResponse{})

func (msg *socketListenResponse) Marshaler() _bindings.Marshaler {
	return _msocketListenResponse
}

type socketAcceptRequest struct {
	_     struct{} `fidl2:"s,8,0"`
	Flags int16
}

var _msocketAcceptRequest = _bindings.CreateLazyMarshaler(socketAcceptRequest{})

func (msg *socketAcceptRequest) Marshaler() _bindings.Marshaler {
	return _msocketAcceptRequest
}

type socketAcceptResponse struct {
	_    struct{} `fidl2:"s,8,0"`
	Code int16
	S    SocketInterface `fidl:"*"`
}

var _msocketAcceptResponse = _bindings.CreateLazyMarshaler(socketAcceptResponse{})

func (msg *socketAcceptResponse) Marshaler() _bindings.Marshaler {
	return _msocketAcceptResponse
}

type socketClosePosixResponse struct {
	_    struct{} `fidl2:"s,8,0"`
	Code int16
}

var _msocketClosePosixResponse = _bindings.CreateLazyMarshaler(socketClosePosixResponse{})

func (msg *socketClosePosixResponse) Marshaler() _bindings.Marshaler {
	return _msocketClosePosixResponse
}

type socketGetSockNameResponse struct {
	_    struct{} `fidl2:"s,24,0"`
	Code int16
	Addr []uint8 `fidl:"128" fidl2:"128"`
}

var _msocketGetSockNameResponse = _bindings.CreateLazyMarshaler(socketGetSockNameResponse{})

func (msg *socketGetSockNameResponse) Marshaler() _bindings.Marshaler {
	return _msocketGetSockNameResponse
}

type socketGetPeerNameResponse struct {
	_    struct{} `fidl2:"s,24,0"`
	Code int16
	Addr []uint8 `fidl:"128" fidl2:"128"`
}

var _msocketGetPeerNameResponse = _bindings.CreateLazyMarshaler(socketGetPeerNameResponse{})

func (msg *socketGetPeerNameResponse) Marshaler() _bindings.Marshaler {
	return _msocketGetPeerNameResponse
}

type socketSetSockOptRequest struct {
	_       struct{} `fidl2:"s,24,0"`
	Level   int16
	Optname int16
	Optval  []uint8 `fidl:"900" fidl2:"900"`
}

var _msocketSetSockOptRequest = _bindings.CreateLazyMarshaler(socketSetSockOptRequest{})

func (msg *socketSetSockOptRequest) Marshaler() _bindings.Marshaler {
	return _msocketSetSockOptRequest
}

type socketSetSockOptResponse struct {
	_    struct{} `fidl2:"s,8,0"`
	Code int16
}

var _msocketSetSockOptResponse = _bindings.CreateLazyMarshaler(socketSetSockOptResponse{})

func (msg *socketSetSockOptResponse) Marshaler() _bindings.Marshaler {
	return _msocketSetSockOptResponse
}

type socketGetSockOptRequest struct {
	_       struct{} `fidl2:"s,8,0"`
	Level   int16
	Optname int16
}

var _msocketGetSockOptRequest = _bindings.CreateLazyMarshaler(socketGetSockOptRequest{})

func (msg *socketGetSockOptRequest) Marshaler() _bindings.Marshaler {
	return _msocketGetSockOptRequest
}

type socketGetSockOptResponse struct {
	_      struct{} `fidl2:"s,24,0"`
	Code   int16
	Optval []uint8 `fidl:"900" fidl2:"900"`
}

var _msocketGetSockOptResponse = _bindings.CreateLazyMarshaler(socketGetSockOptResponse{})

func (msg *socketGetSockOptResponse) Marshaler() _bindings.Marshaler {
	return _msocketGetSockOptResponse
}

type socketIoctlPosixRequest struct {
	_   struct{} `fidl2:"s,24,0"`
	Req int16
	In  []uint8 `fidl:"900" fidl2:"900"`
}

var _msocketIoctlPosixRequest = _bindings.CreateLazyMarshaler(socketIoctlPosixRequest{})

func (msg *socketIoctlPosixRequest) Marshaler() _bindings.Marshaler {
	return _msocketIoctlPosixRequest
}

type socketIoctlPosixResponse struct {
	_    struct{} `fidl2:"s,24,0"`
	Code int16
	Out  []uint8 `fidl:"900" fidl2:"900"`
}

var _msocketIoctlPosixResponse = _bindings.CreateLazyMarshaler(socketIoctlPosixResponse{})

func (msg *socketIoctlPosixResponse) Marshaler() _bindings.Marshaler {
	return _msocketIoctlPosixResponse
}

type SocketInterface _bindings.ChannelProxy

// Create another connection to the same remote object.
//
// |flags| may be any of:
// - OPEN_RIGHT_*
// - OPEN_FLAG_APPEND
// - OPEN_FLAG_NO_REMOTE
// - OPEN_FLAG_DESCRIBE
// - CLONE_FLAG_SAME_RIGHTS
//
// All other flags are ignored.
//
// The OPEN_RIGHT_* bits in |flags| request corresponding rights over the resulting
// cloned object.
// The cloned object must have rights less than or equal to the original object.
// Alternatively, pass CLONE_FLAG_SAME_RIGHTS to inherit the rights on the source connection.
// It is invalid to pass any of the OPEN_RIGHT_* flags together with CLONE_FLAG_SAME_RIGHTS.
func (p *SocketInterface) Clone(flags uint32, object fuchsiaio.NodeInterfaceRequest) error {
	req_ := &socketCloneRequest{
		Flags:  flags,
		Object: object,
	}
	err := ((*_bindings.ChannelProxy)(p)).Send(SocketCloneOrdinal, req_)
	return err
}

// Terminates connection with object.
//
// This method does not require any rights.
func (p *SocketInterface) Close() (int32, error) {
	var req_ _bindings.Message
	resp_ := &socketCloseResponse{}
	err := ((*_bindings.ChannelProxy)(p)).Call(SocketCloseOrdinal, req_, resp_)
	return resp_.S, err
}

// Returns extra information about the type of the object.
// If the |Describe| operation fails, the connection is closed.
//
// This method does not require any rights.
func (p *SocketInterface) Describe() (fuchsiaio.NodeInfo, error) {
	var req_ _bindings.Message
	resp_ := &socketDescribeResponse{}
	err := ((*_bindings.ChannelProxy)(p)).Call(SocketDescribeOrdinal, req_, resp_)
	return resp_.Info, err
}

// An event produced eagerly by a FIDL server if requested by |OPEN_FLAG_DESCRIBE|.
//
// Indicates the success or failure of the open operation, and optionally describes the
// object. If the status is |ZX_OK|, |info| contains descriptive information about the object
// (the same as would be returned by |Describe|).
func (p *SocketInterface) ExpectOnOpen() (int32, *fuchsiaio.NodeInfo, error) {
	resp_ := &socketOnOpenResponse{}
	err := ((*_bindings.ChannelProxy)(p)).Recv(SocketOnOpenOrdinal, resp_)
	return resp_.S, resp_.Info, err
}

// Synchronizes updates to the node to the underlying media, if it exists.
//
// This method does not require any rights.
func (p *SocketInterface) Sync() (int32, error) {
	var req_ _bindings.Message
	resp_ := &socketSyncResponse{}
	err := ((*_bindings.ChannelProxy)(p)).Call(SocketSyncOrdinal, req_, resp_)
	return resp_.S, err
}

// Acquires information about the node.
//
// This method does not require any rights.
func (p *SocketInterface) GetAttr() (int32, fuchsiaio.NodeAttributes, error) {
	var req_ _bindings.Message
	resp_ := &socketGetAttrResponse{}
	err := ((*_bindings.ChannelProxy)(p)).Call(SocketGetAttrOrdinal, req_, resp_)
	return resp_.S, resp_.Attributes, err
}

// Updates information about the node.
// |flags| may be any of NODE_ATTRIBUTE_FLAG_*.
//
// This method requires following rights: OPEN_RIGHT_WRITABLE.
func (p *SocketInterface) SetAttr(flags uint32, attributes fuchsiaio.NodeAttributes) (int32, error) {
	req_ := &socketSetAttrRequest{
		Flags:      flags,
		Attributes: attributes,
	}
	resp_ := &socketSetAttrResponse{}
	err := ((*_bindings.ChannelProxy)(p)).Call(SocketSetAttrOrdinal, req_, resp_)
	return resp_.S, err
}

// Deprecated. Only for use with compatibility with devhost.
func (p *SocketInterface) Ioctl(opcode uint32, maxOut uint64, handles []_zx.Handle, in []uint8) (int32, []_zx.Handle, []uint8, error) {
	req_ := &socketIoctlRequest{
		Opcode:  opcode,
		MaxOut:  maxOut,
		Handles: handles,
		In:      in,
	}
	resp_ := &socketIoctlResponse{}
	err := ((*_bindings.ChannelProxy)(p)).Call(SocketIoctlOrdinal, req_, resp_)
	return resp_.S, resp_.Handles, resp_.Out, err
}

// Sets the local address used for the socket.
func (p *SocketInterface) Bind(addr []uint8) (int16, error) {
	req_ := &socketBindRequest{
		Addr: addr,
	}
	resp_ := &socketBindResponse{}
	err := ((*_bindings.ChannelProxy)(p)).Call(SocketBindOrdinal, req_, resp_)
	return resp_.Code, err
}

// Initiates a connection to a network endpoint.
func (p *SocketInterface) Connect(addr []uint8) (int16, error) {
	req_ := &socketConnectRequest{
		Addr: addr,
	}
	resp_ := &socketConnectResponse{}
	err := ((*_bindings.ChannelProxy)(p)).Call(SocketConnectOrdinal, req_, resp_)
	return resp_.Code, err
}

// Begin listening for new connections from network endpoints. At most |backlog| connections
// will be buffered.
func (p *SocketInterface) Listen(backlog int16) (int16, error) {
	req_ := &socketListenRequest{
		Backlog: backlog,
	}
	resp_ := &socketListenResponse{}
	err := ((*_bindings.ChannelProxy)(p)).Call(SocketListenOrdinal, req_, resp_)
	return resp_.Code, err
}

// Accepts an incoming connection from a network endpoint.
func (p *SocketInterface) Accept(flags int16) (int16, SocketInterface, error) {
	req_ := &socketAcceptRequest{
		Flags: flags,
	}
	resp_ := &socketAcceptResponse{}
	err := ((*_bindings.ChannelProxy)(p)).Call(SocketAcceptOrdinal, req_, resp_)
	return resp_.Code, resp_.S, err
}

// Closes the socket.
//
// Not named |Close| to avoid collision with composed protocols.
func (p *SocketInterface) ClosePosix() (int16, error) {
	var req_ _bindings.Message
	resp_ := &socketClosePosixResponse{}
	err := ((*_bindings.ChannelProxy)(p)).Call(SocketClosePosixOrdinal, req_, resp_)
	return resp_.Code, err
}

// Retrieves the local socket address.
func (p *SocketInterface) GetSockName() (int16, []uint8, error) {
	var req_ _bindings.Message
	resp_ := &socketGetSockNameResponse{}
	err := ((*_bindings.ChannelProxy)(p)).Call(SocketGetSockNameOrdinal, req_, resp_)
	return resp_.Code, resp_.Addr, err
}

// Retrieves the remote socket address.
func (p *SocketInterface) GetPeerName() (int16, []uint8, error) {
	var req_ _bindings.Message
	resp_ := &socketGetPeerNameResponse{}
	err := ((*_bindings.ChannelProxy)(p)).Call(SocketGetPeerNameOrdinal, req_, resp_)
	return resp_.Code, resp_.Addr, err
}

// Sets a socket option. TODO(NET-1699): link to description of supported socket options.
func (p *SocketInterface) SetSockOpt(level int16, optname int16, optval []uint8) (int16, error) {
	req_ := &socketSetSockOptRequest{
		Level:   level,
		Optname: optname,
		Optval:  optval,
	}
	resp_ := &socketSetSockOptResponse{}
	err := ((*_bindings.ChannelProxy)(p)).Call(SocketSetSockOptOrdinal, req_, resp_)
	return resp_.Code, err
}

// Retrieves the current value of a socket option. TODO(NET-1699): link to description of
// supported socket options.
func (p *SocketInterface) GetSockOpt(level int16, optname int16) (int16, []uint8, error) {
	req_ := &socketGetSockOptRequest{
		Level:   level,
		Optname: optname,
	}
	resp_ := &socketGetSockOptResponse{}
	err := ((*_bindings.ChannelProxy)(p)).Call(SocketGetSockOptOrdinal, req_, resp_)
	return resp_.Code, resp_.Optval, err
}

// Runs operations (e.g., get the receive timestamp of the last packet) on the socket.
//
// Not named |Ioctl| to avoid collision with composed protocols.
func (p *SocketInterface) IoctlPosix(req int16, in []uint8) (int16, []uint8, error) {
	req_ := &socketIoctlPosixRequest{
		Req: req,
		In:  in,
	}
	resp_ := &socketIoctlPosixResponse{}
	err := ((*_bindings.ChannelProxy)(p)).Call(SocketIoctlPosixOrdinal, req_, resp_)
	return resp_.Code, resp_.Out, err
}

// The control plane for a network socket. Once a socket has been retrieved from a
// |SocketProvider|, this interface is then used to further configure and use the socket.
// This interface is essentially POSIX. Its implementation must support Linux-specific arguments
// to {Get,Set}SockOpt.
type Socket interface {
	// Create another connection to the same remote object.
	//
	// |flags| may be any of:
	// - OPEN_RIGHT_*
	// - OPEN_FLAG_APPEND
	// - OPEN_FLAG_NO_REMOTE
	// - OPEN_FLAG_DESCRIBE
	// - CLONE_FLAG_SAME_RIGHTS
	//
	// All other flags are ignored.
	//
	// The OPEN_RIGHT_* bits in |flags| request corresponding rights over the resulting
	// cloned object.
	// The cloned object must have rights less than or equal to the original object.
	// Alternatively, pass CLONE_FLAG_SAME_RIGHTS to inherit the rights on the source connection.
	// It is invalid to pass any of the OPEN_RIGHT_* flags together with CLONE_FLAG_SAME_RIGHTS.
	Clone(flags uint32, object fuchsiaio.NodeInterfaceRequest) error
	// Terminates connection with object.
	//
	// This method does not require any rights.
	Close() (int32, error)
	// Returns extra information about the type of the object.
	// If the |Describe| operation fails, the connection is closed.
	//
	// This method does not require any rights.
	Describe() (fuchsiaio.NodeInfo, error)
	// An event produced eagerly by a FIDL server if requested by |OPEN_FLAG_DESCRIBE|.
	//
	// Indicates the success or failure of the open operation, and optionally describes the
	// object. If the status is |ZX_OK|, |info| contains descriptive information about the object
	// (the same as would be returned by |Describe|).
	// Synchronizes updates to the node to the underlying media, if it exists.
	//
	// This method does not require any rights.
	Sync() (int32, error)
	// Acquires information about the node.
	//
	// This method does not require any rights.
	GetAttr() (int32, fuchsiaio.NodeAttributes, error)
	// Updates information about the node.
	// |flags| may be any of NODE_ATTRIBUTE_FLAG_*.
	//
	// This method requires following rights: OPEN_RIGHT_WRITABLE.
	SetAttr(flags uint32, attributes fuchsiaio.NodeAttributes) (int32, error)
	// Deprecated. Only for use with compatibility with devhost.
	Ioctl(opcode uint32, maxOut uint64, handles []_zx.Handle, in []uint8) (int32, []_zx.Handle, []uint8, error)
	// Sets the local address used for the socket.
	Bind(addr []uint8) (int16, error)
	// Initiates a connection to a network endpoint.
	Connect(addr []uint8) (int16, error)
	// Begin listening for new connections from network endpoints. At most |backlog| connections
	// will be buffered.
	Listen(backlog int16) (int16, error)
	// Accepts an incoming connection from a network endpoint.
	Accept(flags int16) (int16, SocketInterface, error)
	// Closes the socket.
	//
	// Not named |Close| to avoid collision with composed protocols.
	ClosePosix() (int16, error)
	// Retrieves the local socket address.
	GetSockName() (int16, []uint8, error)
	// Retrieves the remote socket address.
	GetPeerName() (int16, []uint8, error)
	// Sets a socket option. TODO(NET-1699): link to description of supported socket options.
	SetSockOpt(level int16, optname int16, optval []uint8) (int16, error)
	// Retrieves the current value of a socket option. TODO(NET-1699): link to description of
	// supported socket options.
	GetSockOpt(level int16, optname int16) (int16, []uint8, error)
	// Runs operations (e.g., get the receive timestamp of the last packet) on the socket.
	//
	// Not named |Ioctl| to avoid collision with composed protocols.
	IoctlPosix(req int16, in []uint8) (int16, []uint8, error)
}

type SocketTransitionalBase struct{}

type SocketInterfaceRequest _bindings.InterfaceRequest

func NewSocketInterfaceRequest() (SocketInterfaceRequest, *SocketInterface, error) {
	req, cli, err := _bindings.NewInterfaceRequest()
	return SocketInterfaceRequest(req), (*SocketInterface)(cli), err
}

type SocketStub struct {
	Impl Socket
}

func (s_ *SocketStub) Dispatch(ordinal_ uint64, data_ []byte, handles_ []_zx.Handle) (_bindings.Message, error) {
	switch ordinal_ {
	case SocketCloneOrdinal:
		in_ := socketCloneRequest{}
		if _, _, err_ := _bindings.Unmarshal(data_, handles_, &in_); err_ != nil {
			return nil, err_
		}
		err_ := s_.Impl.Clone(in_.Flags, in_.Object)
		return nil, err_
	case SocketCloseOrdinal:
		s, err_ := s_.Impl.Close()
		out_ := socketCloseResponse{}
		out_.S = s
		return &out_, err_
	case SocketDescribeOrdinal:
		info, err_ := s_.Impl.Describe()
		out_ := socketDescribeResponse{}
		out_.Info = info
		return &out_, err_
	case SocketSyncOrdinal:
		s, err_ := s_.Impl.Sync()
		out_ := socketSyncResponse{}
		out_.S = s
		return &out_, err_
	case SocketGetAttrOrdinal:
		s, attributes, err_ := s_.Impl.GetAttr()
		out_ := socketGetAttrResponse{}
		out_.S = s
		out_.Attributes = attributes
		return &out_, err_
	case SocketSetAttrOrdinal:
		in_ := socketSetAttrRequest{}
		if _, _, err_ := _bindings.Unmarshal(data_, handles_, &in_); err_ != nil {
			return nil, err_
		}
		s, err_ := s_.Impl.SetAttr(in_.Flags, in_.Attributes)
		out_ := socketSetAttrResponse{}
		out_.S = s
		return &out_, err_
	case SocketIoctlOrdinal:
		in_ := socketIoctlRequest{}
		if _, _, err_ := _bindings.Unmarshal(data_, handles_, &in_); err_ != nil {
			return nil, err_
		}
		s, handles, out, err_ := s_.Impl.Ioctl(in_.Opcode, in_.MaxOut, in_.Handles, in_.In)
		out_ := socketIoctlResponse{}
		out_.S = s
		out_.Handles = handles
		out_.Out = out
		return &out_, err_
	case SocketBindOrdinal:
		in_ := socketBindRequest{}
		if _, _, err_ := _bindings.Unmarshal(data_, handles_, &in_); err_ != nil {
			return nil, err_
		}
		code, err_ := s_.Impl.Bind(in_.Addr)
		out_ := socketBindResponse{}
		out_.Code = code
		return &out_, err_
	case SocketConnectOrdinal:
		in_ := socketConnectRequest{}
		if _, _, err_ := _bindings.Unmarshal(data_, handles_, &in_); err_ != nil {
			return nil, err_
		}
		code, err_ := s_.Impl.Connect(in_.Addr)
		out_ := socketConnectResponse{}
		out_.Code = code
		return &out_, err_
	case SocketListenOrdinal:
		in_ := socketListenRequest{}
		if _, _, err_ := _bindings.Unmarshal(data_, handles_, &in_); err_ != nil {
			return nil, err_
		}
		code, err_ := s_.Impl.Listen(in_.Backlog)
		out_ := socketListenResponse{}
		out_.Code = code
		return &out_, err_
	case SocketAcceptOrdinal:
		in_ := socketAcceptRequest{}
		if _, _, err_ := _bindings.Unmarshal(data_, handles_, &in_); err_ != nil {
			return nil, err_
		}
		code, s, err_ := s_.Impl.Accept(in_.Flags)
		out_ := socketAcceptResponse{}
		out_.Code = code
		out_.S = s
		return &out_, err_
	case SocketClosePosixOrdinal:
		code, err_ := s_.Impl.ClosePosix()
		out_ := socketClosePosixResponse{}
		out_.Code = code
		return &out_, err_
	case SocketGetSockNameOrdinal:
		code, addr, err_ := s_.Impl.GetSockName()
		out_ := socketGetSockNameResponse{}
		out_.Code = code
		out_.Addr = addr
		return &out_, err_
	case SocketGetPeerNameOrdinal:
		code, addr, err_ := s_.Impl.GetPeerName()
		out_ := socketGetPeerNameResponse{}
		out_.Code = code
		out_.Addr = addr
		return &out_, err_
	case SocketSetSockOptOrdinal:
		in_ := socketSetSockOptRequest{}
		if _, _, err_ := _bindings.Unmarshal(data_, handles_, &in_); err_ != nil {
			return nil, err_
		}
		code, err_ := s_.Impl.SetSockOpt(in_.Level, in_.Optname, in_.Optval)
		out_ := socketSetSockOptResponse{}
		out_.Code = code
		return &out_, err_
	case SocketGetSockOptOrdinal:
		in_ := socketGetSockOptRequest{}
		if _, _, err_ := _bindings.Unmarshal(data_, handles_, &in_); err_ != nil {
			return nil, err_
		}
		code, optval, err_ := s_.Impl.GetSockOpt(in_.Level, in_.Optname)
		out_ := socketGetSockOptResponse{}
		out_.Code = code
		out_.Optval = optval
		return &out_, err_
	case SocketIoctlPosixOrdinal:
		in_ := socketIoctlPosixRequest{}
		if _, _, err_ := _bindings.Unmarshal(data_, handles_, &in_); err_ != nil {
			return nil, err_
		}
		code, out, err_ := s_.Impl.IoctlPosix(in_.Req, in_.In)
		out_ := socketIoctlPosixResponse{}
		out_.Code = code
		out_.Out = out
		return &out_, err_
	}
	return nil, _bindings.ErrUnknownOrdinal
}

type SocketService struct {
	_bindings.BindingSet
}

func (s *SocketService) Add(impl Socket, c _zx.Channel, onError func(error)) (_bindings.BindingKey, error) {
	return s.BindingSet.Add(&SocketStub{Impl: impl}, c, onError)
}

func (s *SocketService) EventProxyFor(key _bindings.BindingKey) (*SocketEventProxy, bool) {
	pxy, err := s.BindingSet.ProxyFor(key)
	return (*SocketEventProxy)(pxy), err
}

type SocketEventProxy _bindings.ChannelProxy

func (p *SocketEventProxy) OnOpen(s int32, info *fuchsiaio.NodeInfo) error {
	event_ := &socketOnOpenResponse{
		S:    s,
		Info: info,
	}
	return ((*_bindings.ChannelProxy)(p)).Send(SocketOnOpenOrdinal, event_)
}

const (
	SocketProviderSocketOrdinal          uint64 = 316444173 << 32
	SocketProviderSocketGenOrdinal       uint64 = 316444173 << 32
	SocketProviderCreateSocketOrdinal    uint64 = 130283336 << 32
	SocketProviderCreateSocketGenOrdinal uint64 = 130283336 << 32
	SocketProviderGetAddrInfoOrdinal     uint64 = 498796293 << 32
	SocketProviderGetAddrInfoGenOrdinal  uint64 = 498796293 << 32
)

type socketProviderSocketRequest struct {
	_        struct{} `fidl2:"s,8,0"`
	Domain   int16
	Type     int16
	Protocol int16
}

var _msocketProviderSocketRequest = _bindings.CreateLazyMarshaler(socketProviderSocketRequest{})

func (msg *socketProviderSocketRequest) Marshaler() _bindings.Marshaler {
	return _msocketProviderSocketRequest
}

type socketProviderSocketResponse struct {
	_    struct{} `fidl2:"s,8,0"`
	Code int16
	S    _zx.Socket `fidl:"*" fidl2:"1"`
}

var _msocketProviderSocketResponse = _bindings.CreateLazyMarshaler(socketProviderSocketResponse{})

func (msg *socketProviderSocketResponse) Marshaler() _bindings.Marshaler {
	return _msocketProviderSocketResponse
}

type socketProviderCreateSocketRequest struct {
	_        struct{} `fidl2:"s,8,0"`
	Domain   int16
	Type     int16
	Protocol int16
}

var _msocketProviderCreateSocketRequest = _bindings.CreateLazyMarshaler(socketProviderCreateSocketRequest{})

func (msg *socketProviderCreateSocketRequest) Marshaler() _bindings.Marshaler {
	return _msocketProviderCreateSocketRequest
}

type socketProviderCreateSocketResponse struct {
	_    struct{} `fidl2:"s,8,0"`
	Code int16
	S    SocketInterface `fidl:"*"`
}

var _msocketProviderCreateSocketResponse = _bindings.CreateLazyMarshaler(socketProviderCreateSocketResponse{})

func (msg *socketProviderCreateSocketResponse) Marshaler() _bindings.Marshaler {
	return _msocketProviderCreateSocketResponse
}

type socketProviderGetAddrInfoRequest struct {
	_       struct{} `fidl2:"s,40,0"`
	Node    *string  `fidl:"256" fidl2:"256"`
	Service *string  `fidl:"256" fidl2:"256"`
	Hints   *AddrInfoHints
}

var _msocketProviderGetAddrInfoRequest = _bindings.CreateLazyMarshaler(socketProviderGetAddrInfoRequest{})

func (msg *socketProviderGetAddrInfoRequest) Marshaler() _bindings.Marshaler {
	return _msocketProviderGetAddrInfoRequest
}

type socketProviderGetAddrInfoResponse struct {
	_      struct{} `fidl2:"s,168,0"`
	Status AddrInfoStatus
	Nres   uint32
	Res    [4]AddrInfo
}

var _msocketProviderGetAddrInfoResponse = _bindings.CreateLazyMarshaler(socketProviderGetAddrInfoResponse{})

func (msg *socketProviderGetAddrInfoResponse) Marshaler() _bindings.Marshaler {
	return _msocketProviderGetAddrInfoResponse
}

type SocketProviderInterface _bindings.ChannelProxy

// Requests a socket with the specified parameters. Values for |code| are defined in
// errno.h.
func (p *SocketProviderInterface) Socket(domain int16, type_ int16, protocol int16) (int16, _zx.Socket, error) {
	req_ := &socketProviderSocketRequest{
		Domain:   domain,
		Type:     type_,
		Protocol: protocol,
	}
	resp_ := &socketProviderSocketResponse{}
	err := ((*_bindings.ChannelProxy)(p)).Call(SocketProviderSocketOrdinal, req_, resp_)
	return resp_.Code, resp_.S, err
}

// Requests a socket with the specified parameters. Values for |code| are defined in
// errno.h.
func (p *SocketProviderInterface) CreateSocket(domain int16, type_ int16, protocol int16) (int16, SocketInterface, error) {
	req_ := &socketProviderCreateSocketRequest{
		Domain:   domain,
		Type:     type_,
		Protocol: protocol,
	}
	resp_ := &socketProviderCreateSocketResponse{}
	err := ((*_bindings.ChannelProxy)(p)).Call(SocketProviderCreateSocketOrdinal, req_, resp_)
	return resp_.Code, resp_.S, err
}

// Retrieves information about the address of a node and/or service. The number of valid
// results in |res| is given by the |count| return value.
func (p *SocketProviderInterface) GetAddrInfo(node *string, service *string, hints *AddrInfoHints) (AddrInfoStatus, uint32, [4]AddrInfo, error) {
	req_ := &socketProviderGetAddrInfoRequest{
		Node:    node,
		Service: service,
		Hints:   hints,
	}
	resp_ := &socketProviderGetAddrInfoResponse{}
	err := ((*_bindings.ChannelProxy)(p)).Call(SocketProviderGetAddrInfoOrdinal, req_, resp_)
	return resp_.Status, resp_.Nres, resp_.Res, err
}

// SocketProvider implements the POSIX sockets API.
type SocketProvider interface {
	// Requests a socket with the specified parameters. Values for |code| are defined in
	// errno.h.
	Socket(domain int16, type_ int16, protocol int16) (int16, _zx.Socket, error)
	// Requests a socket with the specified parameters. Values for |code| are defined in
	// errno.h.
	CreateSocket(domain int16, type_ int16, protocol int16) (int16, SocketInterface, error)
	// Retrieves information about the address of a node and/or service. The number of valid
	// results in |res| is given by the |count| return value.
	GetAddrInfo(node *string, service *string, hints *AddrInfoHints) (AddrInfoStatus, uint32, [4]AddrInfo, error)
}

type SocketProviderTransitionalBase struct{}

type SocketProviderInterfaceRequest _bindings.InterfaceRequest

func NewSocketProviderInterfaceRequest() (SocketProviderInterfaceRequest, *SocketProviderInterface, error) {
	req, cli, err := _bindings.NewInterfaceRequest()
	return SocketProviderInterfaceRequest(req), (*SocketProviderInterface)(cli), err
}

// Implements ServiceRequest.
func (_ SocketProviderInterfaceRequest) Name() string {
	return "fuchsia.net.SocketProvider"
}
func (c SocketProviderInterfaceRequest) ToChannel() _zx.Channel {
	return c.Channel
}

const SocketProviderName = "fuchsia.net.SocketProvider"

type SocketProviderStub struct {
	Impl SocketProvider
}

func (s_ *SocketProviderStub) Dispatch(ordinal_ uint64, data_ []byte, handles_ []_zx.Handle) (_bindings.Message, error) {
	switch ordinal_ {
	case SocketProviderSocketOrdinal:
		in_ := socketProviderSocketRequest{}
		if _, _, err_ := _bindings.Unmarshal(data_, handles_, &in_); err_ != nil {
			return nil, err_
		}
		code, s, err_ := s_.Impl.Socket(in_.Domain, in_.Type, in_.Protocol)
		out_ := socketProviderSocketResponse{}
		out_.Code = code
		out_.S = s
		return &out_, err_
	case SocketProviderCreateSocketOrdinal:
		in_ := socketProviderCreateSocketRequest{}
		if _, _, err_ := _bindings.Unmarshal(data_, handles_, &in_); err_ != nil {
			return nil, err_
		}
		code, s, err_ := s_.Impl.CreateSocket(in_.Domain, in_.Type, in_.Protocol)
		out_ := socketProviderCreateSocketResponse{}
		out_.Code = code
		out_.S = s
		return &out_, err_
	case SocketProviderGetAddrInfoOrdinal:
		in_ := socketProviderGetAddrInfoRequest{}
		if _, _, err_ := _bindings.Unmarshal(data_, handles_, &in_); err_ != nil {
			return nil, err_
		}
		status, nres, res, err_ := s_.Impl.GetAddrInfo(in_.Node, in_.Service, in_.Hints)
		out_ := socketProviderGetAddrInfoResponse{}
		out_.Status = status
		out_.Nres = nres
		out_.Res = res
		return &out_, err_
	}
	return nil, _bindings.ErrUnknownOrdinal
}

type SocketProviderService struct {
	_bindings.BindingSet
}

func (s *SocketProviderService) Add(impl SocketProvider, c _zx.Channel, onError func(error)) (_bindings.BindingKey, error) {
	return s.BindingSet.Add(&SocketProviderStub{Impl: impl}, c, onError)
}

func (s *SocketProviderService) EventProxyFor(key _bindings.BindingKey) (*SocketProviderEventProxy, bool) {
	pxy, err := s.BindingSet.ProxyFor(key)
	return (*SocketProviderEventProxy)(pxy), err
}

type SocketProviderEventProxy _bindings.ChannelProxy

const (
	SocketControlBindOrdinal           uint64 = 2092731140 << 32
	SocketControlBindGenOrdinal        uint64 = 2092731140 << 32
	SocketControlConnectOrdinal        uint64 = 345505709 << 32
	SocketControlConnectGenOrdinal     uint64 = 345505709 << 32
	SocketControlListenOrdinal         uint64 = 1117818704 << 32
	SocketControlListenGenOrdinal      uint64 = 1117818704 << 32
	SocketControlAcceptOrdinal         uint64 = 796734679 << 32
	SocketControlAcceptGenOrdinal      uint64 = 796734679 << 32
	SocketControlCloseOrdinal          uint64 = 506040350 << 32
	SocketControlCloseGenOrdinal       uint64 = 506040350 << 32
	SocketControlGetSockNameOrdinal    uint64 = 764939941 << 32
	SocketControlGetSockNameGenOrdinal uint64 = 764939941 << 32
	SocketControlGetPeerNameOrdinal    uint64 = 472396488 << 32
	SocketControlGetPeerNameGenOrdinal uint64 = 472396488 << 32
	SocketControlSetSockOptOrdinal     uint64 = 1365685084 << 32
	SocketControlSetSockOptGenOrdinal  uint64 = 1365685084 << 32
	SocketControlGetSockOptOrdinal     uint64 = 2132650507 << 32
	SocketControlGetSockOptGenOrdinal  uint64 = 2132650507 << 32
	SocketControlIoctlOrdinal          uint64 = 1157859964 << 32
	SocketControlIoctlGenOrdinal       uint64 = 1157859964 << 32
)

type socketControlBindRequest struct {
	_    struct{} `fidl2:"s,16,0"`
	Addr []uint8  `fidl:"128" fidl2:"128"`
}

var _msocketControlBindRequest = _bindings.CreateLazyMarshaler(socketControlBindRequest{})

func (msg *socketControlBindRequest) Marshaler() _bindings.Marshaler {
	return _msocketControlBindRequest
}

type socketControlBindResponse struct {
	_    struct{} `fidl2:"s,8,0"`
	Code int16
}

var _msocketControlBindResponse = _bindings.CreateLazyMarshaler(socketControlBindResponse{})

func (msg *socketControlBindResponse) Marshaler() _bindings.Marshaler {
	return _msocketControlBindResponse
}

type socketControlConnectRequest struct {
	_    struct{} `fidl2:"s,16,0"`
	Addr []uint8  `fidl:"128" fidl2:"128"`
}

var _msocketControlConnectRequest = _bindings.CreateLazyMarshaler(socketControlConnectRequest{})

func (msg *socketControlConnectRequest) Marshaler() _bindings.Marshaler {
	return _msocketControlConnectRequest
}

type socketControlConnectResponse struct {
	_    struct{} `fidl2:"s,8,0"`
	Code int16
}

var _msocketControlConnectResponse = _bindings.CreateLazyMarshaler(socketControlConnectResponse{})

func (msg *socketControlConnectResponse) Marshaler() _bindings.Marshaler {
	return _msocketControlConnectResponse
}

type socketControlListenRequest struct {
	_       struct{} `fidl2:"s,8,0"`
	Backlog int16
}

var _msocketControlListenRequest = _bindings.CreateLazyMarshaler(socketControlListenRequest{})

func (msg *socketControlListenRequest) Marshaler() _bindings.Marshaler {
	return _msocketControlListenRequest
}

type socketControlListenResponse struct {
	_    struct{} `fidl2:"s,8,0"`
	Code int16
}

var _msocketControlListenResponse = _bindings.CreateLazyMarshaler(socketControlListenResponse{})

func (msg *socketControlListenResponse) Marshaler() _bindings.Marshaler {
	return _msocketControlListenResponse
}

type socketControlAcceptRequest struct {
	_     struct{} `fidl2:"s,8,0"`
	Flags int16
}

var _msocketControlAcceptRequest = _bindings.CreateLazyMarshaler(socketControlAcceptRequest{})

func (msg *socketControlAcceptRequest) Marshaler() _bindings.Marshaler {
	return _msocketControlAcceptRequest
}

type socketControlAcceptResponse struct {
	_    struct{} `fidl2:"s,8,0"`
	Code int16
}

var _msocketControlAcceptResponse = _bindings.CreateLazyMarshaler(socketControlAcceptResponse{})

func (msg *socketControlAcceptResponse) Marshaler() _bindings.Marshaler {
	return _msocketControlAcceptResponse
}

type socketControlCloseResponse struct {
	_    struct{} `fidl2:"s,8,0"`
	Code int16
}

var _msocketControlCloseResponse = _bindings.CreateLazyMarshaler(socketControlCloseResponse{})

func (msg *socketControlCloseResponse) Marshaler() _bindings.Marshaler {
	return _msocketControlCloseResponse
}

type socketControlGetSockNameResponse struct {
	_    struct{} `fidl2:"s,24,0"`
	Code int16
	Addr []uint8 `fidl:"128" fidl2:"128"`
}

var _msocketControlGetSockNameResponse = _bindings.CreateLazyMarshaler(socketControlGetSockNameResponse{})

func (msg *socketControlGetSockNameResponse) Marshaler() _bindings.Marshaler {
	return _msocketControlGetSockNameResponse
}

type socketControlGetPeerNameResponse struct {
	_    struct{} `fidl2:"s,24,0"`
	Code int16
	Addr []uint8 `fidl:"128" fidl2:"128"`
}

var _msocketControlGetPeerNameResponse = _bindings.CreateLazyMarshaler(socketControlGetPeerNameResponse{})

func (msg *socketControlGetPeerNameResponse) Marshaler() _bindings.Marshaler {
	return _msocketControlGetPeerNameResponse
}

type socketControlSetSockOptRequest struct {
	_       struct{} `fidl2:"s,24,0"`
	Level   int16
	Optname int16
	Optval  []uint8 `fidl:"900" fidl2:"900"`
}

var _msocketControlSetSockOptRequest = _bindings.CreateLazyMarshaler(socketControlSetSockOptRequest{})

func (msg *socketControlSetSockOptRequest) Marshaler() _bindings.Marshaler {
	return _msocketControlSetSockOptRequest
}

type socketControlSetSockOptResponse struct {
	_    struct{} `fidl2:"s,8,0"`
	Code int16
}

var _msocketControlSetSockOptResponse = _bindings.CreateLazyMarshaler(socketControlSetSockOptResponse{})

func (msg *socketControlSetSockOptResponse) Marshaler() _bindings.Marshaler {
	return _msocketControlSetSockOptResponse
}

type socketControlGetSockOptRequest struct {
	_       struct{} `fidl2:"s,8,0"`
	Level   int16
	Optname int16
}

var _msocketControlGetSockOptRequest = _bindings.CreateLazyMarshaler(socketControlGetSockOptRequest{})

func (msg *socketControlGetSockOptRequest) Marshaler() _bindings.Marshaler {
	return _msocketControlGetSockOptRequest
}

type socketControlGetSockOptResponse struct {
	_      struct{} `fidl2:"s,24,0"`
	Code   int16
	Optval []uint8 `fidl:"900" fidl2:"900"`
}

var _msocketControlGetSockOptResponse = _bindings.CreateLazyMarshaler(socketControlGetSockOptResponse{})

func (msg *socketControlGetSockOptResponse) Marshaler() _bindings.Marshaler {
	return _msocketControlGetSockOptResponse
}

type socketControlIoctlRequest struct {
	_   struct{} `fidl2:"s,24,0"`
	Req int16
	In  []uint8 `fidl:"900" fidl2:"900"`
}

var _msocketControlIoctlRequest = _bindings.CreateLazyMarshaler(socketControlIoctlRequest{})

func (msg *socketControlIoctlRequest) Marshaler() _bindings.Marshaler {
	return _msocketControlIoctlRequest
}

type socketControlIoctlResponse struct {
	_    struct{} `fidl2:"s,24,0"`
	Code int16
	Out  []uint8 `fidl:"900" fidl2:"900"`
}

var _msocketControlIoctlResponse = _bindings.CreateLazyMarshaler(socketControlIoctlResponse{})

func (msg *socketControlIoctlResponse) Marshaler() _bindings.Marshaler {
	return _msocketControlIoctlResponse
}

type SocketControlInterface _bindings.SocketControlProxy

// Sets the local address used for the socket.
func (p *SocketControlInterface) Bind(addr []uint8) (int16, error) {
	req_ := &socketControlBindRequest{
		Addr: addr,
	}
	resp_ := &socketControlBindResponse{}
	err := ((*_bindings.SocketControlProxy)(p)).Call(SocketControlBindOrdinal, req_, resp_)
	return resp_.Code, err
}

// Initiates a connection to a network endpoint.
func (p *SocketControlInterface) Connect(addr []uint8) (int16, error) {
	req_ := &socketControlConnectRequest{
		Addr: addr,
	}
	resp_ := &socketControlConnectResponse{}
	err := ((*_bindings.SocketControlProxy)(p)).Call(SocketControlConnectOrdinal, req_, resp_)
	return resp_.Code, err
}

// Begin listening for new connections from network endpoints. At most |backlog| connections
// will be buffered.
func (p *SocketControlInterface) Listen(backlog int16) (int16, error) {
	req_ := &socketControlListenRequest{
		Backlog: backlog,
	}
	resp_ := &socketControlListenResponse{}
	err := ((*_bindings.SocketControlProxy)(p)).Call(SocketControlListenOrdinal, req_, resp_)
	return resp_.Code, err
}

// Accepts an incoming connection from a network endpoint.
func (p *SocketControlInterface) Accept(flags int16) (int16, error) {
	req_ := &socketControlAcceptRequest{
		Flags: flags,
	}
	resp_ := &socketControlAcceptResponse{}
	err := ((*_bindings.SocketControlProxy)(p)).Call(SocketControlAcceptOrdinal, req_, resp_)
	return resp_.Code, err
}

// Closes the socket.
func (p *SocketControlInterface) Close() (int16, error) {
	var req_ _bindings.Message
	resp_ := &socketControlCloseResponse{}
	err := ((*_bindings.SocketControlProxy)(p)).Call(SocketControlCloseOrdinal, req_, resp_)
	return resp_.Code, err
}

// Retrieves the local socket address.
func (p *SocketControlInterface) GetSockName() (int16, []uint8, error) {
	var req_ _bindings.Message
	resp_ := &socketControlGetSockNameResponse{}
	err := ((*_bindings.SocketControlProxy)(p)).Call(SocketControlGetSockNameOrdinal, req_, resp_)
	return resp_.Code, resp_.Addr, err
}

// Retrieves the remote socket address.
func (p *SocketControlInterface) GetPeerName() (int16, []uint8, error) {
	var req_ _bindings.Message
	resp_ := &socketControlGetPeerNameResponse{}
	err := ((*_bindings.SocketControlProxy)(p)).Call(SocketControlGetPeerNameOrdinal, req_, resp_)
	return resp_.Code, resp_.Addr, err
}

// Sets a socket option. TODO(NET-1699): link to description of supported socket options.
func (p *SocketControlInterface) SetSockOpt(level int16, optname int16, optval []uint8) (int16, error) {
	req_ := &socketControlSetSockOptRequest{
		Level:   level,
		Optname: optname,
		Optval:  optval,
	}
	resp_ := &socketControlSetSockOptResponse{}
	err := ((*_bindings.SocketControlProxy)(p)).Call(SocketControlSetSockOptOrdinal, req_, resp_)
	return resp_.Code, err
}

// Retrieves the current value of a socket option. TODO(NET-1699): link to description of
// supported socket options.
func (p *SocketControlInterface) GetSockOpt(level int16, optname int16) (int16, []uint8, error) {
	req_ := &socketControlGetSockOptRequest{
		Level:   level,
		Optname: optname,
	}
	resp_ := &socketControlGetSockOptResponse{}
	err := ((*_bindings.SocketControlProxy)(p)).Call(SocketControlGetSockOptOrdinal, req_, resp_)
	return resp_.Code, resp_.Optval, err
}

// Runs operations (e.g., get the receive timestamp of the last packet) on the socket.
func (p *SocketControlInterface) Ioctl(req int16, in []uint8) (int16, []uint8, error) {
	req_ := &socketControlIoctlRequest{
		Req: req,
		In:  in,
	}
	resp_ := &socketControlIoctlResponse{}
	err := ((*_bindings.SocketControlProxy)(p)).Call(SocketControlIoctlOrdinal, req_, resp_)
	return resp_.Code, resp_.Out, err
}

// The control plane for a network socket. Once a socket has been retrieved from a
// |SocketProvider|, this interface is then used to further configure and use the socket.
// This interface is essentially POSIX. Its implementation must support Linux-specific arguments
// to {Get,Set}SockOpt.
type SocketControl interface {
	// Sets the local address used for the socket.
	Bind(addr []uint8) (int16, error)
	// Initiates a connection to a network endpoint.
	Connect(addr []uint8) (int16, error)
	// Begin listening for new connections from network endpoints. At most |backlog| connections
	// will be buffered.
	Listen(backlog int16) (int16, error)
	// Accepts an incoming connection from a network endpoint.
	Accept(flags int16) (int16, error)
	// Closes the socket.
	Close() (int16, error)
	// Retrieves the local socket address.
	GetSockName() (int16, []uint8, error)
	// Retrieves the remote socket address.
	GetPeerName() (int16, []uint8, error)
	// Sets a socket option. TODO(NET-1699): link to description of supported socket options.
	SetSockOpt(level int16, optname int16, optval []uint8) (int16, error)
	// Retrieves the current value of a socket option. TODO(NET-1699): link to description of
	// supported socket options.
	GetSockOpt(level int16, optname int16) (int16, []uint8, error)
	// Runs operations (e.g., get the receive timestamp of the last packet) on the socket.
	Ioctl(req int16, in []uint8) (int16, []uint8, error)
}

type SocketControlTransitionalBase struct{}

type SocketControlStub struct {
	Impl SocketControl
}

func (s_ *SocketControlStub) Dispatch(ordinal_ uint64, data_ []byte, handles_ []_zx.Handle) (_bindings.Message, error) {
	switch ordinal_ {
	case SocketControlBindOrdinal:
		in_ := socketControlBindRequest{}
		if _, _, err_ := _bindings.Unmarshal(data_, handles_, &in_); err_ != nil {
			return nil, err_
		}
		code, err_ := s_.Impl.Bind(in_.Addr)
		out_ := socketControlBindResponse{}
		out_.Code = code
		return &out_, err_
	case SocketControlConnectOrdinal:
		in_ := socketControlConnectRequest{}
		if _, _, err_ := _bindings.Unmarshal(data_, handles_, &in_); err_ != nil {
			return nil, err_
		}
		code, err_ := s_.Impl.Connect(in_.Addr)
		out_ := socketControlConnectResponse{}
		out_.Code = code
		return &out_, err_
	case SocketControlListenOrdinal:
		in_ := socketControlListenRequest{}
		if _, _, err_ := _bindings.Unmarshal(data_, handles_, &in_); err_ != nil {
			return nil, err_
		}
		code, err_ := s_.Impl.Listen(in_.Backlog)
		out_ := socketControlListenResponse{}
		out_.Code = code
		return &out_, err_
	case SocketControlAcceptOrdinal:
		in_ := socketControlAcceptRequest{}
		if _, _, err_ := _bindings.Unmarshal(data_, handles_, &in_); err_ != nil {
			return nil, err_
		}
		code, err_ := s_.Impl.Accept(in_.Flags)
		out_ := socketControlAcceptResponse{}
		out_.Code = code
		return &out_, err_
	case SocketControlCloseOrdinal:
		code, err_ := s_.Impl.Close()
		out_ := socketControlCloseResponse{}
		out_.Code = code
		return &out_, err_
	case SocketControlGetSockNameOrdinal:
		code, addr, err_ := s_.Impl.GetSockName()
		out_ := socketControlGetSockNameResponse{}
		out_.Code = code
		out_.Addr = addr
		return &out_, err_
	case SocketControlGetPeerNameOrdinal:
		code, addr, err_ := s_.Impl.GetPeerName()
		out_ := socketControlGetPeerNameResponse{}
		out_.Code = code
		out_.Addr = addr
		return &out_, err_
	case SocketControlSetSockOptOrdinal:
		in_ := socketControlSetSockOptRequest{}
		if _, _, err_ := _bindings.Unmarshal(data_, handles_, &in_); err_ != nil {
			return nil, err_
		}
		code, err_ := s_.Impl.SetSockOpt(in_.Level, in_.Optname, in_.Optval)
		out_ := socketControlSetSockOptResponse{}
		out_.Code = code
		return &out_, err_
	case SocketControlGetSockOptOrdinal:
		in_ := socketControlGetSockOptRequest{}
		if _, _, err_ := _bindings.Unmarshal(data_, handles_, &in_); err_ != nil {
			return nil, err_
		}
		code, optval, err_ := s_.Impl.GetSockOpt(in_.Level, in_.Optname)
		out_ := socketControlGetSockOptResponse{}
		out_.Code = code
		out_.Optval = optval
		return &out_, err_
	case SocketControlIoctlOrdinal:
		in_ := socketControlIoctlRequest{}
		if _, _, err_ := _bindings.Unmarshal(data_, handles_, &in_); err_ != nil {
			return nil, err_
		}
		code, out, err_ := s_.Impl.Ioctl(in_.Req, in_.In)
		out_ := socketControlIoctlResponse{}
		out_.Code = code
		out_.Out = out
		return &out_, err_
	}
	return nil, _bindings.ErrUnknownOrdinal
}

type SocketControlEventProxy _bindings.SocketControlProxy
