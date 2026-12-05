// Copyright 2026 The Sqlite Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build go1.27

package sqlite // import "modernc.org/sqlite"

import (
	"database/sql"
	"database/sql/driver"
	"math"
	"strconv"

	sqlite3 "modernc.org/sqlite/lib"
)

// Since Go 1.27 database/sql calls NextRow and ScanColumn instead of Next, so
// columns can be stored without boxing them into a driver.Value.
var _ driver.RowsColumnScanner = (*rows)(nil)

// ScanColumn stores a column directly into the common destination types. Each
// fast path stores exactly what sql.ConvertAssign would store for the value
// Next delivers; anything else, including every case where ConvertAssign
// would fail, goes through value and sql.ConvertAssign, exactly as with Next.
func (r *rows) ScanColumn(scanCtx driver.ScanContext, index int, dest any) (err error) {
	if r.c.closed() {
		return driver.ErrBadConn
	}

	ct, err := r.c.columnType(r.pstmt, index)
	if err != nil {
		return err
	}

	switch ct {
	case sqlite3.SQLITE_INTEGER:
		if r.c.intToTime {
			break
		}

		v, err := r.c.columnInt64(r.pstmt, index)
		if err != nil {
			return err
		}

		if scanInt64(v, dest) {
			return nil
		}
	case sqlite3.SQLITE_FLOAT:
		v, err := r.c.columnDouble(r.pstmt, index)
		if err != nil {
			return err
		}

		switch d := dest.(type) {
		case *float64:
			if d != nil {
				*d = v
				return nil
			}
		case **float64:
			if d != nil {
				*d = &v
				return nil
			}
		case *sql.NullFloat64:
			if d != nil {
				d.Float64, d.Valid = v, true
				return nil
			}
		}
	case sqlite3.SQLITE_TEXT:
		switch r.decltypes[index] {
		case "DATE", "DATETIME", "TIMESTAMP":
			// value may deliver a time.Time.
		case "":
			if r.c.textToTime {
				// value may deliver a time.Time.
				break
			}

			fallthrough
		default:
			switch d := dest.(type) {
			case *string:
				if d != nil {
					*d, err = r.c.columnText(r.pstmt, index)
					return err
				}
			case *sql.NullString:
				if d != nil {
					s, err := r.c.columnText(r.pstmt, index)
					if err != nil {
						return err
					}

					d.String, d.Valid = s, true
					return nil
				}
			}
		}
	case sqlite3.SQLITE_NULL:
		switch d := dest.(type) {
		case **float64:
			if d != nil {
				*d = nil
				return nil
			}
		case *sql.NullInt64:
			if d != nil {
				d.Int64, d.Valid = 0, false
				return nil
			}
		case *sql.NullInt32:
			if d != nil {
				d.Int32, d.Valid = 0, false
				return nil
			}
		case *sql.NullBool:
			if d != nil {
				d.Bool, d.Valid = false, false
				return nil
			}
		case *sql.NullFloat64:
			if d != nil {
				d.Float64, d.Valid = 0, false
				return nil
			}
		case *sql.NullString:
			if d != nil {
				d.String, d.Valid = "", false
				return nil
			}
		}
	}

	v, err := r.value(index)
	if err != nil {
		return err
	}

	return sql.ConvertAssign(scanCtx, dest, v)
}

// scanInt64 stores v into dest if dest is one of the common destination types
// and sql.ConvertAssign would store v there without an error, and reports
// whether it did.
func scanInt64(v int64, dest any) bool {
	switch d := dest.(type) {
	case *int64:
		if d != nil {
			*d = v
			return true
		}
	case *int:
		if d != nil && v >= math.MinInt && v <= math.MaxInt {
			*d = int(v)
			return true
		}
	case *int32:
		if d != nil && v >= math.MinInt32 && v <= math.MaxInt32 {
			*d = int32(v)
			return true
		}
	case *float64:
		if d != nil {
			*d = float64(v)
			return true
		}
	case *bool:
		// driver.Bool accepts only 0 and 1.
		if d != nil && (v == 0 || v == 1) {
			*d = v == 1
			return true
		}
	case *string:
		if d != nil {
			*d = strconv.FormatInt(v, 10)
			return true
		}
	case *sql.NullInt64:
		if d != nil {
			d.Int64, d.Valid = v, true
			return true
		}
	case *sql.NullInt32:
		if d != nil && v >= math.MinInt32 && v <= math.MaxInt32 {
			d.Int32, d.Valid = int32(v), true
			return true
		}
	case *sql.NullBool:
		if d != nil && (v == 0 || v == 1) {
			d.Bool, d.Valid = v == 1, true
			return true
		}
	case *sql.NullFloat64:
		if d != nil {
			d.Float64, d.Valid = float64(v), true
			return true
		}
	case *sql.NullString:
		if d != nil {
			d.String, d.Valid = strconv.FormatInt(v, 10), true
			return true
		}
	}
	return false
}
