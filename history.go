package main

/*
#cgo pkg-config: sqlite3
#include <sqlite3.h>
#include <stdlib.h>
*/
import "C"

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"unsafe"
)

type history struct{ db *C.sqlite3 }

func openHistory(dir string) (*history, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	h := new(history)
	name := C.CString(filepath.Join(dir, "salary.sqlite3"))
	defer C.free(unsafe.Pointer(name))
	if C.sqlite3_open(name, &h.db) != C.SQLITE_OK {
		err := h.err()
		h.close()
		return nil, err
	}
	C.sqlite3_busy_timeout(h.db, 2000)
	_, err := h.query("CREATE TABLE IF NOT EXISTS records (employer TEXT, period INTEGER, data TEXT NOT NULL, PRIMARY KEY(employer,period))")
	if err != nil {
		h.close()
		return nil, err
	}
	return h, nil
}

func (h *history) close() { C.sqlite3_close(h.db) }

func (h *history) err() error {
	return fmt.Errorf("salary history: %s", C.GoString(C.sqlite3_errmsg(h.db)))
}

type row struct {
	name   string
	period int
	data   string
}

func (h *history) query(sql string, args ...string) ([]row, error) {
	q := C.CString(sql)
	defer C.free(unsafe.Pointer(q))
	var stmt *C.sqlite3_stmt
	if C.sqlite3_prepare_v2(h.db, q, -1, &stmt, nil) != C.SQLITE_OK {
		return nil, h.err()
	}
	for i, arg := range args {
		p := C.CString(arg)
		defer C.free(unsafe.Pointer(p))
		if C.sqlite3_bind_text(stmt, C.int(i+1), p, -1, nil) != C.SQLITE_OK {
			C.sqlite3_finalize(stmt)
			return nil, h.err()
		}
	}
	defer C.sqlite3_finalize(stmt)
	var rows []row
	col := func(i C.int) string { return C.GoString((*C.char)(unsafe.Pointer(C.sqlite3_column_text(stmt, i)))) }
	for {
		switch C.sqlite3_step(stmt) {
		case C.SQLITE_DONE:
			return rows, nil
		case C.SQLITE_ROW:
			rows = append(rows, row{col(0), int(C.sqlite3_column_int(stmt, 1)), col(2)})
		default:
			return nil, h.err()
		}
	}
}

// Period zero holds the employer's current rates. YYYYMM holds an independent snapshot.
func (h *history) put(name string, period int, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	_, err = h.query("INSERT OR REPLACE INTO records VALUES (?,?,?)", name, fmt.Sprint(period), string(data))
	return err
}

func (h *history) year(name string, year int) (Year, error) {
	var y Year
	rows, err := h.query("SELECT employer,period,data FROM records WHERE employer=? AND period BETWEEN ? AND ?", name, fmt.Sprint(year*100+1), fmt.Sprint(year*100+12))
	if err != nil {
		return y, err
	}
	for _, row := range rows {
		var m *Month
		if json.Unmarshal([]byte(row.data), &m) != nil || m == nil {
			return Year{}, fmt.Errorf("invalid record %d", row.period)
		}
		if _, err := m.calculate(); err != nil {
			return Year{}, err
		}
		y[row.period%100-1] = m
	}
	return y, nil
}

func (h *history) profiles() (map[string]Rates, error) {
	rows, err := h.query("SELECT employer,period,data FROM records WHERE period=0")
	if err != nil {
		return nil, err
	}
	profiles := map[string]Rates{}
	for _, row := range rows {
		var r Rates
		if json.Unmarshal([]byte(row.data), &r) != nil || !r.valid() {
			return nil, fmt.Errorf("invalid rates for %s", row.name)
		}
		profiles[row.name] = r
	}
	return profiles, nil
}
