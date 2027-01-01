package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/mappu/miqt/qt"
)

func TestWindow(t *testing.T) {
	if os.Getenv("QT_QPA_PLATFORM") != "offscreen" {
		t.Skip("set QT_QPA_PLATFORM=offscreen for GUI test")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	qt.NewQApplication(nil)
	dir := t.TempDir()
	h, err := openHistory(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer h.close()
	qs := qt.NewQSettings4(filepath.Join(dir, "test.ini"), qt.QSettings__IniFormat)
	qs.SetValue("payPerKm", qt.NewQVariant7(-1))
	qs.SetValue("basisPay", qt.NewQVariant7(71900))
	a, err := newWindow(h, qs, time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	a.win.Show()
	for i, s := range []string{"10500", "4", "12", "3", "2", "10.25", "10,25", "2550"} {
		a.fields[i].SetText(s)
	}
	if a.total.Text() != "2,609.00 EUR" || !strings.Contains(a.difference.Text(), "-59.00") {
		t.Fatal(a.total.Text(), a.difference.Text())
	}
	if a.amounts[0].Text() != "719.00 EUR" || a.additional.Text() != "1,890.00 EUR" {
		t.Fatal(a.amounts[0].Text(), a.additional.Text())
	}
	a.fields[6].SetText("11.25")
	if a.additional.Text() != "1,889.00 EUR" || a.total.Text() != "2,608.00 EUR" {
		t.Fatal("deduction")
	}
	a.fields[6].SetText("10.25")
	a.save()
	if a.dirty || a.saved.summary().Total != 260900 {
		t.Fatal("save")
	}
	a.month.SetCurrentIndex(1)
	a.navigate()
	if a.current.Counts[0] != 0 || a.current.Received != nil {
		t.Fatal("new month")
	}
	a.month.SetCurrentIndex(0)
	a.navigate()
	if a.current.Counts[0] != 10500 || a.current.Received == nil {
		t.Fatal("reload")
	}
	if err = writePDF(filepath.Join(dir, "salary.pdf"), report(a.name, a.period, a.current)); err != nil {
		t.Fatal(err)
	}
	if tool, err := exec.LookPath("pdftotext"); err == nil {
		output, err := exec.Command(tool, filepath.Join(dir, "salary.pdf"), "-").CombinedOutput()
		if err != nil || !strings.Contains(string(output), "2,609.00") || !strings.Contains(string(output), "-59.00") {
			t.Fatalf("PDF %v: %s", err, output)
		}
	}
	a.win.Close()
	if !qs.Contains("geometry") {
		t.Fatal("geometry")
	}
}
