## Truck Driver Salary Calculator — v0.92-beta · 2027-01-01

- Credited OpenAI Codex for AI coding assistance in the About dialog and README.

## Truck Driver Salary Calculator — v0.91-beta · 2027-01-01

- Moved basis pay to the monthly summary above additional pay and total.
- Additional pay includes bonuses and subtracts deductions.

## Truck Driver Salary Calculator — v0.90-beta · 2027-01-01

- Split calculation, storage, reports and Qt views into separate Go files.
- Added bounded inputs, tests, native layouts, shortcuts, saved geometry and optional cents.
- Added bonuses, deductions, received pay, differences and effective pay per km.
- Added local SQLite employer profiles and monthly snapshots with historical rates.
- Added clipboard reports, monthly PDF, annual CSV, totals and a monthly bar chart.
- English only. Build with `go build -o salary_calc_qt .` and install SQLite alongside Qt 5.

## Truck Driver Salary Calculator — v0.81-alpha

**Release candidate.**

A Go + Qt (MIQT) desktop application for calculating a truck driver's
monthly pay from driven kilometers plus genset tours, overnights, reuses,
and positionings, on top of a fixed basis pay.

### Features
- Live recalculation as you type
- Preferences dialog with persistent settings (QSettings)
- Native Qt look & feel on KDE Plasma / Wayland
- Enlarged fonts and a prominently displayed TOTAL PAY for accessibility
- Single self-contained executable

### Requirements
- Go 1.21+ (build time only)
- Qt 6 development packages (`qt6-base` on Arch, `qt6-base-dev` on Debian)
- GCC, pkg-config

### Build
```bash
git clone https://github.com/<you>/salary_calc.git
cd salary_calc
go mod tidy
go build -ldflags "-s -w" -o salary_calc_qt salary_calc_qt.go
./salary_calc_qt
