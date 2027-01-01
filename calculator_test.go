package main

import (
	"encoding/csv"
	"math"
	"strings"
	"testing"
)

func TestSalary(t *testing.T) {
	m := Month{Rates: defaults, Counts: [5]int64{10500, 4, 12, 3, 2}}
	r, err := m.calculate()
	if err != nil || r.Total != 260900 {
		t.Fatal(r, err)
	}
	m.Bonus = 1025
	m.Deduction = 1100
	r, _ = m.calculate()
	if r.Total != 260825 || effective(r.Total, 10500) != "0.25" {
		t.Fatal(r)
	}
	m.Counts[0] = math.MaxInt64
	if _, err = m.calculate(); err == nil {
		t.Fatal("overflow allowed")
	}
	m.Counts[0] = -1
	if _, err = m.calculate(); err == nil {
		t.Fatal("negative allowed")
	}
	m.Counts[0] = 0
	m.Rates.Base = math.MaxInt64
	if _, err = m.calculate(); err == nil {
		t.Fatal("invalid rate")
	}
}

func TestMoney(t *testing.T) {
	for s, want := range map[string]int64{"": 0, "0": 0, "0.01": 1, "23,4": 2340, "9999999.99": 999999999} {
		if got, err := parseAmount(s); err != nil || got != want {
			t.Fatal(s, got, err)
		}
	}
	for _, s := range []string{"1e2", "-5", "1.234", "10000000", "1.2.3", "NaN"} {
		if _, err := parseAmount(s); err == nil {
			t.Fatal(s)
		}
	}
	if money(-150, false, true) != "-2" || money(149, false, true) != "1" || money(123456789, true, true) != "1,234,567.89" || effective(100, 0) != "—" {
		t.Fatal("format")
	}
}

func TestHistory(t *testing.T) {
	dir := t.TempDir()
	h, err := openHistory(dir)
	if err != nil {
		t.Fatal(err)
	}
	name := "=A,'B"
	zero := int64(0)
	m := Month{Rates: defaults, Received: &zero}
	if err = h.put(name, 202701, m); err != nil {
		t.Fatal(err)
	}
	m.Received = nil
	m.Rates.Base = 50000
	if err = h.put(name, 0, m.Rates); err != nil {
		t.Fatal(err)
	}
	if err = h.put(name, 202702, m); err != nil {
		t.Fatal(err)
	}
	h.close()
	h, err = openHistory(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer h.close()
	profiles, err := h.profiles()
	if err != nil || profiles[name] != m.Rates {
		t.Fatal(profiles, err)
	}
	y, err := h.year(name, 2027)
	if err != nil {
		t.Fatal(err)
	}
	s := y.summary()
	if s.Saved != 2 || s.Total != 121900 || s.Paid != 1 || s.Compared != 71900 {
		t.Fatal(s)
	}
	other, err := h.year("Other", 2027)
	if err != nil || other.summary().Saved != 0 {
		t.Fatal(other, err)
	}
	data, err := spreadsheet(name, 2027, y)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(strings.NewReader(string(data))).ReadAll()
	if err != nil || len(rows) != 3 || rows[1][0] != "'"+name || rows[1][17] != "-719.00" || rows[2][16] != "" {
		t.Fatal(rows, err)
	}
}
