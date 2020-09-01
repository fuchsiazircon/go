// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package fidl

// Enum is implemented by any value that is a FIDL enum.
type Enum interface {
	// IsUnknown indicates whether this enum value is unknown, i.e. wether is
	// falls outside of known FIDL enum members. While strict FIDL enums
	// provide the guarantee
	IsUnknown() bool
}
