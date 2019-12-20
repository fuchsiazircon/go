// Copyright 2017 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package zxsocket

import (
	"io"
	"strconv"
	"syscall"
	"syscall/zx"
	"syscall/zx/fdio"
	fidlIo "syscall/zx/io"
	"syscall/zx/mxnet"
	"syscall/zx/net"
	"syscall/zx/zxwait"
	"unsafe"
)

const ZXSIO_SIGNAL_INCOMING = zx.SignalUser0
const ZXSIO_SIGNAL_OUTGOING = zx.SignalUser1
const ZXSIO_SIGNAL_CONNECTED = zx.SignalUser3
const ZXSIO_SIGNAL_SHUTDOWN_READ = zx.SignalUser4
const ZXSIO_SIGNAL_SHUTDOWN_WRITE = zx.SignalUser4

var _ DatagramSocket = (*socket)(nil)
var _ StreamSocket = (*socket)(nil)

var _ DatagramSocket = (*datagramSocket)(nil)
var _ StreamSocket = (*streamSocket)(nil)

type Socket interface {
	fdio.FDIO
	Bind([]byte) error
	Connect([]byte) error
	GetPeerName() (mxnet.Addr, uint16, error)
	GetSockName() (mxnet.Addr, uint16, error)
	SetSockOpt(level int16, optname int16, optval []uint8) error
}

type DatagramSocket interface {
	Socket
	RecvMsg(int) ([]byte, int, string, uint16, error)
	SendMsg([]byte, string, uint16) (int, error)
}

type StreamSocket interface {
	Socket
	Wait(zx.Signals, zx.Time) (zx.Signals, error)
	Accept(flags int16) (StreamSocket, error)
	Listen(backlog int16) error
}

type stub struct{}

type socketWithSocket struct {
	socket zx.Socket
}

type socket struct {
	stub

	client net.ControlInterface
	socketWithSocket

	dgram bool
}

func bind(client net.BaseSocket, addr []byte) error {
	result, err := client.Bind(addr)
	if err != nil {
		return err
	}
	switch result.Which() {
	case net.BaseSocketBindResultErr:
		return syscall.Errno(result.Err)
	case net.BaseSocketBindResultResponse:
		return nil
	default:
		panic("unreachable")
	}
}

func connect(client net.BaseSocket, addr []byte) error {
	result, err := client.Connect(addr)
	if err != nil {
		return err
	}
	switch result.Which() {
	case net.BaseSocketConnectResultErr:
		return syscall.Errno(result.Err)
	case net.BaseSocketConnectResultResponse:
		return nil
	default:
		panic("unreachable")
	}
}

func getpeername(client net.BaseSocket) (mxnet.Addr, uint16, error) {
	result, err := client.GetPeerName()
	if err != nil {
		return "", 0, err
	}
	switch result.Which() {
	case net.BaseSocketGetPeerNameResultErr:
		return "", 0, syscall.Errno(result.Err)
	case net.BaseSocketGetPeerNameResultResponse:
		return mxnet.DecodeSockaddr(result.Response.Addr)
	default:
		panic("unreachable")
	}
}

func getsockname(client net.BaseSocket) (mxnet.Addr, uint16, error) {
	result, err := client.GetSockName()
	if err != nil {
		return "", 0, err
	}
	switch result.Which() {
	case net.BaseSocketGetSockNameResultErr:
		return "", 0, syscall.Errno(result.Err)
	case net.BaseSocketGetSockNameResultResponse:
		return mxnet.DecodeSockaddr(result.Response.Addr)
	default:
		panic("unreachable")
	}
}

func setsockopt(client net.BaseSocket, level int16, optname int16, optval []uint8) error {
	result, err := client.SetSockOpt(level, optname, optval)
	if err != nil {
		return err
	}
	switch result.Which() {
	case net.BaseSocketSetSockOptResultErr:
		return syscall.Errno(result.Err)
	case net.BaseSocketSetSockOptResultResponse:
		return nil
	default:
		panic("unreachable")
	}
}

type datagramSocket struct {
	stub

	client net.DatagramSocketInterface
	event  zx.Handle
}

func (s *datagramSocket) Bind(addr []byte) error {
	return bind(&s.client, addr)
}

func (s *datagramSocket) Connect(addr []byte) error {
	return connect(&s.client, addr)
}

func (s *datagramSocket) Close() error {
	if code, err := s.client.Close(); err != nil {
		return err
	} else if code != 0 {
		return syscall.Errno(code)
	}

	if err := s.client.Channel.Close(); err != nil {
		return err
	}

	return s.event.Close()
}

func (s *datagramSocket) GetPeerName() (mxnet.Addr, uint16, error) {
	return getpeername(&s.client)
}

func (s *datagramSocket) GetSockName() (mxnet.Addr, uint16, error) {
	return getsockname(&s.client)
}

func (s *datagramSocket) SetSockOpt(level int16, optname int16, optval []uint8) error {
	return setsockopt(&s.client, level, optname, optval)
}

func (s *datagramSocket) Handles() []zx.Handle {
	return []zx.Handle{*s.client.Handle(), s.event}
}

func (s *datagramSocket) recvMsg(addrLen, dataLen uint32) (addr, data []byte, err error) {
	for {
		result, err := s.client.RecvMsg(addrLen, dataLen, 0, 0)
		if err != nil {
			return nil, nil, err
		}
		switch result.Which() {
		case net.DatagramSocketRecvMsgResultErr:
			if err := syscall.Errno(result.Err); err != syscall.EAGAIN {
				return nil, nil, err
			}

			obs, err := zxwait.Wait(s.event, mxnet.SignalIncoming|mxnet.SignalShutdownRead|zx.SignalEpairPeerClosed, zx.TimensecInfinite)
			if err != nil {
				return nil, nil, err
			}
			if obs&mxnet.SignalIncoming != 0 {
				continue
			}
			if obs&(mxnet.SignalShutdownRead|zx.SignalEpairPeerClosed) != 0 {
				return nil, nil, &zx.Error{Status: zx.ErrPeerClosed, Text: "zxsocket.DatagramSocket.SendMsg"}
			}
			panic("unreachable")

		case net.DatagramSocketRecvMsgResultResponse:
			return result.Response.Addr, result.Response.Data, nil
		default:
			panic("unreachable")
		}
	}
}

func (s *datagramSocket) RecvMsg(maxLen int) ([]byte, int, string, uint16, error) {
	addrBuf, data, err := s.recvMsg(uint32(mxnet.SockaddrLen), uint32(maxLen))
	if err != nil {
		return nil, 0, "", 0, err
	}
	addr, port, err := mxnet.DecodeSockaddr(addrBuf)
	if err != nil {
		return nil, 0, "", 0, err
	}
	return data, 0, string(addr), port, nil
}

func (s *datagramSocket) Read(data []byte) (int, error) {
	b, _, err := s.recvMsg(0, uint32(len(data)))
	return copy(data, b), err
}

func (s *datagramSocket) sendMsg(addr, data []byte) (int, error) {
	result, err := s.client.SendMsg(addr, data, nil, 0)
	if err != nil {
		return 0, err
	}
	switch result.Which() {
	case net.DatagramSocketSendMsgResultErr:
		return 0, syscall.Errno(result.Err)
	case net.DatagramSocketShutdownResultResponse:
		return int(result.Response.Len), nil
	default:
		panic("unreachable")
	}
}

func (s *datagramSocket) SendMsg(b []byte, addr string, port uint16) (int, error) {
	var addrBuf [mxnet.SockaddrLen]byte
	n, err := mxnet.EncodeSockaddr(addrBuf[:], mxnet.Addr(addr), port, 0)
	if err != nil {
		return 0, err
	}
	return s.sendMsg(addrBuf[:n], b)
}

func (s *datagramSocket) Write(data []byte) (int, error) {
	return s.sendMsg(nil, data)
}

type streamSocket struct {
	stub

	client net.StreamSocketInterface
	socketWithSocket
}

func (s *streamSocket) Close() error {
	if code, err := s.client.Close(); err != nil {
		return err
	} else if code != 0 {
		return syscall.Errno(code)
	}

	if err := s.client.Channel.Close(); err != nil {
		return err
	}

	return s.socket.Close()
}

func (s *streamSocket) Handles() []zx.Handle {
	return []zx.Handle{*s.client.Handle(), *s.socket.Handle()}
}

func (s *streamSocket) Accept(flags int16) (StreamSocket, error) {
	result, err := s.client.Accept(flags)
	if err != nil {
		return nil, err
	}
	switch result.Which() {
	case net.StreamSocketAcceptResultErr:
		return nil, syscall.Errno(result.Err)
	case net.StreamSocketAcceptResultResponse:
		newS, err := NewSocket(&fidlIo.NodeInterface{Channel: result.Response.S.Channel}, result.Response.S.Channel)
		if err != nil {
			return nil, err
		}
		return newS.(StreamSocket), nil
	default:
		panic("unreachable")
	}
}

func (s *streamSocket) Bind(addr []byte) error {
	return bind(&s.client, addr)
}

func (s *streamSocket) Connect(addr []byte) error {
	return connect(&s.client, addr)
}

func (s *streamSocket) GetPeerName() (mxnet.Addr, uint16, error) {
	return getpeername(&s.client)
}

func (s *streamSocket) GetSockName() (mxnet.Addr, uint16, error) {
	return getsockname(&s.client)
}

func (s *streamSocket) SetSockOpt(level int16, optname int16, optval []uint8) error {
	return setsockopt(&s.client, level, optname, optval)
}

func (s *streamSocket) Listen(backlog int16) error {
	result, err := s.client.Listen(backlog)
	if err != nil {
		return err
	}
	switch result.Which() {
	case net.StreamSocketListenResultErr:
		return syscall.Errno(result.Err)
	case net.StreamSocketListenResultResponse:
		return nil
	default:
		panic("unreachable")
	}
}

// TODO(21123): make node a concrete type when NodeInfoSocket is no longer a thing.
func NewSocket(node fidlIo.Node, channel zx.Channel) (Socket, error) {
	info, err := node.Describe()
	if err != nil {
		return nil, err
	}
	switch w := info.Which(); w {
	case fidlIo.NodeInfoService, fidlIo.NodeInfoFile, fidlIo.NodeInfoDirectory, fidlIo.NodeInfoPipe, fidlIo.NodeInfoVmofile, fidlIo.NodeInfoDevice, fidlIo.NodeInfoTty:
		return nil, &zx.Error{Status: zx.ErrInternal, Text: "zxsocket.NewSocket"}
	case fidlIo.NodeInfoSocket:
		var infoSocket zx.InfoSocket
		if err := info.Socket.Socket.Handle().GetInfo(zx.ObjectInfoSocket, unsafe.Pointer(&infoSocket), uint(unsafe.Sizeof(infoSocket))); err != nil {
			return nil, err
		}
		return &socket{
			client:           net.ControlInterface{Channel: channel},
			socketWithSocket: socketWithSocket{socket: info.Socket.Socket},
			dgram:            infoSocket.Options&zx.SocketDatagram != 0,
		}, nil
	case fidlIo.NodeInfoDatagramSocket:
		return &datagramSocket{
			client: net.DatagramSocketInterface{Channel: channel},
			event:  info.DatagramSocket.Event,
		}, nil
	case fidlIo.NodeInfoStreamSocket:
		return &streamSocket{
			client:           net.StreamSocketInterface{Channel: channel},
			socketWithSocket: socketWithSocket{socket: info.StreamSocket.Socket},
		}, nil
	default:
		panic("unknown node info tag " + strconv.FormatInt(int64(w), 10))
	}
}

func (s *socketWithSocket) Wait(signals zx.Signals, timeout zx.Time) (zx.Signals, error) {
	return zxwait.Wait(*s.socket.Handle(), signals, timeout)
}

func collapseError(code int16, err error) error {
	if err != nil {
		return err
	}
	if code != 0 {
		return syscall.Errno(code)
	}
	return nil
}

func (s *socket) Accept(flags int16) (StreamSocket, error) {
	code, client, err := s.client.Accept(flags)
	if err := collapseError(code, err); err != nil {
		return nil, err
	}
	newS, err := NewSocket(&fidlIo.NodeInterface{Channel: client.Channel}, client.Channel)
	if err != nil {
		return nil, err
	}
	return newS.(StreamSocket), nil
}

func (s *socket) Bind(addr []byte) error {
	return collapseError(s.client.Bind(addr))
}

func (s *socket) Connect(addr []byte) error {
	return collapseError(s.client.Connect(addr))
}

func (s *socket) Listen(backlog int16) error {
	return collapseError(s.client.Listen(backlog))
}

func decodeAddr(code int16, b []byte, err error) (mxnet.Addr, uint16, error) {
	if err := collapseError(code, err); err != nil {
		return "", 0, err
	}
	return mxnet.DecodeSockaddr(b)
}

func (s *socket) GetPeerName() (mxnet.Addr, uint16, error) {
	return decodeAddr(s.client.GetPeerName())
}

func (s *socket) GetSockName() (mxnet.Addr, uint16, error) {
	return decodeAddr(s.client.GetSockName())
}

func (s *socket) SetSockOpt(level int16, optname int16, optval []uint8) error {
	return collapseError(s.client.SetSockOpt(level, optname, optval))
}

// Handles returns the underlying handles for this Socket.
func (s *socket) Handles() []zx.Handle {
	return []zx.Handle{*s.client.Handle(), *s.socket.Handle()}
}

// Clone makes a clone of the object.
func (*stub) Clone() (fdio.FDIO, error) {
	return nil, &zx.Error{Status: zx.ErrNotSupported, Text: "zxsocket.Socket.Clone"}
}

// Close closes the object.
func (s *socket) Close() error {
	status, err := s.client.Close()
	if err != nil {
		return err
	}
	if status := zx.Status(status); status != zx.ErrOk {
		return &zx.Error{
			Status: status,
			Text:   "zxsocket.Socket.Close",
		}
	}

	if err := s.client.Channel.Close(); err != nil {
		return err
	}

	return s.socket.Close()
}

// Sync implements fdio.FDIO for Socket.
func (*stub) Sync() error {
	return &zx.Error{Status: zx.ErrNotSupported, Text: "zxsocket.Socket"}
}

// GetAttr implements fdio.FDIO for Socket.
func (*stub) GetAttr() (fidlIo.NodeAttributes, error) {
	return fidlIo.NodeAttributes{}, &zx.Error{Status: zx.ErrNotSupported, Text: "zxsocket.Socket"}
}

// SetAttr implements fdio.FDIO for Socket.
func (*stub) SetAttr(flags uint32, attr fidlIo.NodeAttributes) error {
	return &zx.Error{Status: zx.ErrNotSupported, Text: "zxsocket.Socket"}
}

// Read implements fdio.FDIO for Socket.
func (s *socket) Read(data []byte) (n int, err error) {
	if s.dgram {
		b, _, _, _, err := s.RecvMsg(len(data))
		n = copy(data, b)
		return n, err
	}
	return s.socketWithSocket.Read(data)
}

func (s *socketWithSocket) Read(data []byte) (int, error) {
	for {
		n, err := s.socket.Read(data, 0)
		if err != nil {
			if err, ok := err.(*zx.Error); ok {
				switch err.Status {
				case zx.ErrPeerClosed:
					return 0, io.EOF
				case zx.ErrShouldWait:
					obs, err := s.Wait(zx.SignalSocketReadable|zx.SignalSocketPeerClosed, zx.TimensecInfinite)
					if err != nil {
						if err, ok := err.(*zx.Error); ok {
							switch err.Status {
							case zx.ErrBadHandle, zx.ErrCanceled:
								return 0, io.EOF
							}
						}
						return 0, err
					}
					switch {
					case obs&zx.SignalSocketReadable != 0:
						continue
					case obs&zx.SignalSocketPeerClosed != 0:
						return 0, io.EOF
					}
				}
			}
			return 0, err
		}
		return n, nil
	}
}

// ReadAt implements fdio.FDIO for Socket.
func (*stub) ReadAt(data []byte, off int64) (int, error) {
	return 0, &zx.Error{Status: zx.ErrNotSupported, Text: "zxsocket.Socket"}
}

// Write implements fdio.FDIO for Socket.
func (s *socket) Write(data []byte) (int, error) {
	if s.dgram {
		n, err := s.SendMsg(data, "", 0)
		return n, err
	}
	return s.socketWithSocket.Write(data)
}

func (s *socketWithSocket) Write(data []byte) (int, error) {
	var total int
	for {
		n, err := s.socket.Write(data, 0)
		total += n
		if err != nil {
			if err, ok := err.(*zx.Error); ok {
				switch err.Status {
				case zx.ErrShouldWait:
					obs, err := s.Wait(zx.SignalSocketWritable|zx.SignalSocketPeerClosed|zx.SignalSocketWriteDisabled, zx.TimensecInfinite)
					if err != nil {
						return total, err
					}
					if obs&zx.SignalSocketPeerClosed != 0 || obs&zx.SignalSocketWriteDisabled != 0 {
						return total, &zx.Error{Status: zx.ErrPeerClosed, Text: "zxsocket.Socket.Write"}
					}
					if obs&zx.SignalSocketWritable != 0 {
						data = data[n:]
						continue
					}
					// This case should be impossible:
					return total, &zx.Error{Status: zx.ErrInternal, Text: "zxsocket.Socket.Write(impossible state)"}
				}
			}
			return total, err
		}
		return total, nil
	}
}

// WriteAt implements fdio.FDIO for Socket.
func (*stub) WriteAt(data []byte, off int64) (int, error) {
	return 0, &zx.Error{Status: zx.ErrNotSupported, Text: "zxsocket.Socket"}
}

// Seek implements fdio.FDIO for Socket.
func (*stub) Seek(offset int64, whence int) (int64, error) {
	return 0, &zx.Error{Status: zx.ErrNotSupported, Text: "zxsocket.Socket"}
}

// Truncate implements fdio.FDIO for Socket.
func (*stub) Truncate(length uint64) error {
	return &zx.Error{Status: zx.ErrNotSupported, Text: "zxsocket.Socket"}
}

// Open implements fdio.FDIO for Socket.
func (*stub) Open(path string, flags uint32, mode uint32) (fdio.FDIO, error) {
	return nil, &zx.Error{Status: zx.ErrNotSupported, Text: "zxsocket.Socket"}
}

// Link implements fdio.FDIO for Socket.
func (*stub) Link(oldpath, newpath string) error {
	return &zx.Error{Status: zx.ErrNotSupported, Text: "zxsocket.Socket"}
}

// Rename implements fdio.FDIO for Socket.
func (*stub) Rename(oldpath, newpath string) error {
	return &zx.Error{Status: zx.ErrNotSupported, Text: "zxsocket.Socket"}
}

// Unlink implements fdio.FDIO for Socket.
func (*stub) Unlink(path string) error {
	return &zx.Error{Status: zx.ErrNotSupported, Text: "zxsocket.Socket"}
}

// ReadDirents implements fdio.FDIO for Socket.
func (*stub) ReadDirents(max uint64) ([]byte, error) {
	return nil, &zx.Error{Status: zx.ErrNotSupported, Text: "zxsocket.Socket"}
}

// Rewind implements fdio.FDIO for Socket.
func (*stub) Rewind() error {
	return &zx.Error{Status: zx.ErrNotSupported, Text: "zxsocket.Socket"}
}

func (s *socket) RecvMsg(maxLen int) (b []byte, flags int, addr string, port uint16, err error) {
	mlen := maxLen + mxnet.SockmsgHdrLen
	msgdata := make([]byte, mlen)
	n, err := s.recvMsg(msgdata)
	if err != nil {
		return nil, 0, "", 0, err
	}
	msgdata = msgdata[:n]
	addrstr, port, flags, err := mxnet.DecodeSockmsgHdr(msgdata)
	if err != nil {
		return nil, 0, "", 0, err
	}
	return msgdata[mxnet.SockmsgHdrLen:], flags, string(addrstr), port, nil
}

func (s *socket) recvMsg(data []byte) (int, error) {
	for {
		n, err := s.socket.Read(data, 0)
		if err != nil {
			if err, ok := err.(*zx.Error); ok {
				switch err.Status {
				case zx.ErrShouldWait:
					if n != 0 {
						return n, &zx.Error{Status: zx.ErrInternal, Text: "zsocket.Socket.recvMsg(datagram short-read)"}
					}
					obs, err := s.Wait(zx.SignalSocketReadable|zx.SignalSocketPeerClosed|zx.SignalSocketPeerWriteDisabled, zx.TimensecInfinite)
					if err != nil {
						return n, err
					}
					if obs&zx.SignalSocketReadable != 0 {
						continue
					}
					if obs&zx.SignalSocketPeerClosed != 0 || obs&zx.SignalSocketPeerWriteDisabled != 0 {
						return n, &zx.Error{Status: zx.ErrPeerClosed, Text: "zxsocket.Socket.recvMsg"}
					}
					return n, &zx.Error{Status: zx.ErrInternal, Text: "zxsocket.Socket.recvMsg(impossible state))"}
				}
			}
			return n, err
		}
		return n, nil
	}
}

func (s *socket) SendMsg(b []byte, addr string, port uint16) (int, error) {
	data := make([]byte, len(b)+mxnet.SockmsgHdrLen)
	err := mxnet.EncodeSockmsgHdr(data, mxnet.Addr(addr), port, 0)
	if err != nil {
		return 0, err
	}
	copy(data[mxnet.SockmsgHdrLen:], b)

	for {
		n, err := s.socket.Write(data, 0)
		if err != nil {
			if err, ok := err.(*zx.Error); ok {
				switch err.Status {
				case zx.ErrShouldWait:
					if n != 0 {
						return n, &zx.Error{Status: zx.ErrInternal, Text: "zxsocket.Socket.SendMsg(datagram short-write)"}
					}

					obs, err := s.Wait(zx.SignalSocketWritable|zx.SignalSocketPeerClosed|zx.SignalSocketWriteDisabled, zx.TimensecInfinite)
					if err != nil {
						return 0, err
					}
					if obs&zx.SignalSocketWritable != 0 {
						continue
					}
					if obs&zx.SignalSocketPeerClosed != 0 || obs&zx.SignalSocketWriteDisabled != 0 {
						return 0, &zx.Error{Status: zx.ErrPeerClosed, Text: "zxsocket.Socket.SendMsg"}
					}
					return 0, &zx.Error{Status: zx.ErrInternal, Text: "zxsocket.Socket.SendMsg(impossible state)"}
				}
			}
			if n != 0 {
				return n, &zx.Error{Status: zx.ErrInternal, Text: "zxsocket.Socket.SendMsg(datagram short-write)"}
			}
			return 0, err
		}
		return len(b), nil
	}
}
