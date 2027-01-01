package main

import (
	"fmt"
	"strconv"
	"time"

	"github.com/mappu/miqt/qt"
)

func rightLabel() *qt.QLabel {
	l := qt.NewQLabel3("")
	l.SetAlignment(qt.AlignRight | qt.AlignVCenter)
	l.SetTextInteractionFlags(qt.TextSelectableByMouse)
	return l
}

func (a *app) buildMonth() {
	page := qt.NewQWidget2()
	a.tabs.AddTab(page, "Monthly pay")
	g := qt.NewQGridLayout(page)
	g.SetContentsMargins(16, 16, 16, 16)
	g.SetSpacing(10)
	a.month = qt.NewQComboBox2()
	for i := 1; i <= 12; i++ {
		a.month.AddItem(time.Month(i).String())
	}
	g.AddWidget2(a.month.QWidget, 0, 0)
	g.AddWidget2(heading("Quantity / EUR", 11).QWidget, 0, 1)
	g.AddWidget2(heading("Pay · EUR", 11).QWidget, 0, 2)
	for i := 1; i < len(labels); i++ {
		label := labels[i]
		if i >= 6 {
			label += " (EUR)"
		}
		g.AddWidget2(qt.NewQLabel3(label).QWidget, i, 0)

		e := qt.NewQLineEdit2()
		pattern := "[0-9]{0,7}"
		if i >= 6 {
			pattern = "[0-9]{1,7}([.,][0-9]{0,2})?|"
		}
		re := qt.NewQRegularExpression2(pattern)
		validator := qt.NewQRegularExpressionValidator4(re, e.QObject)
		re.Delete()
		e.SetValidator(validator.QValidator)
		e.SetAlignment(qt.AlignRight)
		e.SetPlaceholderText("0")
		if i == 8 {
			e.SetPlaceholderText("Optional")
		}
		e.OnTextChanged(func(string) {
			if !a.loading {
				a.dirty = true
				a.refresh()
			}
		})
		a.fields[i-1] = e
		g.AddWidget2(e.QWidget, i, 1)
		if i < 8 {
			a.amounts[i] = rightLabel()
			g.AddWidget2(a.amounts[i].QWidget, i, 2)
		}
	}
	a.difference = rightLabel()
	g.AddWidget2(a.difference.QWidget, 8, 2)
	a.per = qt.NewQLabel3("")
	g.AddWidget3(a.per.QWidget, 9, 0, 1, 3)
	summaryRow := func(row int, title string, size int) *qt.QLabel {
		g.AddWidget2(heading(title, min(size, 13)).QWidget, row, 0)
		value := heading("", size)
		value.SetAlignment(qt.AlignRight | qt.AlignVCenter)
		g.AddWidget3(value.QWidget, row, 1, 1, 2)
		return value
	}
	a.amounts[0] = summaryRow(10, labels[0], 11)
	a.additional = summaryRow(11, "Additional pay", 11)
	a.total = summaryRow(12, "Total", 19)
	row := qt.NewQHBoxLayout(nil)
	button(row, "Clear all", "Ctrl+L", func() {
		if !a.discard() {
			return
		}
		a.fill(Month{Rates: a.profiles[a.name]})
		a.dirty = true
		a.refresh()
	})
	button(row, "Reload", "Ctrl+R", func() {
		if a.discard() {
			a.check(a.load(a.name, a.period))
		}
	})
	row.AddStretch()
	button(row, "Copy", "Ctrl+Shift+C", func() {
		qt.QGuiApplication_Clipboard().SetText(report(a.name, a.period, a.current))
		a.status.SetText("Copied monthly report")
	})
	button(row, "PDF…", "Ctrl+P", func() {
		body := report(a.name, a.period, a.current)
		a.check(export(a.win.QWidget, fmt.Sprintf("salary-%d.pdf", a.period), "PDF (*.pdf)", func(path string) error { return writePDF(path, body) }))
	})
	button(row, "Save month", "Ctrl+S", a.save)
	g.AddLayout2(row.QLayout, 13, 0, 1, 3)
}

func (a *app) fill(m Month) {
	a.loading = true
	a.current = m
	for i, e := range a.fields {
		s := ""
		if i < 5 && m.Counts[i] != 0 {
			s = number(m.Counts[i])
		}
		if i == 5 && m.Bonus != 0 {
			s = money(m.Bonus, true, false)
		}
		if i == 6 && m.Deduction != 0 {
			s = money(m.Deduction, true, false)
		}
		if i == 7 && m.Received != nil {
			s = money(*m.Received, true, false)
		}
		e.SetText(s)
	}
	a.loading = false
	a.dirty = false
	a.refresh()
}

func (a *app) eur(v int64) string { return money(v, a.cents.IsChecked(), true) }

func (a *app) refresh() {
	m := &a.current
	for i := range m.Counts {
		m.Counts[i], _ = strconv.ParseInt(a.fields[i].Text(), 10, 64)
	}
	m.Bonus, _ = parseAmount(a.fields[5].Text())
	m.Deduction, _ = parseAmount(a.fields[6].Text())
	m.Received = nil
	if s := a.fields[7].Text(); s != "" {
		v, _ := parseAmount(s)
		m.Received = &v
	}
	r, err := m.calculate()
	if !a.check(err) {
		return
	}
	for i := 1; i < len(r.Items); i++ {
		a.amounts[i].SetText(a.eur(r.Items[i]))
	}
	a.amounts[0].SetText(a.eur(r.Items[0]) + " EUR")
	a.additional.SetText(a.eur(r.Total-r.Items[0]) + " EUR")
	a.total.SetText(a.eur(r.Total) + " EUR")
	diff := "—"
	if m.Received != nil {
		diff = "Difference   " + a.eur(*m.Received-r.Total)
	}
	a.difference.SetText(diff)
	a.per.SetText("Effective earnings per km    " + effective(r.Total, m.Counts[0]) + " EUR")
	state := "New month"
	if a.saved[a.period%100-1] != nil {
		state = "Saved month"
	}
	if a.dirty {
		state = "Unsaved changes"
	}
	if m.Rates != a.profiles[a.name] {
		state += " · Historical rates"
	}
	a.status.SetText(state)
}
