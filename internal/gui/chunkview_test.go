// Copyright (c) 2025 - 2027 Matthias Rustler
// Licensed under the MIT License - see LICENSE for details

package gui

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/mattrust/iffmaster/internal/chunks"
)

func TestStructTableViewColors(t *testing.T) {
	test.NewTempApp(t)

	red := color.NRGBA{R: 255, A: 255}
	appData := AppData{nodeList: []ListEntry{
		{structure: chunks.StructResult{{Name: "Color 0", Value: "255 : 0 : 0", Color: red}}},
		{structure: chunks.StructResult{{Name: "Width", Value: "320"}}},
	}}
	table := NewStructTableView(&appData)

	if _, cols := table.Length(); cols != 3 {
		t.Errorf("Columns with colors: got %d, want 3", cols)
	}

	// use the same cell for all columns, like fyne does when it recycles cells
	cell := table.CreateCell().(*fyne.Container)
	label := cell.Objects[0].(*widget.Label)
	rect := cell.Objects[1].(*canvas.Rectangle)

	table.UpdateCell(widget.TableCellID{Row: 0, Col: 2}, cell)
	if !rect.Visible() || rect.FillColor != red || label.Text != "" {
		t.Errorf("Color cell: got visible %t, color %v, text %q",
			rect.Visible(), rect.FillColor, label.Text)
	}

	table.UpdateCell(widget.TableCellID{Row: 0, Col: 1}, cell)
	if rect.Visible() || label.Text != "255 : 0 : 0" {
		t.Errorf("Value cell: got visible %t, text %q", rect.Visible(), label.Text)
	}

	appData.currentListIndex = 1
	if _, cols := table.Length(); cols != 2 {
		t.Errorf("Columns without colors: got %d, want 2", cols)
	}
}
