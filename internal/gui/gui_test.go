// Copyright (c) 2025 - 2027 Matthias Rustler
// Licensed under the MIT License - see LICENSE for details

package gui

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

func TestFirstEntryIsSelectedAfterLoading(t *testing.T) {
	test.NewTempApp(t)

	appData := AppData{fileName: newFileNameLabel(), chunkInfo: widget.NewLabel("")}
	appData.listView = NewListView(&appData)
	appData.topContainer = container.NewStack(appData.listView)
	appData.win = test.NewTempWindow(t, appData.topContainer)

	selected := -1
	onSelected := appData.listView.OnSelected
	appData.listView.OnSelected = func(id widget.ListItemID) {
		selected = id
		onSelected(id)
	}

	// the second pass loads a file while another entry is selected,
	// the third one while the first entry is already selected
	for _, before := range []int{-1, 2, 0} {
		if before >= 0 {
			appData.listView.Select(before)
		}
		selected = -1
		appData.chunkInfo.SetText("")

		readFileName(&appData, "../../tests/test.bsh")

		if selected != 0 || appData.currentListIndex != 0 {
			t.Errorf("Selected before %d: got entry %d, index %d, want 0",
				before, selected, appData.currentListIndex)
		}
		if !strings.HasPrefix(appData.chunkInfo.Text, "Type: ILBM ") {
			t.Errorf("Selected before %d: got info %q", before, appData.chunkInfo.Text)
		}
		if appData.fileName.Text != "test.bsh" {
			t.Errorf("File name: got %q, want test.bsh", appData.fileName.Text)
		}
	}
}
