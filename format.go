package main

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strings"
	"time"
)

func report(name string, period int, m Month) string {
	r, _ := m.calculate()
	var b strings.Builder
	fmt.Fprintf(&b, "%s  |  %s %d\n\n", name, time.Month(period%100), period/100)
	for i, v := range r.Items {
		label := labels[i]
		if i > 0 && i < 6 {
			label += fmt.Sprintf(" (%s × %s)", grouped(m.Counts[i-1]), money(*m.Rates.fields()[i], true, true))
		}
		fmt.Fprintf(&b, "%-32s %16s EUR\n", label, money(v, true, true))
	}
	fmt.Fprintf(&b, "\n%-32s %16s EUR\n", "Expected pay", money(r.Total, true, true))
	if m.Received != nil {
		fmt.Fprintf(&b, "%-32s %16s EUR\n%-32s %16s EUR\n", "Received", money(*m.Received, true, true), "Received minus expected", money(*m.Received-r.Total, true, true))
	}
	if m.Counts[0] > 0 {
		fmt.Fprintf(&b, "\nEffective earnings per km: %s EUR", effective(r.Total, m.Counts[0]))
	}
	return b.String()
}

func spreadsheet(name string, year int, y Year) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	w.Write([]string{"Employer", "Month", "Base EUR", "Km", "Genset tours", "Overnights", "Reuses", "Positionings", "EUR/km", "EUR/tour", "EUR/overnight", "EUR/reuse", "EUR/positioning", "Bonus EUR", "Deduction EUR", "Expected EUR", "Received EUR", "Difference EUR", "Effective EUR/km"})
	if name != "" && strings.ContainsAny(name[:1], "=+-@") {
		name = "'" + name
	}
	eur := func(n int64) string { return money(n, true, false) }
	for i, m := range y {
		if m != nil {
			r, err := m.calculate()
			if err != nil {
				return nil, err
			}
			row := []string{name, fmt.Sprintf("%04d-%02d", year, i+1), eur(m.Rates.Base)}
			for _, n := range m.Counts {
				row = append(row, number(n))
			}
			for _, rate := range m.Rates.fields()[1:] {
				row = append(row, eur(*rate))
			}
			received, diff, per := "", "", ""
			if m.Received != nil {
				received = eur(*m.Received)
				diff = eur(*m.Received - r.Total)
			}
			if m.Counts[0] > 0 {
				per = strings.ReplaceAll(effective(r.Total, m.Counts[0]), ",", "")
			}
			w.Write(append(row, eur(m.Bonus), eur(m.Deduction), eur(r.Total), received, diff, per))
		}
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}
