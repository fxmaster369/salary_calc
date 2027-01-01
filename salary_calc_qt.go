package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/mappu/miqt/qt"
)

const (
	AppName    = "Truck Driver Salary Calculator"
	AppVersion = "0.91-beta"
	AppDate    = "2027-01-01"
	AppAuthor  = "Todor Andonov — fxvideo@gmail.com"
)

func main() {
	runtime.LockOSThread()
	qt.NewQApplication(nil)
	dir := os.Getenv("XDG_DATA_HOME")
	if !filepath.IsAbs(dir) {
		home, err := os.UserHomeDir()
		if err != nil {
			qt.QMessageBox_Critical(nil, AppName, err.Error())
			return
		}
		dir = filepath.Join(home, ".local", "share")
	}
	h, err := openHistory(filepath.Join(dir, "SalaryCalc"))
	if err != nil {
		qt.QMessageBox_Critical(nil, AppName, err.Error())
		return
	}
	defer h.close()
	qs := qt.NewQSettings3(qt.QSettings__NativeFormat, qt.QSettings__UserScope, "SalaryCalc")
	a, err := newWindow(h, qs, time.Now())
	if err != nil {
		qt.QMessageBox_Critical(nil, AppName, err.Error())
		return
	}
	a.win.Show()
	qt.QApplication_Exec()
	qs.Sync()
}

func button(row *qt.QHBoxLayout, title, key string, fn func()) *qt.QPushButton {
	b := qt.NewQPushButton3(title)
	if key != "" {
		seq := qt.NewQKeySequence2(key)
		b.SetShortcut(seq)
		seq.Delete()
		b.SetToolTip(title + " (" + key + ")")
	}
	b.OnClicked(fn)
	row.AddWidget(b.QWidget)
	return b
}

func heading(text string, size int) *qt.QLabel {
	l := qt.NewQLabel3(text)
	font := qt.NewQFont5(l.Font())
	defer font.Delete()
	font.SetPointSize(size)
	font.SetBold(true)
	l.SetFont(font)
	return l
}

type app struct {
	win                                               *qt.QMainWindow
	qs                                                *qt.QSettings
	db                                                *history
	profiles                                          map[string]Rates
	employer                                          *qt.QComboBox
	year                                              *qt.QSpinBox
	month                                             *qt.QComboBox
	cents                                             *qt.QCheckBox
	tabs                                              *qt.QTabWidget
	name                                              string
	period                                            int
	saved                                             Year
	current                                           Month
	fields                                            [8]*qt.QLineEdit
	amounts                                           [8]*qt.QLabel
	additional, total, difference, per, status, stats *qt.QLabel
	bars                                              [12]*qt.QProgressBar
	figures                                           [12][3]*qt.QLabel
	loading, dirty                                    bool
}

func newWindow(h *history, qs *qt.QSettings, now time.Time) (*app, error) {
	profiles, err := h.profiles()
	if err != nil {
		return nil, err
	}
	if len(profiles) == 0 {
		profiles["Default"] = legacyRates(qs)
		if err = h.put("Default", 0, profiles["Default"]); err != nil {
			return nil, err
		}
	}
	a := &app{win: qt.NewQMainWindow2(), db: h, qs: qs, profiles: profiles, period: now.Year()*100 + int(now.Month())}
	w := a.win
	w.SetWindowTitle(AppName + " · " + AppVersion)
	w.Resize(690, 650)
	central := qt.NewQWidget2()
	w.SetCentralWidget(central)
	layout := qt.NewQVBoxLayout(central)
	layout.SetContentsMargins(18, 16, 18, 16)
	layout.SetSpacing(12)
	top := qt.NewQHBoxLayout(nil)
	layout.AddLayout(top.QLayout)
	a.employer = qt.NewQComboBox2()
	for _, name := range sortedNames(profiles) {
		a.employer.AddItem(name)
	}
	a.employer.SetCurrentText(qs.Value("employer").ToString())
	a.name = a.employer.CurrentText()
	top.AddWidget(qt.NewQLabel3("Employer").QWidget)
	top.AddWidget(a.employer.QWidget)
	button(top, "New…", "Ctrl+N", a.addProfile)
	button(top, "Rates…", "Ctrl+,", a.rates)
	top.AddStretch()
	a.year = qt.NewQSpinBox2()
	a.year.SetRange(1900, 9999)
	a.year.SetKeyboardTracking(false)
	a.year.SetValue(now.Year())
	top.AddWidget(a.year.QWidget)
	a.tabs = qt.NewQTabWidget2()
	layout.AddWidget(a.tabs.QWidget)
	a.buildMonth()
	a.buildYear()
	bottom := qt.NewQHBoxLayout(nil)
	layout.AddLayout(bottom.QLayout)
	a.status = qt.NewQLabel3("")
	bottom.AddWidget(a.status.QWidget)
	bottom.AddStretch()
	a.cents = qt.NewQCheckBox3("Show cents")
	a.cents.SetChecked(!qs.Contains("cents") || qs.Value("cents").ToBool())
	bottom.AddWidget(a.cents.QWidget)
	button(bottom, "About", "F1", func() {
		qt.QMessageBox_Information(w.QWidget, "About", fmt.Sprintf("%s\n%s · %s\n%s\nGo + Qt (MIQT)\n\nDeveloped with AI coding assistance from OpenAI Codex.", AppName, AppVersion, AppDate, AppAuthor))
	})
	if qs.Contains("geometry") {
		w.RestoreGeometry(qs.Value("geometry").ToByteArray())
	}
	if err = a.load(a.name, a.period); err != nil {
		return nil, err
	}
	a.employer.OnActivated(func(int) { a.navigate() })
	a.year.OnValueChanged(func(int) {
		if !a.loading {
			a.navigate()
		}
	})
	a.month.OnActivated(func(int) { a.navigate() })
	a.cents.OnStateChanged(func(int) { a.refresh(); a.refreshYear() })
	w.OnCloseEvent(func(super func(*qt.QCloseEvent), e *qt.QCloseEvent) {
		if !a.discard() {
			e.Ignore()
			return
		}
		qs.SetValue("geometry", qt.NewQVariant15(w.SaveGeometry()))
		qs.SetValue("cents", qt.NewQVariant11(a.cents.IsChecked()))
		qs.SetValue("employer", qt.NewQVariant14(a.name))
		super(e)
	})
	return a, nil
}
