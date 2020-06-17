// Copyright 2017 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package zxsocket

import (
	"io"
	"strconv"
	"strings"
	"syscall"
	"syscall/zx"
	"syscall/zx/fdio"
	"syscall/zx/internal/context"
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
func NewSocket(base *socket.BaseSocketWithCtxInterface) (Socket, error) {
	info, err := base.Describe(context.Background())
	if err != nil {
		return nil, err
	}
	switch w := info.Which(); w {
	case fidlIo.NodeInfoService, fidlIo.NodeInfoFile, fidlIo.NodeInfoDirectory, fidlIo.NodeInfoPipe, fidlIo.NodeInfoVmofile, fidlIo.NodeInfoDevice, fidlIo.NodeInfoTty:
		return nil, &zx.Error{Status: zx.ErrInternal, Text: "zxsocket.NewSocket"}
	case fidlIo.NodeInfoDatagramSocket:
		return &DatagramSocket{
			client: socket.DatagramSocketWithCtxInterface{Channel: base.Channel},
			event:  info.DatagramSocket.Event,
		}, nil
	case fidlIo.NodeInfoStreamSocket:
		return &StreamSocket{
			client: socket.StreamSocketWithCtxInterface{Channel: base.Channel},
			socket: info.StreamSocket.Socket,
		}, nil
	default:
		panic("unknown node info tag " + strconv.FormatInt(int64(w), 10))
	}
}

type stub struct{}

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

func clone(client socket.BaseSocketWithCtx) (Socket, error) {
	req, obj, err := fidlIo.NewNodeWithCtxInterfaceRequest()
	if err != nil {
		return nil, err
	}
	if err := client.Clone(context.Background(), 0, req); err != nil {
		return nil, err
	}
	return NewSocket((*socket.BaseSocketWithCtxInterface)(obj))
}

func bind(client socket.BaseSocketWithCtx, addr []byte) error {
	result, err := client.Bind(context.Background(), addr)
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

func connect(client socket.BaseSocketWithCtx, addr []byte) error {
	result, err := client.Connect(context.Background(), addr)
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

func getPeerName(client socket.BaseSocketWithCtx) (mxnet.Addr, uint16, error) {
	result, err := client.GetPeerName(context.Background())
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

func getSockName(client socket.BaseSocketWithCtx) (mxnet.Addr, uint16, error) {
	result, err := client.GetSockName(context.Background())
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

func setSockOpt(client socket.BaseSocketWithCtx, level int16, optname int16, optval []uint8) error {
	result, err := client.SetSockOpt(context.Background(), level, optname, optval)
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
	fidl            error
	channel, handle struct {
		wait  error
		close error
	}
}

func (err *closeError) Error() string {
	var b strings.Builder
	if err.fidl != nil {
		if b.Len() != 0 {
			b.WriteByte(' ')
		}
		b.WriteString("fidl=")
		b.WriteString(err.fidl.Error())
	}
	if err.channel.wait != nil {
		if b.Len() != 0 {
			b.WriteByte(' ')
		}
		b.WriteString("channel.wait=")
		b.WriteString(err.channel.wait.Error())
	}
	if err.channel.close != nil {
		if b.Len() != 0 {
			b.WriteByte(' ')
		}
		b.WriteString("channel.close=")
		b.WriteString(err.channel.close.Error())
	}
	if err.handle.wait != nil {
		if b.Len() != 0 {
			b.WriteByte(' ')
		}
		b.WriteString("handle.wait=")
		b.WriteString(err.handle.wait.Error())
	}
	if err.handle.close != nil {
		if b.Len() != 0 {
			b.WriteByte(' ')
		}
		b.WriteString("handle.close=")
		b.WriteString(err.handle.close.Error())
	}
	return b.String()
}

func closeSocket(client socket.BaseSocketWithCtx, channel *zx.Channel, handle *zx.Handle, peerClosed zx.Signals) error {
	var err closeError
	err.fidl = func() error {
		status, err := client.Close(context.Background())
		if err != nil {
			return err
		}
		if status := zx.Status(status); status != zx.ErrOk {
			return &zx.Error{Status: status, Text: "zxsocket.Socket.Close"}
		}
		return nil
	}()
	_, err.channel.wait = zxwait.Wait(*channel.Handle(), zx.SignalChannelPeerClosed, zx.TimensecInfinite)
	err.channel.close = channel.Close()
	_, err.handle.wait = zxwait.Wait(*handle, peerClosed, zx.TimensecInfinite)
	err.handle.wait = handle.Close()
	if err.fidl == nil && err.channel.wait == nil && err.channel.close == nil && err.handle.wait == nil && err.handle.close == nil {
		return nil
	}
	return &err
}

// DatagramSocket is a datagram socket.
type DatagramSocket struct {
	stub

	client socket.DatagramSocketWithCtxInterface
	event  zx.Handle
}

// Clone implements Socket.
func (s *DatagramSocket) Clone() (fdio.FDIO, error) {
	return clone(&s.client)
}

// Bind implements Socket.
func (s *DatagramSocket) Bind(addr []byte) error {
	return bind(&s.client, addr)
}

// Connect implements Socket.
func (s *DatagramSocket) Connect(addr []byte) error {
	return connect(&s.client, addr)
}

// GetPeerName implements Socket.
func (s *DatagramSocket) GetPeerName() (mxnet.Addr, uint16, error) {
	return getPeerName(&s.client)
}

// GetSockName implements Socket.
func (s *DatagramSocket) GetSockName() (mxnet.Addr, uint16, error) {
	return getSockName(&s.client)
}

// SetSockOpt implements Socket.
func (s *DatagramSocket) SetSockOpt(level int16, optname int16, optval []uint8) error {
	return setSockOpt(&s.client, level, optname, optval)
}

func (s *DatagramSocket) recvMsg(addrLen, dataLen uint32) (addr, data []byte, err error) {
	for {
		result, err := s.client.RecvMsg(context.Background(), addrLen, dataLen, 0, 0)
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
	result, err := s.client.SendMsg2(context.Background(), addr, data, nil, 0)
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
func (s *DatagramSocket) SendMsg(b []byte, addr string, port int) (int, error) {
	var addrBuf [mxnet.SockaddrLen]byte
	n, err := mxnet.EncodeSockaddr(addrBuf[:], mxnet.Addr(addr), port, 0)
	if err != nil {
		return 0, err
	}
	return s.sendMsg(addrBuf[:n], b)
}

// Close implements fdio.FDIO.
func (s *DatagramSocket) Close() error {
	return closeSocket(&s.client, &s.client.Channel, &s.event, zx.SignalEpairPeerClosed)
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

	client socket.StreamSocketWithCtxInterface
	socket zx.Socket
}

// Clone implements Socket.
func (s *StreamSocket) Clone() (fdio.FDIO, error) {
	return clone(&s.client)
}

// Bind implements Socket.
func (s *StreamSocket) Bind(addr []byte) error {
	return bind(&s.client, addr)
}

// Connect implements Socket.
func (s *StreamSocket) Connect(addr []byte) error {
	return connect(&s.client, addr)
}

// GetPeerName implements Socket.
func (s *StreamSocket) GetPeerName() (mxnet.Addr, uint16, error) {
	return getPeerName(&s.client)
}

// GetSockName implements Socket.
func (s *StreamSocket) GetSockName() (mxnet.Addr, uint16, error) {
	return getSockName(&s.client)
}

// SetSockOpt implements Socket.
func (s *StreamSocket) SetSockOpt(level int16, optname int16, optval []uint8) error {
	return setSockOpt(&s.client, level, optname, optval)
}

// Accept accepts an incoming connection.
func (s *StreamSocket) Accept(flags int16) (*StreamSocket, error) {
	result, err := s.client.Accept(context.Background(), flags)
	if err != nil {
		return nil, err
	}
	switch result.Which() {
	case socket.StreamSocketAcceptResultErr:
		return nil, syscall.Errno(result.Err)
	case socket.StreamSocketAcceptResultResponse:
		newS, err := NewSocket(&socket.BaseSocketWithCtxInterface{Channel: result.Response.S.Channel})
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
	result, err := s.client.Listen(context.Background(), backlog)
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
	return closeSocket(&s.client, &s.client.Channel, s.socket.Handle(), zx.SignalSocketPeerClosed)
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
