// Copyright 2026 The Memory Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build darwin

package memory // import "modernc.org/memory"

import (
	"unsafe"

	"golang.org/x/sys/unix"
)

// canDecommit gates the decommit policy: pooled regions past the hot window
// hand their pages back to the OS.
const canDecommit = true

// decommit marks the physical pages backing the empty region at p as
// reusable without unmapping it - the darwin counterpart of the
// madvise(MADV_DONTNEED) in decommit_unix.go, which on XNU neither discards
// anonymous pages nor subtracts them from the task's phys_footprint, the
// figure Activity Monitor shows and memory pressure and jetsam act on. A
// region decommitted that way stayed charged to the process until Trim or
// Close.
//
// MADV_FREE_REUSABLE takes the pages out of phys_footprint at once. The
// kernel reclaims them later, when it needs the memory, so the resident set
// may not drop right away; until then they keep their old contents. Callers
// do not care: Malloc promises no zeroed bytes, Calloc zeroes explicitly and
// the reuse path resets the page header. This is what the Go runtime does on
// darwin, see sysUnusedOS in runtime/mem_darwin.go.
//
// The first OS page is left alone because it carries the page header, see
// decommit in decommit_unix.go.
//
// An error is ignored, like the runtime does: a failed madvise only leaves
// the pages committed.
func decommit(p uintptr, size int) {
	if size <= osPageSize {
		return
	}

	n := size - osPageSize
	unix.Madvise((*rawmem)(unsafe.Pointer(p + uintptr(osPageSize)))[:n:n], unix.MADV_FREE_REUSABLE)
}

// recommit tells the kernel that the pages decommit marked reusable are in
// use again, before the region is handed out. The pages stay usable without
// it, but they would be missing from phys_footprint while they are. This is
// sysUsedOS in runtime/mem_darwin.go.
//
// It never fails: an error is ignored, because a failed accounting hint must
// not turn into a failed allocation.
func recommit(p uintptr, size int) error {
	if size <= osPageSize {
		return nil
	}

	n := size - osPageSize
	unix.Madvise((*rawmem)(unsafe.Pointer(p + uintptr(osPageSize)))[:n:n], unix.MADV_FREE_REUSE)
	return nil
}
