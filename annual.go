package main

import (
	"fmt"
	"os"
	"time"

	"github.com/mappu/miqt/qt"
)

func (a *app) buildYear() {
	page := qt.NewQWidget2()
	a.tabs.AddTab(page, "Annual history")
	g := qt.NewQGridLayout(page)
	g.SetContentsMargins(14, 12, 14, 12)
	g.SetHorizontalSpacing(14)
	g.SetVerticalSpacing(4)
	for i, title := range []string{"Month", "Expected · EUR", "Received", "Difference", "Expected pay"} {
		g.AddWidget2(heading(title, 10).QWidget, 0, i)
	}
	for i := range a.bars {
		b := qt.NewQPushButton3(time.Month(i + 1).String())
		b.OnClicked(func() {
			a.month.SetCurrentIndex(i)
			a.navigate()
			if a.period%100 == i+1 {
				a.tabs.SetCurrentIndex(0)
			}
		})
		g.AddWidget2(b.QWidget, i+1, 0)
		for j := range a.figures[i] {
			l := rightLabel()
			a.figures[i][j] = l
			g.AddWidget2(l.QWidget, i+1, j+1)
		}
		bar := qt.NewQProgressBar2()
		bar.SetRange(0, 1000)
		bar.SetTextVisible(false)
		a.bars[i] = bar
		g.AddWidget2(bar.QWidget, i+1, 4)
	}
	g.SetColumnStretch(4, 1)
	a.stats = qt.NewQLabel3("")

	g.AddWidget3(a.stats.QWidget, 13, 0, 1, 5)
	csv := qt.NewQPushButton3("Export saved months to CSV…")
	csv.SetShortcut(qt.NewQKeySequence2("Ctrl+E"))
	csv.OnClicked(func() {
		if a.saved.summary().Saved == 0 {
			a.check(fmt.Errorf("save a month before exporting"))
			return
		}
		data, err := spreadsheet(a.name, a.period/100, a.saved)
		if a.check(err) {
			a.check(export(a.win.QWidget, fmt.Sprintf("salary-%d.csv", a.period/100), "CSV (*.csv)", func(path string) error { return os.WriteFile(path, data, 0600) }))
		}
	})
	g.AddWidget3(csv.QWidget, 14, 0, 1, 5)
}

func magnitude(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

func (a *app) refreshYear() {
	peak := int64(1)
	for _, m := range a.saved {
		if m != nil {
			r, _ := m.calculate()
			peak = max(peak, magnitude(r.Total))
		}
	}
	for i, m := range a.saved {
		values := [3]string{"—", "—", "—"}
		bar := 0
		if m != nil {
			r, _ := m.calculate()
			values[0] = a.eur(r.Total)
			if m.Received != nil {
				values[1] = a.eur(*m.Received)
				values[2] = a.eur(*m.Received - r.Total)
			}
			bar = int(magnitude(r.Total) * 1000 / peak)
		}
		a.bars[i].SetValue(bar)
		for j, v := range values {
			a.figures[i][j].SetText(v)
		}
	}
	s := a.saved.summary()
	a.stats.SetText(fmt.Sprintf("Months saved  %d / 12     ·     %s km     ·     %s EUR/km\nExpected  %s EUR     ·     Received  %s EUR\nDifference across recorded payments (%d)    %s EUR", s.Saved, grouped(s.KM), effective(s.Total, s.KM), a.eur(s.Total), a.eur(s.Received), s.Paid, a.eur(s.Received-s.Compared)))
}
