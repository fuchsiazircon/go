// Copyright 2020 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package fidl_test

import (
	"fmt"
	"syscall/zx"
)

var handleClose = (*zx.Handle).Close
var handleReplace = (zx.Handle).Replace
var channelClose = (*zx.Channel).Close
var newChannel = zx.NewChannel
var newEvent = zx.NewEvent
var isHandleValid = (*zx.Handle).GetInfoHandleValid

func handleEquals(h1, h2 zx.Handle) error {
	info1, err := h1.GetInfoHandleBasic()
	if err != nil {
		return  err
	}
	info2, err := h2.GetInfoHandleBasic()
	if err != nil {
		return err
	}
	if info1.Type != info2.Type {
		return fmt.Errorf("handle type mismatch: %d vs %d", info1.Type, info2.Type)
	}
	if info1.Rights != info2.Rights {
		return fmt.Errorf("handle rights mismatch: %d vs %d", info1.Rights, info2.Rights)
	}
	return nil
}
