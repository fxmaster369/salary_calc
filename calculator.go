package main

import (
	"fmt"
	"strconv"
	"strings"
)

type Rates struct{ Base, Km, Genset, Overnight, Reuse, Positioning int64 }

var defaults = Rates{71900, 14, 2500, 2000, 2000, 1000}
var labels = []string{"Basis pay", "Kilometers", "Genset tours", "Overnights", "Reuses", "Positionings", "Bonus", "Deduction", "Received"}

func (r *Rates) fields() []*int64 {
	return []*int64{&r.Base, &r.Km, &r.Genset, &r.Overnight, &r.Reuse, &r.Positioning}
}

func (r Rates) valid() bool {
	for i, v := range r.fields() {
		if *v < 0 || *v > rateLimits[i] {
			return false
		}
	}
	return true
}

var rateLimits = []int64{10000000, 10000, 1000000, 1000000, 1000000, 1000000}

type Month struct {
	Rates            Rates
	Counts           [5]int64
	Bonus, Deduction int64
	Received         *int64
}
type Result struct {
	Items [8]int64
	Total int64
}

// Bounds keep every product below 10^13 cents and a full year below 10^15.
func (m Month) calculate() (Result, error) {
	var r Result
	if !m.Rates.valid() {
		return r, fmt.Errorf("invalid pay rates")
	}
	rates := m.Rates.fields()
	r.Items[0] = m.Rates.Base
	for i, n := range m.Counts {
		if n < 0 || n > 9999999 {
			return Result{}, fmt.Errorf("invalid %s", labels[i+1])
		}
		r.Items[i+1] = n * *rates[i+1]
	}
	amounts := []int64{m.Bonus, m.Deduction}
	if m.Received != nil {
		amounts = append(amounts, *m.Received)
	}
	for _, v := range amounts {
		if v < 0 || v > 999999999 {
			return Result{}, fmt.Errorf("invalid payment amount")
		}
	}
	r.Items[6], r.Items[7] = m.Bonus, -m.Deduction
	for _, v := range r.Items {
		r.Total += v
	}
	return r, nil
}

func parseAmount(s string) (int64, error) {
	if s == "" {
		return 0, nil
	}
	whole, frac, _ := strings.Cut(strings.ReplaceAll(s, ",", "."), ".")
	if len(whole) == 0 || len(whole) > 7 || len(frac) > 2 || strings.Trim(whole+frac, "0123456789") != "" {
		return 0, fmt.Errorf("enter up to seven digits and two decimal places")
	}
	return strconv.ParseInt(whole+(frac + "00")[:2], 10, 64)
}

func number(n int64) string { return strconv.FormatInt(n, 10) }

func grouped(n int64) string {
	s := number(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

func money(v int64, cents, group bool) string {
	if v < 0 {
		return "-" + money(-v, cents, group)
	}
	if !cents {
		v = (v + 50) / 100 * 100
	}
	s := number(v / 100)
	if group {
		s = grouped(v / 100)
	}
	if cents {
		s += fmt.Sprintf(".%02d", v%100)
	}
	return s
}

func effective(total, km int64) string {
	if km == 0 {
		return "—"
	}
	if total < 0 {
		return "-" + effective(-total, km)
	}
	return money((total+km/2)/km, true, true)
}

type Year [12]*Month
type Summary struct {
	Total, Received, Compared, KM int64
	Saved, Paid                   int
}

func (y Year) summary() Summary {
	var s Summary
	for _, m := range y {
		if m != nil {
			r, _ := m.calculate()
			s.Saved++
			s.Total += r.Total
			s.KM += m.Counts[0]
			if m.Received != nil {
				s.Paid++
				s.Received += *m.Received
				s.Compared += r.Total
			}
		}
	}
	return s
}
