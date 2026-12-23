// Copyright (c) 2025 - 2027 Matthias Rustler
// Licensed under the MIT License - see LICENSE for details

package gui

import (
	"fmt"
	"image/color"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/mattrust/iffmaster/internal/chunks"
	"golang.org/x/text/encoding/charmap"
)

// NewHexTableView creates a new fyne table for the hexadecimal view.
func NewHexTableView(appData *AppData) *widget.Table {
	table := widget.NewTable(
		// Provide the size of the table
		func() (int, int) {
			if len(appData.nodeList) > appData.currentListIndex {
				len := len(appData.nodeList[appData.currentListIndex].Data)
				if len > 0 {
					return len/16 + 1, 16
				}
			}
			return 0, 0
		},

		// Provide the content template
		func() fyne.CanvasObject {
			return widget.NewLabel("AA")
		},

		// Provide the content for a specific cell
		func(i widget.TableCellID, o fyne.CanvasObject) {
			if appData.currentListIndex < len(appData.nodeList) {
				idx := i.Row*16 + i.Col
				if idx < len(appData.nodeList[appData.currentListIndex].Data) {
					o.(*widget.Label).SetText(fmt.Sprintf("%02X",
						appData.nodeList[appData.currentListIndex].Data[idx]))
					return
				}
			}
			o.(*widget.Label).SetText("")
		},
	)

	return table
}

// NewIsoTableView creates a new fyne table for the ISO-8859-1 view.
func NewIsoTableView(appData *AppData) *widget.Table {
	table := widget.NewTable(
		// Provide the size of the table
		func() (int, int) {
			if len(appData.nodeList) > appData.currentListIndex {
				len := len(appData.nodeList[appData.currentListIndex].Data)
				if len > 0 {
					return len/16 + 1, 16
				}
			}
			return 0, 0
		},

		// Provide the content template
		func() fyne.CanvasObject {
			return widget.NewLabel("AA")
		},

		// Provide the content for a specific cell
		func(i widget.TableCellID, o fyne.CanvasObject) {
			if appData.currentListIndex < len(appData.nodeList) {
				idx := i.Row*16 + i.Col
				if idx < len(appData.nodeList[appData.currentListIndex].Data) {
					data := appData.nodeList[appData.currentListIndex].Data[idx]
					o.(*widget.Label).SetText(iso8859ToUtf8Char(data))

					return
				}
			}
			o.(*widget.Label).SetText("")
		},
	)

	return table
}

// colorColumnWidth is the width of the color column in the structure view.
const colorColumnWidth = 60

// NewStructTableView creates a new fyne table for the structure view.
// If the chunk contains colors, a third column shows them as rectangles.
func NewStructTableView(appData *AppData) *widget.Table {
	table := widget.NewTable(
		// Provide the size of the table
		func() (int, int) {
			if len(appData.nodeList) > appData.currentListIndex {
				structure := appData.nodeList[appData.currentListIndex].structure
				if len(structure) > 0 {
					if hasColors(structure) {
						return len(structure), 3
					}
					return len(structure), 2
				}
			}
			return 0, 0
		},

		// Provide the content template. Fyne reuses the cells for any column,
		// so each cell contains both a label and a rectangle.
		func() fyne.CanvasObject {
			rect := canvas.NewRectangle(color.Transparent)
			rect.StrokeWidth = 1
			rect.Hide()
			return container.NewStack(widget.NewLabel("AAAAAAAAAAAAAAAAAAAA"), rect)
		},

		// Provide the content for a specific cell
		func(i widget.TableCellID, o fyne.CanvasObject) {
			cell := o.(*fyne.Container)
			label := cell.Objects[0].(*widget.Label)
			rect := cell.Objects[1].(*canvas.Rectangle)

			text := ""
			var rectColor color.Color
			if appData.currentListIndex < len(appData.nodeList) {
				row := appData.nodeList[appData.currentListIndex].structure[i.Row]
				switch i.Col {
				case 0:
					text = row.Name
				case 1:
					text = row.Value
				case 2:
					rectColor = row.Color
				}
			}

			label.SetText(text)
			if rectColor == nil {
				rect.Hide()
				return
			}
			rect.FillColor = rectColor
			// the border keeps colors visible which are similar to the background
			rect.StrokeColor = theme.Color(theme.ColorNameForeground)
			rect.Show()
			rect.Refresh()
		},
	)
	table.SetColumnWidth(2, colorColumnWidth)

	return table
}

// hasColors returns true if at least one row describes a color.
func hasColors(structure chunks.StructResult) bool {
	return slices.ContainsFunc(structure, func(row chunks.StructRow) bool {
		return row.Color != nil
	})
}

// iso8859ToUtf8Char converts an ISO-8859-1 character to a UTF-8 string.
// Some special characters are converted to escape sequences.
func iso8859ToUtf8Char(isoChar byte) string {
	// handle special characters
	if isoChar == 0 {
		return "\\0"
	} else if isoChar == 9 {
		return "\\t"
	} else if isoChar == 10 {
		return "\\n"
	} else if isoChar == 13 {
		return "\\r"
	} else {
		decoded, err := charmap.ISO8859_1.NewDecoder().Bytes([]byte{isoChar})
		if err != nil {
			return "\\#"
		}
		return string(decoded)
	}
}
