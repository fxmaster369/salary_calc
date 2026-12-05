![Version](https://img.shields.io/badge/version-0.8--alpha-blue)
![Status](https://img.shields.io/badge/status-release%20candidate-orange)
![License](https://img.shields.io/badge/license-MIT-green)
![Platform](https://img.shields.io/badge/platform-Linux%20(KDE%2FWayland)-lightgrey)
# Truck Driver Salary Calculator

**Version 0.81 — Release Candidate**
**Date:** 2026-12-05
**Author:** Todor Andonov — fxvideo@gmail.com

A desktop application for calculating the monthly payment of a truck driver,
based on driven kilometers and additional work items (genset tours, overnights,
reuses, positionings) on top of a fixed basis pay.

The program is written in **Go** and uses the **Qt 6** toolkit through the
[MIQT](https://github.com/mappu/miqt) Go bindings, giving it a native look and
feel on KDE Plasma / Wayland (and X11, and other Qt-based desktops).

---

## Features

- Live calculation as you type — no "Calculate" button needed
- Per-item breakdown of every component of the salary:
  - Basis pay (fixed monthly amount)
  - Kilometers traveled (pay per km)
  - Genset tours
  - Overnights
  - Reuses
  - Positionings
- **Preferences** dialog (`Settings → Preferences...`) to edit all pay rates
  - Pay per km is edited in **cents / km**
  - All other rates are edited in **EUR**
  - "Restore Defaults" button to reset everything
- Persistent settings via `QSettings` (INI file in `~/.config/SalaryCalc/`)
- Enlarged fonts and a prominently displayed **TOTAL PAY** for users with
  reduced vision
- Native Qt About dialog with version, date, author, and contact information

---

## How the program works

Internally, all monetary values are stored **in cents** (`int64`) to avoid
floating-point rounding issues. The UI converts to and from EUR at the
boundary:

- **Storage:** cents (`int64`)
- **EUR spinboxes in Preferences:** `centsToEUR()` on open, `eurToCents()` on save
- **Pay per km:** kept in cents directly (14 cents/km is a natural unit)
- **Display in breakdown:** `wholeEuros()` rounds to the nearest whole euro

The total is computed as:

```
total = basisPay
      + km            * payPerKm
      + gensetTours   * payPerGensetTour
      + overnights    * payPerOvernight
      + reuses        * payPerReuse
      + positionings  * payPerPositioning
```

Default values:

| Parameter            | Default       |
|----------------------|---------------|
| Basis pay            | 719.00 EUR    |
| Pay per km           | 14 cents/km   |
| Genset tour          | 25.00 EUR     |
| Overnight            | 20.00 EUR     |
| Reuse                | 20.00 EUR     |
| Positioning          | 10.00 EUR     |

Settings are saved automatically when you press **OK** in Preferences and
restored on next launch.

---

## Requirements

### Runtime
- A Linux desktop with Qt 6 libraries (KDE Plasma, GNOME with Qt apps,
  or any environment that can run Qt 6 applications)
- Wayland or X11
- KDE Plasma users: the app picks up the system Breeze theme and DPI
  scaling automatically

### Build-time
- **Go 1.21 or newer** — https://go.dev/dl/
- **Qt 6 development packages** with headers and `pkg-config` files
- **GCC** (for CGO — MIQT is a cgo binding)
- **pkg-config**

Install on Arch / EndeavourOS / Manjaro:

```bash
sudo pacman -S --needed go gcc pkg-config qt6-base
```

Install on Debian / Ubuntu / Linux Mint:

```bash
sudo apt install golang-go gcc pkg-config qt6-base-dev
```

Install on Fedora:

```bash
sudo dnf install golang gcc pkgconf qt6-qtbase-devel
```

---

## Building

Clone or copy the sources into a folder, then:

```bash
go mod init salary_calc_gui
go get github.com/mappu/miqt/qt@v0.15.0
go mod tidy
go build -ldflags "-s -w" -o salary_calc_qt salary_calc_qt.go
```

The `-ldflags "-s -w"` options strip symbols and DWARF debug info, shrinking
the binary considerably (typically from ~45 MB to ~15 MB).

The first build is slow (several minutes) because CGO must compile the full
Qt bindings. Subsequent builds are fast — only your Go code is recompiled.

Result: a single self-contained executable, `salary_calc_qt`, with no
runtime interpreter, no Node, no Python, no electron — just Go + Qt.

---

## Running

```bash
./salary_calc_qt
```

It launches natively on **Wayland** under KDE Plasma. To force X11 as a
fallback for troubleshooting:

```bash
QT_QPA_PLATFORM=xcb ./salary_calc_qt
```

To force Wayland explicitly:

```bash
QT_QPA_PLATFORM=wayland ./salary_calc_qt
```

---

## Configuration file location

On Linux with a default `HOME`, settings live at:

```
~/.config/SalaryCalc/SalaryCalc.conf
```

It is an ordinary INI file — you can inspect or hand-edit it:

```ini
[General]
payPerKm=14
basisPay=71900
gensetTour=2500
overnight=2000
reuse=2000
positioning=1000
```

All amounts are in **cents**, even though the UI shows EUR for most fields.
Delete the file to fall back to defaults on next launch.

---

## Project structure

```
salary_calc_qt.go     — single-file application (this is the whole program)
README.md             — this file
go.mod / go.sum       — Go module definition and dependency checksums
```

---

## How this program was created

The project started life as a small **CLI** program written in pure Go, using
`bufio.Scanner` to prompt for inputs and `fmt.Printf` to produce a formatted
pay breakdown. That CLI version is the reference implementation and still
contains the exact same constants and rounding logic that the GUI inherits.

The GUI conversion was then performed with the help of **DeepSeek**
(large language model, https://www.deepseek.com) as a coding assistant. The
human developer (Todor Andonov) directed the transformation step by step:

1. **First iteration — CLI to GUI:** DeepSeek was asked to propose the
   cleanest way to convert the Go CLI to a graphical program on
   EndeavourOS / KDE Plasma / Wayland, ending up with a single executable
   file. The recommendation was **Fyne** (pure Go GUI), and a complete Fyne
   version was produced.

2. **Second iteration — native KDE look:** since the user preferred a more
   native KDE appearance, DeepSeek researched Go bindings for **Qt** and
   recommended **MIQT**, the actively maintained Qt 5/6 binding for Go.
   A full MIQT version was written.

3. **Compilation debugging:** several MIQT API signatures were discovered
   to differ from the earlier handwritten guesses. Each build error was
   resolved iteratively by consulting `go doc` on the installed MIQT
   version:
   - `NewQSettings3` requires `(Format, Scope, string)`
   - `NewQVariant7` accepts `int`, not `int64`
   - `NewQFont2` requires a font family string
   - `AddStretch()` takes no arguments
   - `QWidget` instances do not expose their own `.QWidget` field

4. **Feature additions:** a full Preferences dialog was added with
   persistent storage through `QSettings`, including currency conversion
   (cents ↔ EUR) to keep the internal representation consistent.

5. **Accessibility pass:** fonts were enlarged moderately, and the
   **TOTAL PAY** was split into two centered lines (caption + amount)
   so the number is visually dominant without overwhelming the rest of
   the UI.

All Go and Qt code, all edits, and all compile-error fixes are human-reviewed;
DeepSeek produced drafts and explanations which the developer reviewed and
adjusted before accepting.

---

## Language and libraries used

| Concern                | Choice                                      |
|------------------------|---------------------------------------------|
| Programming language   | **Go** (1.21+)                              |
| GUI toolkit            | **Qt 6** (via MIQT)                         |
| Go ↔ Qt binding        | `github.com/mappu/miqt` v0.15.0             |
| Persistence            | `QSettings` (built into Qt)                 |
| Number formatting      | Go standard library `fmt` / `strconv`       |
| CGO                    | required for MIQT (compiles against Qt)     |
| Platform tested on     | EndeavourOS + KDE Plasma 6 + Wayland        |
| Also runs on           | Any Linux with Qt 6 (X11 or Wayland)        |

---

## Known limitations

- **Whole-euro editing only:** Preferences spinboxes are integer-based.
  This is fine given all current pay components are whole amounts in
  cents — but a rate like `1.375 EUR` cannot be represented without
  switching to `QDoubleSpinBox`.
- **No multi-language UI:** labels are English-only.
- **No install target / desktop file:** the executable is meant to be
  launched from a shell or wrapped in your own `.desktop` file.
- **No automated test suite:** calculations are simple enough that manual
  verification covers them, but tests would be a welcome addition.

---

## Possible future work

- Add `QDoubleSpinBox` for fractional EUR rates if needed
- Package with `fyne package`-equivalent tooling, or a manual
  `.desktop` + icon for KDE application menu
- Add a "Save result" / export-to-PDF option for drivers who want a
  paper trail
- Add translations (Bulgarian would be a natural first target given
  the author's location)
- Add unit tests for `wholeEuros`, `centsToEUR`, `eurToCents`, and the
  full calculation

---

## Contact

**Todor Andonov**
**Email:** fxvideo@gmail.com

Bug reports, suggestions, and pull requests are welcome.

---

*Version 0.81 (Release Candidate) — 2026-12-05*
