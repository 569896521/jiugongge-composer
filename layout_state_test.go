package main

import (
	"testing"

	"gioui.org/widget"

	"jiugongge/internal/compose"
)

func TestCustomPresetIsThreeByThree(t *testing.T) {
	ui := &UI{
		groupBtns:  map[string]*widget.Clickable{},
		presetBtns: map[string]*widget.Clickable{},
	}
	for _, ed := range []*widget.Editor{&ui.widthEd, &ui.heightEd, &ui.gutterEd, &ui.qualityEd, &ui.rowsEd, &ui.colsEd, &ui.cellWEd, &ui.cellHEd, &ui.scaleEd} {
		ed.SingleLine = true
		ed.Filter = "0123456789"
	}
	ui.qualityEd.SetText("92")
	ui.fit.Value = "cover"
	p, ok := compose.PresetByID("custom")
	if !ok {
		t.Fatal("custom preset")
	}
	ui.applyPreset(p)
	ui.syncSettings()
	if ui.formErr != "" {
		t.Fatal(ui.formErr)
	}
	if ui.settings.width != 3000 || ui.settings.height != 3000 || len(ui.settings.cells) != 9 {
		t.Fatalf("layout %dx%d cells %d", ui.settings.width, ui.settings.height, len(ui.settings.cells))
	}
	if ui.slotN != 9 {
		t.Fatal(ui.slotN)
	}
}
