// Copyright 2020 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build !goexperiment.staticlockranking

package runtime

// // lockRankStruct is embedded in mutex, but is empty when staticklockranking is
// disabled (the default)
type lockRankStruct struct {
}

func lockInit(l *mutex, rank lockRank) {
}

func getLockRank(l *mutex) lockRank {
	return 0
}

// The following functions may be called in nosplit context.
// Nosplit is not strictly required for lockWithRank, unlockWithRank
// and lockWithRankMayAcquire, but these nosplit annotations must
// be kept consistent with the equivalent functions in lockrank_on.go.

//go:nosplit
func lockWithRank(l *mutex, rank lockRank) {
	lock2(l)
}

<<<<<<< HEAD   (60967a [fidl][go] Add support for recursive types in go. [1/2])
=======
// This function may be called in nosplit context and thus must be nosplit.
>>>>>>> BRANCH (2ff33f api: promote next to go1.16)
//go:nosplit
func acquireLockRank(rank lockRank) {
}

//go:nosplit
func unlockWithRank(l *mutex) {
	unlock2(l)
}

<<<<<<< HEAD   (60967a [fidl][go] Add support for recursive types in go. [1/2])
=======
// This function may be called in nosplit context and thus must be nosplit.
>>>>>>> BRANCH (2ff33f api: promote next to go1.16)
//go:nosplit
func releaseLockRank(rank lockRank) {
}

//go:nosplit
func lockWithRankMayAcquire(l *mutex, rank lockRank) {
}

//go:nosplit
func assertLockHeld(l *mutex) {
}

//go:nosplit
func assertRankHeld(r lockRank) {
}

//go:nosplit
func worldStopped() {
}

//go:nosplit
func worldStarted() {
}

//go:nosplit
func assertWorldStopped() {
}

//go:nosplit
func assertWorldStoppedOrLockHeld(l *mutex) {
}
