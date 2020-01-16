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
	"syscall/zx/posix/socket"
	"syscall/zx/zxwait"
)

// These constants mirror those defined in fdio/private-socket.h.
const (
	SignalIncoming      = zx.SignalUser0
	SignalOutgoing      = zx.SignalUser1
	SignalConnected     = zx.SignalUser3
	SignalShutdownRead  = zx.SignalUser4
	SignalShutdownWrite = zx.SignalUser5
)

var _ Socket = (*DatagramSocket)(nil)
var _ Socket = (*StreamSocket)(nil)

// Socket is the common subset of datagram and stream sockets.
type Socket interface {
	fdio.FDIO
	Bind([]byte) error
	Connect([]byte) error
	GetPeerName() (mxnet.Addr, uint16, error)
	GetSockName() (mxnet.Addr, uint16, error)
	SetSockOpt(level int16, optname int16, optval []uint8) error
}

// NewSocket creates a new Socket.
func NewSocket(base socket.BaseSocketInterface) (Socket, error) {
	info, err := base.Describe()
	if err != nil {
		return nil, err
	}
	switch w := info.Which(); w {
	case fidlIo.NodeInfoService, fidlIo.NodeInfoFile, fidlIo.NodeInfoDirectory, fidlIo.NodeInfoPipe, fidlIo.NodeInfoVmofile, fidlIo.NodeInfoDevice, fidlIo.NodeInfoTty:
		return nil, &zx.Error{Status: zx.ErrInternal, Text: "zxsocket.NewSocket"}
	case fidlIo.NodeInfoDatagramSocket:
		return &DatagramSocket{
			client: socket.DatagramSocketInterface{Channel: base.Channel},
			event:  info.DatagramSocket.Event,
		}, nil
	case fidlIo.NodeInfoStreamSocket:
		return &StreamSocket{
			client: socket.StreamSocketInterface{Channel: base.Channel},
			socket: info.StreamSocket.Socket,
		}, nil
	default:
		panic("unknown node info tag " + strconv.FormatInt(int64(w), 10))
	}
}

type stub struct{}

func (*stub) Clone() (fdio.FDIO, error) {
	return nil, &zx.Error{Status: zx.ErrNotSupported, Text: "zxsocket.Socket.Clone"}
}

func (*stub) Sync() error {
	return &zx.Error{Status: zx.ErrNotSupported, Text: "zxsocket.Socket.Sync"}
}

func (*stub) GetAttr() (fidlIo.NodeAttributes, error) {
	return fidlIo.NodeAttributes{}, &zx.Error{Status: zx.ErrNotSupported, Text: "zxsocket.Socket.GetAttr"}
}

func (*stub) SetAttr(uint32, fidlIo.NodeAttributes) error {
	return &zx.Error{Status: zx.ErrNotSupported, Text: "zxsocket.Socket.SetAttr"}
}

func (*stub) ReadAt([]byte, int64) (int, error) {
	return 0, &zx.Error{Status: zx.ErrNotSupported, Text: "zxsocket.Socket.ReadAt"}
}

func (*stub) WriteAt([]byte, int64) (int, error) {
	return 0, &zx.Error{Status: zx.ErrNotSupported, Text: "zxsocket.Socket.WriteAt"}
}

func (*stub) Seek(int64, int) (int64, error) {
	return 0, &zx.Error{Status: zx.ErrNotSupported, Text: "zxsocket.Socket.Seek"}
}

func (*stub) Truncate(uint64) error {
	return &zx.Error{Status: zx.ErrNotSupported, Text: "zxsocket.Socket.Truncate"}
}

func (*stub) Open(string, uint32, uint32) (fdio.FDIO, error) {
	return nil, &zx.Error{Status: zx.ErrNotSupported, Text: "zxsocket.Socket.Open"}
}

func (*stub) Link(string, string) error {
	return &zx.Error{Status: zx.ErrNotSupported, Text: "zxsocket.Socket.Link"}
}

func (*stub) Rename(string, string) error {
	return &zx.Error{Status: zx.ErrNotSupported, Text: "zxsocket.Socket.Rename"}
}

func (*stub) Unlink(string) error {
	return &zx.Error{Status: zx.ErrNotSupported, Text: "zxsocket.Socket.Unlink"}
}

func (*stub) ReadDirents(uint64) ([]byte, error) {
	return nil, &zx.Error{Status: zx.ErrNotSupported, Text: "zxsocket.Socket.ReadDirents"}
}

func (*stub) Rewind() error {
	return &zx.Error{Status: zx.ErrNotSupported, Text: "zxsocket.Socket.Rewind"}
}

func processBindResult(result socket.BaseSocketBindResult, err error) error {
	if err != nil {
		return err
	}
	switch result.Which() {
	case socket.BaseSocketBindResultErr:
		return syscall.Errno(result.Err)
	case socket.BaseSocketBindResultResponse:
		return nil
	default:
		panic("unreachable")
	}
}

func processConnectResult(result socket.BaseSocketConnectResult, err error) error {
	if err != nil {
		return err
	}
	switch result.Which() {
	case socket.BaseSocketConnectResultErr:
		return syscall.Errno(result.Err)
	case socket.BaseSocketConnectResultResponse:
		return nil
	default:
		panic("unreachable")
	}
}

func processGetPeerNameResult(result socket.BaseSocketGetPeerNameResult, err error) (mxnet.Addr, uint16, error) {
	if err != nil {
		return "", 0, err
	}
	switch result.Which() {
	case socket.BaseSocketGetPeerNameResultErr:
		return "", 0, syscall.Errno(result.Err)
	case socket.BaseSocketGetPeerNameResultResponse:
		return mxnet.DecodeSockaddr(result.Response.Addr)
	default:
		panic("unreachable")
	}
}

func processGetSockNameResult(result socket.BaseSocketGetSockNameResult, err error) (mxnet.Addr, uint16, error) {
	if err != nil {
		return "", 0, err
	}
	switch result.Which() {
	case socket.BaseSocketGetSockNameResultErr:
		return "", 0, syscall.Errno(result.Err)
	case socket.BaseSocketGetSockNameResultResponse:
		return mxnet.DecodeSockaddr(result.Response.Addr)
	default:
		panic("unreachable")
	}
}

func processSetSockOptResult(result socket.BaseSocketSetSockOptResult, err error) error {
	if err != nil {
		return err
	}
	switch result.Which() {
	case socket.BaseSocketSetSockOptResultErr:
		return syscall.Errno(result.Err)
	case socket.BaseSocketSetSockOptResultResponse:
		return nil
	default:
		panic("unreachable")
	}
}

type closeError struct {
	fidlErr    error
	channelErr error
	handleErr  error
}

func newCloseError(fidl, channel, handle error) error {
	if fidl == nil && channel == nil && handle == nil {
		return nil
	}
	return &closeError{
		fidlErr:    fidl,
		channelErr: channel,
		handleErr:  handle,
	}
}

func (err *closeError) Error() string {
	var errStr string
	if e := err.fidlErr; e != nil {
		errStr += "fidlErr=" + e.Error()
	}
	if e := err.channelErr; e != nil {
		errStr += "channelErr=" + e.Error()
	}
	if e := err.handleErr; e != nil {
		errStr += "handleErr=" + e.Error()
	}
	return errStr
}

func processCloseResult(status int32, err error) error {
	if err != nil {
		return err
	}
	if status := zx.Status(status); status != zx.ErrOk {
		return &zx.Error{Status: status, Text: "zxsocket.Socket.Close"}
	}
	return nil
}

// DatagramSocket is a datagram socket.
type DatagramSocket struct {
	stub

	client socket.DatagramSocketInterface
	event  zx.Handle
}

// Bind implements Socket.
func (s *DatagramSocket) Bind(addr []byte) error {
	return processBindResult(s.client.Bind(addr))
}

// Connect implements Socket.
func (s *DatagramSocket) Connect(addr []byte) error {
	return processConnectResult(s.client.Connect(addr))
}

// GetPeerName implements Socket.
func (s *DatagramSocket) GetPeerName() (mxnet.Addr, uint16, error) {
	return processGetPeerNameResult(s.client.GetPeerName())
}

// GetSockName implements Socket.
func (s *DatagramSocket) GetSockName() (mxnet.Addr, uint16, error) {
	return processGetSockNameResult(s.client.GetSockName())
}

// SetSockOpt implements Socket.
func (s *DatagramSocket) SetSockOpt(level int16, optname int16, optval []uint8) error {
	return processSetSockOptResult(s.client.SetSockOpt(level, optname, optval))
}

func (s *DatagramSocket) recvMsg(addrLen, dataLen uint32) (addr, data []byte, err error) {
	for {
		result, err := s.client.RecvMsg(addrLen, dataLen, 0, 0)
		if err != nil {
			return nil, nil, err
		}
		switch result.Which() {
		case socket.DatagramSocketRecvMsgResultErr:
			if err := syscall.Errno(result.Err); err != syscall.EAGAIN {
				return nil, nil, err
			}

			obs, err := zxwait.Wait(s.event, SignalIncoming|SignalShutdownRead|zx.SignalEpairPeerClosed, zx.TimensecInfinite)
			if err != nil {
				return nil, nil, err
			}
			if obs&SignalIncoming != 0 {
				continue
			}
			if obs&(SignalShutdownRead|zx.SignalEpairPeerClosed) != 0 {
				return nil, nil, &zx.Error{Status: zx.ErrPeerClosed, Text: "zxsocket.DatagramSocket.RendMsg"}
			}
			panic("unreachable")

		case socket.DatagramSocketRecvMsgResultResponse:
			return result.Response.Addr, result.Response.Data, nil
		default:
			panic("unreachable")
		}
	}
}

// RecvMsg implements roughly the recvmsg "system call". Its signature resembles
// that of syscall.Revcvmsg on other platforms.
func (s *DatagramSocket) RecvMsg(maxLen int) (b []byte, flags int, address string, port uint16, err error) {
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

func (s *DatagramSocket) sendMsg(addr, data []byte) (int, error) {
	result, err := s.client.SendMsg(addr, [][]byte{data}, nil, 0)
	if err != nil {
		return 0, err
	}
	switch result.Which() {
	case socket.DatagramSocketSendMsgResultErr:
		return 0, syscall.Errno(result.Err)
	case socket.DatagramSocketShutdownResultResponse:
		return int(result.Response.Len), nil
	default:
		panic("unreachable")
	}
}

// SendMsg implements roughly the sendmsg "system call". Its signature resembles
// that of syscall.Sendmsg on other platforms.
func (s *DatagramSocket) SendMsg(b []byte, addr string, port uint16) (int, error) {
	var addrBuf [mxnet.SockaddrLen]byte
	n, err := mxnet.EncodeSockaddr(addrBuf[:], mxnet.Addr(addr), port, 0)
	if err != nil {
		return 0, err
	}
	return s.sendMsg(addrBuf[:n], b)
}

// Close implements fdio.FDIO.
func (s *DatagramSocket) Close() error {
	return newCloseError(processCloseResult(s.client.Close()), s.client.Channel.Close(), s.event.Close())
}

// Handles implements fdio.FDIO.
func (s *DatagramSocket) Handles() []zx.Handle {
	return []zx.Handle{*s.client.Handle(), s.event}
}

// Read implements fdio.FDIO.
func (s *DatagramSocket) Read(data []byte) (int, error) {
	_, b, err := s.recvMsg(0, uint32(len(data)))
	return copy(data, b), err
}

// Write implements fdio.FDIO.
func (s *DatagramSocket) Write(data []byte) (int, error) {
	return s.sendMsg(nil, data)
}

// StreamSocket is a stream socket.
type StreamSocket struct {
	stub

	client socket.StreamSocketInterface
	socket zx.Socket
}

// Bind implements Socket.
func (s *StreamSocket) Bind(addr []byte) error {
	return processBindResult(s.client.Bind(addr))
}

// Connect implements Socket.
func (s *StreamSocket) Connect(addr []byte) error {
	return processConnectResult(s.client.Connect(addr))
}

// GetPeerName implements Socket.
func (s *StreamSocket) GetPeerName() (mxnet.Addr, uint16, error) {
	return processGetPeerNameResult(s.client.GetPeerName())
}

// GetSockName implements Socket.
func (s *StreamSocket) GetSockName() (mxnet.Addr, uint16, error) {
	return processGetSockNameResult(s.client.GetSockName())
}

// SetSockOpt implements Socket.
func (s *StreamSocket) SetSockOpt(level int16, optname int16, optval []uint8) error {
	return processSetSockOptResult(s.client.SetSockOpt(level, optname, optval))
}

// Accept accepts an incoming connection.
func (s *StreamSocket) Accept(flags int16) (*StreamSocket, error) {
	result, err := s.client.Accept(flags)
	if err != nil {
		return nil, err
	}
	switch result.Which() {
	case socket.StreamSocketAcceptResultErr:
		return nil, syscall.Errno(result.Err)
	case socket.StreamSocketAcceptResultResponse:
		newS, err := NewSocket(socket.BaseSocketInterface{Channel: result.Response.S.Channel})
		if err != nil {
			return nil, err
		}
		return newS.(*StreamSocket), nil
	default:
		panic("unreachable")
	}
}

// Listen begins listening for incoming connections.
func (s *StreamSocket) Listen(backlog int16) error {
	result, err := s.client.Listen(backlog)
	if err != nil {
		return err
	}
	switch result.Which() {
	case socket.StreamSocketListenResultErr:
		return syscall.Errno(result.Err)
	case socket.StreamSocketListenResultResponse:
		return nil
	default:
		panic("unreachable")
	}
}

// Wait waits on the receiver's socket handle until any of the provided signals
// are asserted, or until the timeout elapses.
func (s *StreamSocket) Wait(signals zx.Signals, timeout zx.Time) (zx.Signals, error) {
	return zxwait.Wait(*s.socket.Handle(), signals, timeout)
}

// Close implements fdio.FDIO.
func (s *StreamSocket) Close() error {
	return newCloseError(processCloseResult(s.client.Close()), s.client.Channel.Close(), s.socket.Close())
}

// Handles implements fdio.FDIO.
func (s *StreamSocket) Handles() []zx.Handle {
	return []zx.Handle{*s.client.Handle(), *s.socket.Handle()}
}

// Read implements fdio.FDIO.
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

// Write implements fdio.FDIO.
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
