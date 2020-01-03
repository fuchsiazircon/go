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
)

var _ Socket = (*DatagramSocket)(nil)
var _ Socket = (*StreamSocket)(nil)

type Socket interface {
	fdio.FDIO
	Bind([]byte) error
	Connect([]byte) error
	GetPeerName() (mxnet.Addr, uint16, error)
	GetSockName() (mxnet.Addr, uint16, error)
	SetSockOpt(level int16, optname int16, optval []uint8) error
}

type stub struct{}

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

type DatagramSocket struct {
	stub

	client net.DatagramSocketInterface
	event  zx.Handle
}

func (s *DatagramSocket) Bind(addr []byte) error {
	return bind(&s.client, addr)
}

func (s *DatagramSocket) Connect(addr []byte) error {
	return connect(&s.client, addr)
}

func (s *DatagramSocket) Close() error {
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

func (s *DatagramSocket) GetPeerName() (mxnet.Addr, uint16, error) {
	return getpeername(&s.client)
}

func (s *DatagramSocket) GetSockName() (mxnet.Addr, uint16, error) {
	return getsockname(&s.client)
}

func (s *DatagramSocket) SetSockOpt(level int16, optname int16, optval []uint8) error {
	return setsockopt(&s.client, level, optname, optval)
}

func (s *DatagramSocket) Handles() []zx.Handle {
	return []zx.Handle{*s.client.Handle(), s.event}
}

func (s *DatagramSocket) recvMsg(addrLen, dataLen uint32) (addr, data []byte, err error) {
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

func (s *DatagramSocket) RecvMsg(maxLen int) ([]byte, int, string, uint16, error) {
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

func (s *DatagramSocket) Read(data []byte) (int, error) {
	b, _, err := s.recvMsg(0, uint32(len(data)))
	return copy(data, b), err
}

func (s *DatagramSocket) sendMsg(addr, data []byte) (int, error) {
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

func (s *DatagramSocket) SendMsg(b []byte, addr string, port uint16) (int, error) {
	var addrBuf [mxnet.SockaddrLen]byte
	n, err := mxnet.EncodeSockaddr(addrBuf[:], mxnet.Addr(addr), port, 0)
	if err != nil {
		return 0, err
	}
	return s.sendMsg(addrBuf[:n], b)
}

func (s *DatagramSocket) Write(data []byte) (int, error) {
	return s.sendMsg(nil, data)
}

type StreamSocket struct {
	stub

	client net.StreamSocketInterface
	socket zx.Socket
}

func (s *StreamSocket) Close() error {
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

func (s *StreamSocket) Handles() []zx.Handle {
	return []zx.Handle{*s.client.Handle(), *s.socket.Handle()}
}

func (s *StreamSocket) Accept(flags int16) (*StreamSocket, error) {
	result, err := s.client.Accept(flags)
	if err != nil {
		return nil, err
	}
	switch result.Which() {
	case net.StreamSocketAcceptResultErr:
		return nil, syscall.Errno(result.Err)
	case net.StreamSocketAcceptResultResponse:
		newS, err := NewSocket(net.BaseSocketInterface{Channel: result.Response.S.Channel})
		if err != nil {
			return nil, err
		}
		return newS.(*StreamSocket), nil
	default:
		panic("unreachable")
	}
}

func (s *StreamSocket) Bind(addr []byte) error {
	return bind(&s.client, addr)
}

func (s *StreamSocket) Connect(addr []byte) error {
	return connect(&s.client, addr)
}

func (s *StreamSocket) GetPeerName() (mxnet.Addr, uint16, error) {
	return getpeername(&s.client)
}

func (s *StreamSocket) GetSockName() (mxnet.Addr, uint16, error) {
	return getsockname(&s.client)
}

func (s *StreamSocket) SetSockOpt(level int16, optname int16, optval []uint8) error {
	return setsockopt(&s.client, level, optname, optval)
}

func (s *StreamSocket) Listen(backlog int16) error {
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

func NewSocket(base net.BaseSocketInterface) (Socket, error) {
	info, err := base.Describe()
	if err != nil {
		return nil, err
	}
	switch w := info.Which(); w {
	case fidlIo.NodeInfoService, fidlIo.NodeInfoFile, fidlIo.NodeInfoDirectory, fidlIo.NodeInfoPipe, fidlIo.NodeInfoVmofile, fidlIo.NodeInfoDevice, fidlIo.NodeInfoTty:
		return nil, &zx.Error{Status: zx.ErrInternal, Text: "zxsocket.NewSocket"}
	case fidlIo.NodeInfoDatagramSocket:
		return &DatagramSocket{
			client: net.DatagramSocketInterface{Channel: base.Channel},
			event:  info.DatagramSocket.Event,
		}, nil
	case fidlIo.NodeInfoStreamSocket:
		return &StreamSocket{
			client: net.StreamSocketInterface{Channel: base.Channel},
			socket: info.StreamSocket.Socket,
		}, nil
	default:
		panic("unknown node info tag " + strconv.FormatInt(int64(w), 10))
	}
}

func (s *StreamSocket) Wait(signals zx.Signals, timeout zx.Time) (zx.Signals, error) {
	return zxwait.Wait(*s.socket.Handle(), signals, timeout)
}

// Clone makes a clone of the object.
func (*stub) Clone() (fdio.FDIO, error) {
	return nil, &zx.Error{Status: zx.ErrNotSupported, Text: "zxsocket.Socket.Clone"}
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

func (s *StreamSocket) Read(data []byte) (int, error) {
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

func (s *StreamSocket) Write(data []byte) (int, error) {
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
