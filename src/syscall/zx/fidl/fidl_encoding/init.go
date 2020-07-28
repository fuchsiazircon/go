// Copyright 2020 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package fidl_encoding

import "reflect"

func Init(interfaceRequestRt, proxyRt reflect.Type) {
	interfaceRequestType = interfaceRequestRt
	proxyType = proxyRt
	mMessageHeader = MustCreateMarshaler(MessageHeader{})
}
