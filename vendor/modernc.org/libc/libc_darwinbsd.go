// Copyright 2026 The Libc Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build darwin || freebsd || netbsd || openbsd

package libc // import "modernc.org/libc"

import (
	"io"
	gosignal "os/signal"
	"unsafe"

	"golang.org/x/sys/unix"
	"modernc.org/libc/errno"
	"modernc.org/libc/signal"
	"modernc.org/libc/termios"
)

// darwinDir is the DIR of opendir. Xreaddir counts the entries it returns in
// pos, which is what telldir reports and seekdir goes back to.
type darwinDir struct {
	buf [4096]byte
	fd  int
	h   int
	l   int
	pos int

	eof bool
}

// rewind makes the next readdir return the first entry of the directory.
func (d *darwinDir) rewind(t *TLS) {
	if _, err := unix.Seek(d.fd, 0, io.SeekStart); err != nil {
		t.setErrno(err)
	}
	d.h = 0
	d.l = 0
	d.pos = 0
	d.eof = false
}

// void rewinddir(DIR *dirp);
func Xrewinddir(t *TLS, dir uintptr) {
	if __ccgo_strace {
		trc("t=%v dir=%v, (%v:)", t, dir, origin(2))
	}
	(*darwinDir)(unsafe.Pointer(dir)).rewind(t)
}

// long telldir(DIR *dirp);
func Xtelldir(t *TLS, dir uintptr) long {
	if __ccgo_strace {
		trc("t=%v dir=%v, (%v:)", t, dir, origin(2))
	}
	return long((*darwinDir)(unsafe.Pointer(dir)).pos)
}

// void seekdir(DIR *dirp, long loc);
//
// loc is the number of entries before the position, as telldir reports it.
// The directory is read again up to there, so the position is that of the
// same entry only as long as the directory does not change.
func Xseekdir(t *TLS, dir uintptr, loc long) {
	if __ccgo_strace {
		trc("t=%v dir=%v loc=%v, (%v:)", t, dir, loc, origin(2))
	}
	d := (*darwinDir)(unsafe.Pointer(dir))
	if int(loc) < d.pos {
		d.rewind(t)
	}
	for d.pos < int(loc) && Xreaddir(t, dir) != 0 {
	}
}

// signalMasks holds the sa_mask of each signal's sigaction, for oldact.
var signalMasks [signal.NSIG][16]byte

// int sigaction(int signum, const struct sigaction *act, struct sigaction *oldact);
//
// A C handler is not machine code the kernel could call. As with signal, it
// runs on a goroutine of its own that os/signal notifies, not on the thread
// the signal interrupted, so sa_mask has no effect and is only kept for
// oldact. A handler installed with SA_SIGINFO gets a siginfo_t with only
// si_signo set and a null context. SA_RESETHAND is honored, other flags are
// ignored. The handler is the first member of struct sigaction on darwin and
// the BSDs, which name it differently.
func Xsigaction(t *TLS, signum int32, act, oldact uintptr) int32 {
	if __ccgo_strace {
		trc("t=%v signum=%v act=%v oldact=%v, (%v:)", t, signum, act, oldact, origin(2))
	}
	if signum <= 0 || signum >= signal.NSIG || act != 0 && (signum == signal.SIGKILL || signum == signal.SIGSTOP) {
		t.setErrno(errno.EINVAL)
		return -1
	}

	const (
		flagsOff = unsafe.Offsetof(signal.Sigaction{}.Fsa_flags)
		maskOff  = unsafe.Offsetof(signal.Sigaction{}.Fsa_mask)
		maskSize = unsafe.Sizeof(signal.Sigaction{}.Fsa_mask)
	)
	signalInit.Do(startSignalHandler)
	signalsMu.Lock()
	defer signalsMu.Unlock()

	// act and oldact may be the same.
	var handler uintptr
	var flags int32
	var mask [16]byte
	if act != 0 {
		handler = *(*uintptr)(unsafe.Pointer(act))
		flags = *(*int32)(unsafe.Pointer(act + flagsOff))
		copy(mask[:maskSize], unsafe.Slice((*byte)(unsafe.Pointer(act+maskOff)), maskSize))
	}
	if oldact != 0 {
		*(*uintptr)(unsafe.Pointer(oldact)) = signals[signum]
		*(*int32)(unsafe.Pointer(oldact + flagsOff)) = signalFlags[signum]
		copy(unsafe.Slice((*byte)(unsafe.Pointer(oldact+maskOff)), maskSize), signalMasks[signum][:maskSize])
	}
	if act != 0 {
		signals[signum] = handler
		signalFlags[signum] = flags
		signalMasks[signum] = mask
		switch handler {
		case signal.SIG_DFL:
			gosignal.Reset(unix.Signal(signum))
		case signal.SIG_IGN:
			gosignal.Ignore(unix.Signal(signum))
		default:
			gosignal.Notify(signalCh, unix.Signal(signum))
		}
	}
	return 0
}

// int tcgetattr(int fd, struct termios *termios_p);
func Xtcgetattr(t *TLS, fd int32, termios_p uintptr) int32 {
	if __ccgo_strace {
		trc("t=%v fd=%v termios_p=%v, (%v:)", t, fd, termios_p, origin(2))
	}
	tio, err := unix.IoctlGetTermios(int(fd), unix.TIOCGETA)
	if err != nil {
		t.setErrno(err)
		return -1
	}

	*(*unix.Termios)(unsafe.Pointer(termios_p)) = *tio
	return 0
}

// int tcsetattr(int fd, int optional_actions, const struct termios *termios_p);
//
// As the BSD libcs do: TCSASOFT keeps the control flags as they are.
func Xtcsetattr(t *TLS, fd, optional_actions int32, termios_p uintptr) int32 {
	if __ccgo_strace {
		trc("t=%v fd=%v optional_actions=%v termios_p=%v, (%v:)", t, fd, optional_actions, termios_p, origin(2))
	}
	tio := *(*unix.Termios)(unsafe.Pointer(termios_p))
	if optional_actions&termios.TCSASOFT != 0 {
		tio.Cflag |= termios.CIGNORE
	}
	var req uint
	switch optional_actions &^ termios.TCSASOFT {
	case termios.TCSANOW:
		req = unix.TIOCSETA
	case termios.TCSADRAIN:
		req = unix.TIOCSETAW
	case termios.TCSAFLUSH:
		req = unix.TIOCSETAF
	default:
		t.setErrno(errno.EINVAL)
		return -1
	}
	if err := unix.IoctlSetTermios(int(fd), req, &tio); err != nil {
		t.setErrno(err)
		return -1
	}

	return 0
}
