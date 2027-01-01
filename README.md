# Truck Driver Salary Calculator · 0.91-beta

English-language Linux desktop calculator. Built with Go,
MIQT v0.15.0, Qt 5 Widgets and SQLite. Uses the desktop's Qt style and palette.
Light and dark appearance follow the installed Qt theme.

Todor Andonov developed this project with AI coding assistance from OpenAI Codex.

## Build and run

Install Go 1.27.4 or newer, a C/C++ compiler, pkg-config, Qt 5 Widgets and SQLite
development files. On Arch the packages are go, base-devel, qt5-base and sqlite.
The first build compiles MIQT and may take several minutes.

```sh
pkg-config --modversion Qt5Widgets sqlite3
go test ./...
QT_QPA_PLATFORM=offscreen go test -count=1 ./...
go build -o salary_calc_qt .
./salary_calc_qt
```

Build the entire directory. The old single-file build command no longer works.
Runtime requires Qt 5 Widgets, the desktop platform plugin and SQLite.

## Monthly pay

Choose an employer, year and month. New employers start with the original rates.
Use Rates to edit them or restore defaults. The default formula in EUR is

    719 + 0.14 × km + 25 × genset tours + 20 × overnights
        + 20 × reuses + 10 × positionings + bonus − deduction

The monthly summary shows basis pay, additional pay and total on separate rows.
Additional pay includes all work items and bonuses minus deductions.

Enter whole kilometers and counts up to 9,999,999. Adjustments and received pay
accept up to seven digits and two decimals with a dot or comma. Omit grouping
separators when typing. Leave received pay blank until known. Zero means an
actual payment of zero. Difference equals received minus expected. Effective pay
divides expected pay including adjustments by distance and is blank at zero km.

The calculator uses integer cents. Show cents affects the display only.
Whole euros round halves away from zero. PDF, clipboard and CSV retain cents.
Rates use whole EUR except for kilometers, which use cents.

Save month stores one snapshot per employer and month, including the rates.
Saving again asks before replacing it. Editing employer rates leaves old
months intact unless you explicitly apply and save them. Clear all starts a
blank calculation with current employer rates. Reload restores the saved
month. Switching months, years, employers or closing prompts for unsaved edits.

## Annual history and exports

Click a month in Annual history to open it. Bars show absolute expected pay
relative to the biggest magnitude in that year. The signed figures appear
beside the bars. Totals and CSV cover saved months for the selected employer
and year. The difference total covers only months with a recorded payment.
Copy and PDF use the current monthly form including unsaved edits.
CSV uses UTF-8, commas between columns and decimal points.

| Action | Shortcut |
| --- | --- |
| New employer | Ctrl+N |
| Employer rates | Ctrl+, |
| Clear monthly form | Ctrl+L |
| Reload month | Ctrl+R |
| Save month | Ctrl+S |
| Copy monthly report | Ctrl+Shift+C |
| Monthly PDF | Ctrl+P |
| Annual CSV on history tab | Ctrl+E |
| About | F1 |

## Local data and upgrades

The first run imports valid 0.81 QSettings rates into Default and falls back
to defaults for invalid entries. Qt retains window geometry, last employer
and the cents option in user settings. Window placement depends on the compositor.
History and employer rates live in `$XDG_DATA_HOME/SalaryCalc/salary.sqlite3`
(default `~/.local/share/SalaryCalc/salary.sqlite3`). Close the app before
copying this file for backup. The database and exported reports are unencrypted.
Use one running instance when editing records.
