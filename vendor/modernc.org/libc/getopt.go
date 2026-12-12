// Copyright 2026 The Libc Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package libc // import "modernc.org/libc"

import (
	"unsafe"
)

// getoptVars is the state of getopt, getopt_long and getopt_long_only: the C
// variables optarg, optind, opterr, optopt and optreset, and musl's __optpos,
// the position in a group of short options. The hand-written ports point it at
// their X variables. musl's own implementation serves the musl targets; its
// port below is shared so that tests can compare the two on linux.
//
// The code follows musl's src/misc/getopt.c and src/misc/getopt_long.c, see
// COPYRIGHT-MUSL. One difference: an option character is a byte. musl decodes
// it with mbtowc, which in its C locale yields one character per byte as well,
// so only optopt can differ, and only for bytes above 0x7f.
type getoptVars struct {
	optarg   *uintptr
	optind   *int32
	opterr   *int32
	optopt   *int32
	optreset *int32
	optpos   *int32
	// msg reports an error as musl's __getopt_msg does: a (a C string),
	// b, the l bytes at c, and a newline.
	msg func(t *TLS, a uintptr, b string, c uintptr, l int)
}

// getoptOption is struct option of <getopt.h>.
type getoptOption struct {
	name   uintptr
	hasArg int32
	flag   uintptr
	val    int32
}

const getoptRequiredArgument = 1

// getoptByte returns the byte at p+i.
func getoptByte(p uintptr, i int32) byte {
	return *(*byte)(unsafe.Pointer(p + uintptr(i)))
}

// getoptArg returns argv[i].
func getoptArg(argv uintptr, i int32) uintptr {
	return *(*uintptr)(unsafe.Pointer(argv + uintptr(i)*unsafe.Sizeof(uintptr(0))))
}

func getoptSetArg(argv uintptr, i int32, s uintptr) {
	*(*uintptr)(unsafe.Pointer(argv + uintptr(i)*unsafe.Sizeof(uintptr(0)))) = s
}

func getoptStrlen(p uintptr) (n int) {
	for ; getoptByte(p, int32(n)) != 0; n++ {
	}
	return n
}

func (v *getoptVars) reset() {
	if *v.optind == 0 || *v.optreset != 0 {
		*v.optreset = 0
		*v.optpos = 0
		*v.optind = 1
	}
}

// getopt is musl's getopt.
func (v *getoptVars) getopt(t *TLS, argc int32, argv, optstring uintptr) int32 {
	v.reset()
	if *v.optind >= argc || getoptArg(argv, *v.optind) == 0 {
		return -1
	}

	arg := getoptArg(argv, *v.optind)
	if getoptByte(arg, 0) != '-' {
		if getoptByte(optstring, 0) == '-' {
			*v.optarg = arg
			*v.optind++
			return 1
		}

		return -1
	}

	if getoptByte(arg, 1) == 0 {
		return -1
	}

	if getoptByte(arg, 1) == '-' && getoptByte(arg, 2) == 0 {
		*v.optind++
		return -1
	}

	if *v.optpos == 0 {
		*v.optpos++
	}
	const k = 1
	optchar := arg + uintptr(*v.optpos)
	c := int32(getoptByte(optchar, 0))
	*v.optpos += k
	if getoptByte(arg, *v.optpos) == 0 {
		*v.optind++
		*v.optpos = 0
	}

	if b := getoptByte(optstring, 0); b == '-' || b == '+' {
		optstring++
	}

	var i, d int32
	for {
		d = int32(getoptByte(optstring, i))
		i++
		if d == 0 || d == c {
			break
		}
	}

	if d != c || c == ':' {
		*v.optopt = c
		if getoptByte(optstring, 0) != ':' && *v.opterr != 0 {
			v.msg(t, getoptArg(argv, 0), ": unrecognized option: ", optchar, k)
		}
		return '?'
	}

	if getoptByte(optstring, i) == ':' {
		*v.optarg = 0
		if getoptByte(optstring, i+1) != ':' || *v.optpos != 0 {
			*v.optarg = getoptArg(argv, *v.optind)
			*v.optind++
			if *v.optpos != 0 {
				*v.optarg += uintptr(*v.optpos)
			}
			*v.optpos = 0
		}
		if *v.optind > argc {
			*v.optopt = c
			if getoptByte(optstring, 0) == ':' {
				return ':'
			}

			if *v.opterr != 0 {
				v.msg(t, getoptArg(argv, 0), ": option requires an argument: ", optchar, k)
			}
			return '?'
		}
	}
	return c
}

// getoptPermute moves argv[src] to argv[dest], src >= dest.
func getoptPermute(argv uintptr, dest, src int32) {
	tmp := getoptArg(argv, src)
	for i := src; i > dest; i-- {
		getoptSetArg(argv, i, getoptArg(argv, i-1))
	}
	getoptSetArg(argv, dest, tmp)
}

// getoptLong is musl's __getopt_long: getopt_long, or getopt_long_only if
// longOnly is set.
func (v *getoptVars) getoptLong(t *TLS, argc int32, argv, optstring, longopts, idx uintptr, longOnly bool) int32 {
	v.reset()
	if *v.optind >= argc || getoptArg(argv, *v.optind) == 0 {
		return -1
	}

	skipped := *v.optind
	if b := getoptByte(optstring, 0); b != '+' && b != '-' {
		i := *v.optind
		for ; ; i++ {
			if i >= argc || getoptArg(argv, i) == 0 {
				return -1
			}

			if a := getoptArg(argv, i); getoptByte(a, 0) == '-' && getoptByte(a, 1) != 0 {
				break
			}
		}
		*v.optind = i
	}
	resumed := *v.optind
	ret := v.getoptLongCore(t, argc, argv, optstring, longopts, idx, longOnly)
	if resumed > skipped {
		cnt := *v.optind - resumed
		for i := int32(0); i < cnt; i++ {
			getoptPermute(argv, skipped, *v.optind-1)
		}
		*v.optind = skipped + cnt
	}
	return ret
}

// getoptLongCore is musl's __getopt_long_core.
func (v *getoptVars) getoptLongCore(t *TLS, argc int32, argv, optstring, longopts, idx uintptr, longOnly bool) int32 {
	*v.optarg = 0
	a := getoptArg(argv, *v.optind)
	if longopts != 0 && getoptByte(a, 0) == '-' &&
		((longOnly && getoptByte(a, 1) != 0 && getoptByte(a, 1) != '-') ||
			(getoptByte(a, 1) == '-' && getoptByte(a, 2) != 0)) {
		var colonAt int32
		if b := getoptByte(optstring, 0); b == '+' || b == '-' {
			colonAt = 1
		}
		colon := getoptByte(optstring, colonAt) == ':'
		option := func(i int32) *getoptOption {
			return (*getoptOption)(unsafe.Pointer(longopts + uintptr(i)*unsafe.Sizeof(getoptOption{})))
		}
		var i, cnt, match int32
		var arg uintptr
		start := a + 1
		for ; option(i).name != 0; i++ {
			name := option(i).name
			opt := start
			if getoptByte(opt, 0) == '-' {
				opt++
			}
			for getoptByte(opt, 0) != 0 && getoptByte(opt, 0) != '=' && getoptByte(opt, 0) == getoptByte(name, 0) {
				name++
				opt++
			}
			if getoptByte(opt, 0) != 0 && getoptByte(opt, 0) != '=' {
				continue
			}

			arg = opt
			match = i
			if getoptByte(name, 0) == 0 {
				cnt = 1
				break
			}

			cnt++
		}
		// musl compares with mblen(start, MB_LEN_MAX), which is 1 here: start[0]
		// is not zero, and its C locale has one character per byte.
		if cnt == 1 && longOnly && arg-start == 1 {
			l := int32(arg - start)
			for i = 0; getoptByte(optstring, i) != 0; i++ {
				var j int32
				for j < l && getoptByte(start, j) == getoptByte(optstring, i+j) {
					j++
				}
				if j == l {
					cnt++
					break
				}
			}
		}
		if cnt == 1 {
			o := option(match)
			opt := arg
			*v.optind++
			if getoptByte(opt, 0) == '=' {
				if o.hasArg == 0 {
					*v.optopt = o.val
					if colon || *v.opterr == 0 {
						return '?'
					}

					v.msg(t, getoptArg(argv, 0), ": option does not take an argument: ", o.name, getoptStrlen(o.name))
					return '?'
				}

				*v.optarg = opt + 1
			} else if o.hasArg == getoptRequiredArgument {
				if *v.optarg = getoptArg(argv, *v.optind); *v.optarg == 0 {
					*v.optopt = o.val
					if colon {
						return ':'
					}

					if *v.opterr == 0 {
						return '?'
					}

					v.msg(t, getoptArg(argv, 0), ": option requires an argument: ", o.name, getoptStrlen(o.name))
					return '?'
				}

				*v.optind++
			}
			if idx != 0 {
				*(*int32)(unsafe.Pointer(idx)) = match
			}
			if o.flag != 0 {
				*(*int32)(unsafe.Pointer(o.flag)) = o.val
				return 0
			}

			return o.val
		}

		if a := getoptArg(argv, *v.optind); getoptByte(a, 1) == '-' {
			*v.optopt = 0
			if !colon && *v.opterr != 0 {
				b := ": unrecognized option: "
				if cnt != 0 {
					b = ": option is ambiguous: "
				}
				v.msg(t, getoptArg(argv, 0), b, a+2, getoptStrlen(a+2))
			}
			*v.optind++
			return '?'
		}
	}
	return v.getopt(t, argc, argv, optstring)
}

// inetAton is musl's __inet_aton: it parses s, a C string, as an IPv4 address
// in any of the forms a, a.b, a.b.c and a.b.c.d, where each part is decimal,
// octal with a leading 0 or hexadecimal with a leading 0x, and reports
// whether s is valid. musl reads a part with strtoul, so on 32-bit targets a
// part overflowing an unsigned long saturates to ULONG_MAX, which the 'a'
// form accepts as 255.255.255.255; here any part above 2^32-1 is invalid.
func inetAton(s uintptr) (r [4]byte, ok bool) {
	var a [4]uint64
	var i int
	for i = 0; i < 4; i++ {
		if c := getoptByte(s, 0); c < '0' || c > '9' {
			return r, false
		}

		var z uintptr
		a[i], z = inetAtonPart(s)
		if c := getoptByte(z, 0); c != 0 && c != '.' {
			return r, false
		}

		if getoptByte(z, 0) == 0 {
			break
		}

		s = z + 1
	}
	if i == 4 {
		return r, false
	}

	switch i {
	case 0:
		a[1] = a[0] & 0xffffff
		a[0] >>= 24
		fallthrough
	case 1:
		a[2] = a[1] & 0xffff
		a[1] >>= 16
		fallthrough
	case 2:
		a[3] = a[2] & 0xff
		a[2] >>= 8
	}
	for i := range a {
		if a[i] > 255 {
			return r, false
		}

		r[i] = byte(a[i])
	}
	return r, true
}

// inetAtonPart reads an unsigned integer at s, which starts with a digit, as
// strtoul(s, &z, 0) does, and returns it and z. A value above 2^32-1 is
// returned as 2^32.
func inetAtonPart(s uintptr) (n uint64, z uintptr) {
	base := uint64(10)
	switch {
	case getoptByte(s, 0) == '0' && (getoptByte(s, 1)|0x20) == 'x' && inetAtonDigit(getoptByte(s, 2), 16) >= 0:
		base = 16
		s += 2
	case getoptByte(s, 0) == '0':
		base = 8
	}
	for {
		d := inetAtonDigit(getoptByte(s, 0), base)
		if d < 0 {
			return n, s
		}

		if n = n*base + uint64(d); n > 1<<32 {
			n = 1 << 32
		}
		s++
	}
}

func inetAtonDigit(c byte, base uint64) int {
	var d int
	switch {
	case c >= '0' && c <= '9':
		d = int(c - '0')
	case c >= 'a' && c <= 'z':
		d = int(c-'a') + 10
	case c >= 'A' && c <= 'Z':
		d = int(c-'A') + 10
	default:
		return -1
	}
	if uint64(d) >= base {
		return -1
	}

	return d
}
