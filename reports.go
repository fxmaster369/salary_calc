package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"

	"github.com/mappu/miqt/qt"
)

func writePDF(path, body string) error {
	pdf := qt.NewQPdfWriter(path)
	pdf.SetResolution(96)
	doc := qt.NewQTextDocument()
	font := qt.NewQFont2("monospace")
	font.SetPointSize(10)
	doc.SetDefaultFont(font)
	doc.SetPlainText("TRUCK DRIVER  /  MONTHLY SALARY\n\n" + body)
	doc.Print(pdf.QPagedPaintDevice)
	pdf.Delete()
	doc.Delete()
	font.Delete()
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if !bytes.HasSuffix(bytes.TrimSpace(data), []byte("%%EOF")) {
		return fmt.Errorf("incomplete PDF")
	}
	return nil
}

func export(parent *qt.QWidget, file, filter string, write func(string) error) error {
	path := qt.QFileDialog_GetSaveFileName4(parent, "Export", file, filter)
	if path == "" {
		return nil
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".salary-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if err = f.Close(); err != nil {
		return err
	}
	if err = write(f.Name()); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
