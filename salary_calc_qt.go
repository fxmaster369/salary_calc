package main

import (
	"fmt"
	"strconv"

	"github.com/mappu/miqt/qt"
)

// ---------------------------------------------------------------------------
// Build metadata
// ---------------------------------------------------------------------------

const (
	AppName    = "Truck Driver Salary Calculator"
	AppVersion = "0.81-alpha"
	AppStatus  = "Alpha"
	AppDate    = "2026-12-05"
	AppAuthor  = "Todor Andonov"
	AppEmail   = "fxvideo@gmail.com"
)

// ---------------------------------------------------------------------------
// Settings model
// ---------------------------------------------------------------------------

type SalarySettings struct {
	PayPerKmCents          int64
	BasisPayCents          int64
	PayPerGensetTourCents  int64
	PayPerOvernightCents   int64
	PayPerReuseCents       int64
	PayPerPositioningCents int64
}

func defaultSettings() SalarySettings {
	return SalarySettings{
		PayPerKmCents:          14,
		BasisPayCents:          71_900,
		PayPerGensetTourCents:  2_500,
		PayPerOvernightCents:   2_000,
		PayPerReuseCents:       2_000,
		PayPerPositioningCents: 1_000,
	}
}

func centsToEUR(cents int64) int {
	return int((cents + 50) / 100)
}

func eurToCents(eur int) int64 {
	return int64(eur) * 100
}

func loadSettings() SalarySettings {
	s := defaultSettings()
	qs := qt.NewQSettings3(qt.QSettings__NativeFormat, qt.QSettings__UserScope, "SalaryCalc")

	if qs.Contains("payPerKm") {
		s.PayPerKmCents = int64(qs.Value("payPerKm").ToInt())
	}
	if qs.Contains("basisPay") {
		s.BasisPayCents = int64(qs.Value("basisPay").ToInt())
	}
	if qs.Contains("gensetTour") {
		s.PayPerGensetTourCents = int64(qs.Value("gensetTour").ToInt())
	}
	if qs.Contains("overnight") {
		s.PayPerOvernightCents = int64(qs.Value("overnight").ToInt())
	}
	if qs.Contains("reuse") {
		s.PayPerReuseCents = int64(qs.Value("reuse").ToInt())
	}
	if qs.Contains("positioning") {
		s.PayPerPositioningCents = int64(qs.Value("positioning").ToInt())
	}
	return s
}

func saveSettings(s SalarySettings) {
	qs := qt.NewQSettings3(qt.QSettings__NativeFormat, qt.QSettings__UserScope, "SalaryCalc")
	qs.SetValue("payPerKm", qt.NewQVariant7(int(s.PayPerKmCents)))
	qs.SetValue("basisPay", qt.NewQVariant7(int(s.BasisPayCents)))
	qs.SetValue("gensetTour", qt.NewQVariant7(int(s.PayPerGensetTourCents)))
	qs.SetValue("overnight", qt.NewQVariant7(int(s.PayPerOvernightCents)))
	qs.SetValue("reuse", qt.NewQVariant7(int(s.PayPerReuseCents)))
	qs.SetValue("positioning", qt.NewQVariant7(int(s.PayPerPositioningCents)))
}

func wholeEuros(cents int64) int64 {
	return (cents + 50) / 100
}

// ---------------------------------------------------------------------------
// Settings dialog
// ---------------------------------------------------------------------------

func showSettingsDialog(parent *qt.QWidget, current SalarySettings, onSave func(SalarySettings)) {
	dlg := qt.NewQDialog(parent)
	dlg.SetWindowTitle("Preferences")
	dlg.SetMinimumWidth(420)

	outer := qt.NewQVBoxLayout(dlg.QWidget)
	outer.SetContentsMargins(16, 16, 16, 16)
	outer.SetSpacing(12)

	dialogFont := qt.NewQFont2("Sans Serif")
	dialogFont.SetPointSize(11)
	dlg.SetFont(dialogFont)

	form := qt.NewQFormLayout(nil)
	form.SetVerticalSpacing(10)
	form.SetHorizontalSpacing(14)

	spPayPerKm := qt.NewQSpinBox2()
	spPayPerKm.SetRange(0, 10_000)
	spPayPerKm.SetValue(int(current.PayPerKmCents))
	spPayPerKm.SetSuffix(" cents / km")
	spPayPerKm.SetMinimumHeight(30)
	form.AddRow3("Pay per km:", spPayPerKm.QWidget)

	spBasis := qt.NewQSpinBox2()
	spBasis.SetRange(0, 100_000)
	spBasis.SetValue(centsToEUR(current.BasisPayCents))
	spBasis.SetSuffix(" EUR")
	spBasis.SetMinimumHeight(30)
	form.AddRow3("Basis pay:", spBasis.QWidget)

	spGenset := qt.NewQSpinBox2()
	spGenset.SetRange(0, 10_000)
	spGenset.SetValue(centsToEUR(current.PayPerGensetTourCents))
	spGenset.SetSuffix(" EUR")
	spGenset.SetMinimumHeight(30)
	form.AddRow3("Genset tour:", spGenset.QWidget)

	spOvernight := qt.NewQSpinBox2()
	spOvernight.SetRange(0, 10_000)
	spOvernight.SetValue(centsToEUR(current.PayPerOvernightCents))
	spOvernight.SetSuffix(" EUR")
	spOvernight.SetMinimumHeight(30)
	form.AddRow3("Overnight:", spOvernight.QWidget)

	spReuse := qt.NewQSpinBox2()
	spReuse.SetRange(0, 10_000)
	spReuse.SetValue(centsToEUR(current.PayPerReuseCents))
	spReuse.SetSuffix(" EUR")
	spReuse.SetMinimumHeight(30)
	form.AddRow3("Reuse:", spReuse.QWidget)

	spPositioning := qt.NewQSpinBox2()
	spPositioning.SetRange(0, 10_000)
	spPositioning.SetValue(centsToEUR(current.PayPerPositioningCents))
	spPositioning.SetSuffix(" EUR")
	spPositioning.SetMinimumHeight(30)
	form.AddRow3("Positioning:", spPositioning.QWidget)

	outer.AddLayout(form.QLayout)

	btnRow := qt.NewQHBoxLayout(nil)
	btnRow.AddStretch()

	btnReset := qt.NewQPushButton3("Restore Defaults")
	btnReset.SetMinimumHeight(34)
	btnReset.OnClicked(func() {
		d := defaultSettings()
		spPayPerKm.SetValue(int(d.PayPerKmCents))
		spBasis.SetValue(centsToEUR(d.BasisPayCents))
		spGenset.SetValue(centsToEUR(d.PayPerGensetTourCents))
		spOvernight.SetValue(centsToEUR(d.PayPerOvernightCents))
		spReuse.SetValue(centsToEUR(d.PayPerReuseCents))
		spPositioning.SetValue(centsToEUR(d.PayPerPositioningCents))
	})
	btnRow.AddWidget(btnReset.QWidget)

	btnRow.AddStretch()

	btnCancel := qt.NewQPushButton3("Cancel")
	btnCancel.SetMinimumHeight(34)
	btnCancel.OnClicked(func() { dlg.Reject() })
	btnRow.AddWidget(btnCancel.QWidget)

	btnOk := qt.NewQPushButton3("OK")
	btnOk.SetDefault(true)
	btnOk.SetMinimumHeight(34)
	btnOk.OnClicked(func() {
		newSettings := SalarySettings{
			PayPerKmCents:          int64(spPayPerKm.Value()),
			BasisPayCents:          eurToCents(spBasis.Value()),
			PayPerGensetTourCents:  eurToCents(spGenset.Value()),
			PayPerOvernightCents:   eurToCents(spOvernight.Value()),
			PayPerReuseCents:       eurToCents(spReuse.Value()),
			PayPerPositioningCents: eurToCents(spPositioning.Value()),
		}
		onSave(newSettings)
		dlg.Accept()
	})
	btnRow.AddWidget(btnOk.QWidget)

	outer.AddLayout(btnRow.QLayout)

	dlg.Exec()
}

// ---------------------------------------------------------------------------
// Main
// ---------------------------------------------------------------------------

func main() {
	qt.NewQApplication(nil)

	settings := loadSettings()

	window := qt.NewQMainWindow2()
	window.SetWindowTitle(fmt.Sprintf("%s v%s", AppName, AppVersion))
	window.Resize(660, 820)

	baseFont := qt.NewQFont2("Sans Serif")
	baseFont.SetPointSize(11)
	qt.QApplication_SetFont(baseFont)

	// ----- Menu bar -----------------------------------------------------
	menuBar := qt.NewQMenuBar2()
	settingsMenu := menuBar.AddMenuWithTitle("&Settings")
	actionPrefs := settingsMenu.AddAction("&Preferences...")

	aboutMenu := menuBar.AddMenuWithTitle("&Help")
	actionAbout := aboutMenu.AddAction("&About")
	actionAbout.OnTriggered(func() {
		aboutText := fmt.Sprintf(
			"%s\n"+
				"Version %s (%s) — %s\n\n"+
				"Program is developed to calculate monthly payment for truck driver.\n"+
				"It's built with Go + Qt (MIQT).\n"+
				"It was developed by me, %s, %s.\n",
			AppName,
			AppVersion, AppStatus, AppDate,
			AppAuthor, AppEmail,
		)
		qt.QMessageBox_Information(window.QWidget, "About", aboutText)
	})

	window.SetMenuBar(menuBar)

	// ----- Central widget ----------------------------------------------
	central := qt.NewQWidget2()
	window.SetCentralWidget(central)

	mainLayout := qt.NewQVBoxLayout(central)
	mainLayout.SetContentsMargins(20, 20, 20, 20)
	mainLayout.SetSpacing(12)

	title := qt.NewQLabel3("TRUCK DRIVER SALARY CALCULATOR")
	titleFont := qt.NewQFont2("Sans Serif")
	titleFont.SetBold(true)
	titleFont.SetPointSize(14)
	title.SetFont(titleFont)
	title.SetAlignment(qt.AlignCenter)
	mainLayout.AddWidget(title.QWidget)

	// ----- Input form --------------------------------------------------
	form := qt.NewQFormLayout(nil)
	form.SetVerticalSpacing(10)
	form.SetHorizontalSpacing(14)

	kmEntry := qt.NewQLineEdit2()
	kmEntry.SetPlaceholderText("0")
	kmEntry.SetMinimumHeight(30)
	gensetEntry := qt.NewQLineEdit2()
	gensetEntry.SetPlaceholderText("0")
	gensetEntry.SetMinimumHeight(30)
	overnightEntry := qt.NewQLineEdit2()
	overnightEntry.SetPlaceholderText("0")
	overnightEntry.SetMinimumHeight(30)
	reuseEntry := qt.NewQLineEdit2()
	reuseEntry.SetPlaceholderText("0")
	reuseEntry.SetMinimumHeight(30)
	positioningEntry := qt.NewQLineEdit2()
	positioningEntry.SetPlaceholderText("0")
	positioningEntry.SetMinimumHeight(30)

	form.AddRow3("Kilometers traveled (km):", kmEntry.QWidget)
	form.AddRow3("Genset tours:", gensetEntry.QWidget)
	form.AddRow3("Overnights:", overnightEntry.QWidget)
	form.AddRow3("Reuses:", reuseEntry.QWidget)
	form.AddRow3("Positionings:", positioningEntry.QWidget)

	mainLayout.AddLayout(form.QLayout)

	// ----- Results area ------------------------------------------------
	breakdownTitle := qt.NewQLabel3("SALARY BREAKDOWN (EUR)")
	bFont := qt.NewQFont2("Sans Serif")
	bFont.SetBold(true)
	bFont.SetPointSize(12)
	breakdownTitle.SetFont(bFont)
	breakdownTitle.SetAlignment(qt.AlignCenter)
	mainLayout.AddWidget(breakdownTitle.QWidget)

	breakdownLabel := qt.NewQLabel3("")
	breakdownLabel.SetTextInteractionFlags(qt.TextSelectableByMouse)
	monoFont := qt.NewQFont2("monospace")
	monoFont.SetPointSize(11)
	breakdownLabel.SetFont(monoFont)
	breakdownLabel.SetAlignment(qt.AlignCenter)
	mainLayout.AddWidget(breakdownLabel.QWidget)

	mainLayout.AddStretch()

	// ----- TOTAL PAY: two lines, centered, prominent -------------------
	totalCaption := qt.NewQLabel3("TOTAL PAY")
	totalCaptionFont := qt.NewQFont2("Sans Serif")
	totalCaptionFont.SetBold(true)
	totalCaptionFont.SetPointSize(14)
	totalCaption.SetFont(totalCaptionFont)
	totalCaption.SetAlignment(qt.AlignCenter)
	mainLayout.AddWidget(totalCaption.QWidget)

	totalAmount := qt.NewQLabel3("0 EUR")
	totalAmountFont := qt.NewQFont2("Sans Serif")
	totalAmountFont.SetBold(true)
	totalAmountFont.SetPointSize(22)
	totalAmount.SetFont(totalAmountFont)
	totalAmount.SetAlignment(qt.AlignCenter)
	mainLayout.AddWidget(totalAmount.QWidget)

	// ----- Calculation -------------------------------------------------
	parse := func(e *qt.QLineEdit) int64 {
		txt := e.Text()
		if txt == "" {
			return 0
		}
		v, err := strconv.ParseInt(txt, 10, 64)
		if err != nil || v < 0 {
			return 0
		}
		return v
	}

	recalc := func() {
		km := parse(kmEntry)
		gensetTours := parse(gensetEntry)
		overnights := parse(overnightEntry)
		reuses := parse(reuseEntry)
		positionings := parse(positioningEntry)

		kmPay := km * settings.PayPerKmCents
		gensetPay := gensetTours * settings.PayPerGensetTourCents
		overnightPay := overnights * settings.PayPerOvernightCents
		reusePay := reuses * settings.PayPerReuseCents
		positioningPay := positionings * settings.PayPerPositioningCents
		total := settings.BasisPayCents + kmPay + gensetPay +
			overnightPay + reusePay + positioningPay

		breakdownLabel.SetText(fmt.Sprintf(
			"Basis pay:              %10d EUR\n"+
				"Kilometers traveled:    %10d EUR   (km: %d)\n"+
				"Genset tours (%3d):     %10d EUR\n"+
				"Overnights (%3d):       %10d EUR\n"+
				"Reuses (%3d):           %10d EUR\n"+
				"Positionings (%3d):     %10d EUR",
			wholeEuros(settings.BasisPayCents),
			wholeEuros(kmPay), km,
			gensetTours, wholeEuros(gensetPay),
			overnights, wholeEuros(overnightPay),
			reuses, wholeEuros(reusePay),
			positionings, wholeEuros(positioningPay),
		))
		totalAmount.SetText(fmt.Sprintf("%d EUR", wholeEuros(total)))
	}

	kmEntry.OnTextChanged(func(string) { recalc() })
	gensetEntry.OnTextChanged(func(string) { recalc() })
	overnightEntry.OnTextChanged(func(string) { recalc() })
	reuseEntry.OnTextChanged(func(string) { recalc() })
	positioningEntry.OnTextChanged(func(string) { recalc() })

	// ----- Settings action ---------------------------------------------
	actionPrefs.OnTriggered(func() {
		showSettingsDialog(window.QWidget, settings, func(newSettings SalarySettings) {
			settings = newSettings
			saveSettings(settings)
			recalc()
		})
	})

	// ----- Go ----------------------------------------------------------
	recalc()
	window.Show()
	qt.QApplication_Exec()
}
