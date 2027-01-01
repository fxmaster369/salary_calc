package main

import (
	"fmt"
	"sort"
	"strings"
	"unicode"

	"github.com/mappu/miqt/qt"
)

func sortedNames(profiles map[string]Rates) []string {
	names := make([]string, 0, len(profiles))
	for n := range profiles {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

func (a *app) check(err error) bool {
	if err != nil {
		qt.QMessageBox_Warning(a.win.QWidget, AppName, err.Error())
		return false
	}
	return true
}

func (a *app) ask(question string) bool {
	return qt.QMessageBox_Question(a.win.QWidget, AppName, question) == qt.QMessageBox__Yes
}

func (a *app) discard() bool { return !a.dirty || a.ask("Discard unsaved monthly changes?") }

func (a *app) syncSelectors() {
	a.loading = true
	a.year.SetValue(a.period / 100)
	a.month.SetCurrentIndex(a.period%100 - 1)
	a.employer.SetCurrentText(a.name)
	a.loading = false
}

func (a *app) navigate() {
	name := a.employer.CurrentText()
	period := 100*a.year.Value() + a.month.CurrentIndex() + 1
	if name == a.name && period == a.period {
		return
	}
	if !a.discard() || !a.check(a.load(name, period)) {
		a.syncSelectors()
	}
}

func (a *app) load(name string, period int) error {
	y, err := a.db.year(name, period/100)
	if err != nil {
		return err
	}
	a.name = name
	a.period = period
	a.saved = y
	a.syncSelectors()
	m := y[period%100-1]
	if m == nil {
		m = &Month{Rates: a.profiles[name]}
	}
	a.fill(*m)
	a.refreshYear()
	return nil
}

func (a *app) save() {
	if _, err := a.current.calculate(); !a.check(err) {
		return
	}
	if a.saved[a.period%100-1] != nil && !a.ask("Replace the saved calculation for this month?") {
		return
	}
	if a.check(a.db.put(a.name, a.period, a.current)) {
		a.check(a.load(a.name, a.period))
	}
}

func (a *app) addProfile() {
	name := strings.TrimSpace(qt.QInputDialog_GetText(a.win.QWidget, "New employer", "Employer name"))
	if name == "" {
		return
	}
	if len([]rune(name)) > 40 || strings.IndexFunc(name, unicode.IsControl) >= 0 {
		a.check(fmt.Errorf("enter up to 40 printable characters"))
		return
	}
	if _, exists := a.profiles[name]; exists {
		a.check(fmt.Errorf("employer already exists"))
		return
	}
	if !a.discard() || !a.check(a.db.put(name, 0, defaults)) {
		return
	}
	a.profiles[name] = defaults
	a.employer.AddItem(name)
	a.check(a.load(name, a.period))
}

func (a *app) rates() {
	preferences(a.win.QWidget, a.profiles[a.name], func(r Rates) bool {
		if !a.check(a.db.put(a.name, 0, r)) {
			return false
		}
		a.profiles[a.name] = r
		if a.saved[a.period%100-1] == nil {
			a.current.Rates = r
		} else if a.current.Rates != r && a.ask("Employer rates saved. Apply them to this month too? The saved snapshot changes only after Save month.") {
			a.current.Rates = r
			a.dirty = true
		}
		a.refresh()
		return true
	})
}
