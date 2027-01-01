package main

import (
	"strconv"

	"github.com/mappu/miqt/qt"
)

func legacyRates(q *qt.QSettings) Rates {
	r := defaults
	for i, key := range []string{"basisPay", "payPerKm", "gensetTour", "overnight", "reuse", "positioning"} {
		if q.Contains(key) {
			v, err := strconv.ParseInt(q.Value(key).ToString(), 10, 64)
			if err == nil && v >= 0 && v <= rateLimits[i] {
				*r.fields()[i] = v
			}
		}
	}
	return r
}

func preferences(parent *qt.QWidget, r Rates, save func(Rates) bool) {
	dlg := qt.NewQDialog(parent)
	defer dlg.DeleteLater()
	dlg.SetWindowTitle("Employer rates")
	layout := qt.NewQVBoxLayout(dlg.QWidget)
	form := qt.NewQFormLayout(nil)
	layout.AddLayout(form.QLayout)
	var boxes []*qt.QSpinBox
	unit := func(i int) int64 {
		if i == 1 {
			return 1
		}
		return 100
	}
	for i, v := range r.fields() {
		b := qt.NewQSpinBox2()
		b.SetRange(0, int(rateLimits[i]/unit(i)))
		b.SetValue(int((*v + unit(i)/2) / unit(i)))
		b.SetSuffix(" EUR")
		if i == 1 {
			b.SetSuffix(" cents / km")
		}
		form.AddRow3(labels[i], b.QWidget)
		boxes = append(boxes, b)
	}
	buttons := qt.NewQHBoxLayout(nil)
	layout.AddLayout(buttons.QLayout)
	button(buttons, "Restore defaults", "", func() {
		for i, v := range defaults.fields() {
			boxes[i].SetValue(int(*v / unit(i)))
		}
	})
	button(buttons, "Cancel", "", func() { dlg.Reject() })
	button(buttons, "OK", "", func() {
		for i, v := range r.fields() {
			*v = int64(boxes[i].Value()) * unit(i)
		}
		if save(r) {
			dlg.Accept()
		}
	}).SetDefault(true)
	dlg.Exec()
}
