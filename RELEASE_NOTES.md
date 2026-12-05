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
