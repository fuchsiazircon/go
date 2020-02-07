package fidl

import (
	"sync"
	"syscall/zx"
	"syscall/zx/zxwait"
	"encoding/binary"
)

type ChannelDispatcherOption interface {
	restrictedChannelDispatcherOption()
}

type ChannelDispatcherDeadlineOption struct {
	Deadline zx.Time
}
type ChannelDispatcherWriteEtcFlagsOption struct {
	Flags uint32
}
type ChannelDispatcherReadEtcFlagsOption struct {
	Flags uint32
}
type ChannelDispatcherWaitAsyncFlagsOption struct {
	Flags uint32
}

func (ChannelDispatcherDeadlineOption) restrictedChannelDispatcherOption() {}
func (ChannelDispatcherWriteEtcFlagsOption) restrictedChannelDispatcherOption() {}
func (ChannelDispatcherReadEtcFlagsOption) restrictedChannelDispatcherOption() {}
func (ChannelDispatcherWaitAsyncFlagsOption) restrictedChannelDispatcherOption() {}

type ChannelDispatcher struct {
	channel zx.Channel
	mu sync.Mutex

	lastTxid uint32
}

type processedOptions struct {
	deadline zx.Time
	writeEtcFlags uint32
	readEtcFlags uint32
	waitAsyncFlags uint32
}

func (d *ChannelDispatcher) processOptions(options ...ChannelDispatcherOption) processedOptions {
	result := processedOptions{
		zx.TimensecInfinite,
		0,
		0,
		0
	}
	for _, option := range options {
		switch o := option.(type) {
		case ChannelDispatcherDeadlineOption:
			processedOptions.deadline = o.Deadline
		case ChannelDispatcherWriteEtcFlagsOption:
			processedOptions.writeEtcFlags = o.Flags
		case ChannelDispatcherReadEtcFlagsOption:
			processedOptions.readEtcFlags = o.Flags
		case ChannelDispatcherCallFlagsOption:
			processedOptions.callFlags = o.Flags
		}
	}
}

func (d *ChannelDispatcher) nextTxid() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.lastTxid++
	return d.lastTxid
}

func (d *ChannelDispatcher) Call(inBytes []byte, inHandleDispositions []zx.HandleDisposition, outBytes []byte, outHandleInfos []zx.HandleInfo, options ...ChannelDispatcherOption) error {
	processedOptions := processedOptions(options...)
	txid := d.nextTxid()

	if err := withRetry(func() error {
	 d.writeMessage(txid, inBytes, inHandleDispositions, processedOptions.writeEtcFlags)
	}, zx.SignalChannelWritable, zx.SignalChannelPeerClosed); err != nil {
		return err
	}

}


func (d *ChannelDispatcher) writeMessage(txid uint32, inBytes []byte, inHandleDispositions []zx.HandleDisposition, readOptions uint32) error {
	binary.LittleEndian.PutUint32(inBytes, txid)
	return p.Channel.WriteEtc(inBytes, inHandleDispositions, readOptions)
}
