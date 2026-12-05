package main

import (
	"strconv"

	"gioui.org/widget"

	"jiugongge/internal/compose"
	"jiugongge/internal/prefs"
)

func (u *UI) clicker(m map[string]*widget.Clickable, id string) *widget.Clickable {
	if m[id] == nil {
		m[id] = new(widget.Clickable)
	}
	return m[id]
}

func (u *UI) applyPreset(p compose.Preset) {
	u.active = p
	u.groupID = p.Group
	u.rowsEd.SetText(strconv.Itoa(p.Rows))
	u.colsEd.SetText(strconv.Itoa(p.Cols))
	gutter := p.Gutter
	if gutter < 0 {
		gutter = 0
	}
	u.gutterEd.SetText(strconv.Itoa(gutter))
	scale := p.Scale
	if scale < 1 {
		scale = 1
	}
	u.scaleEd.SetText(strconv.Itoa(scale))
	if len(p.Board) > 0 {
		u.sizeMode.Value = "board"
		if w, h, cells, err := p.Resolve(gutter, scale); err == nil {
			u.widthEd.SetText(strconv.Itoa(w))
			u.heightEd.SetText(strconv.Itoa(h))
			if len(cells) > 0 {
				u.cellWEd.SetText(strconv.Itoa(cells[0].Dx()))
				u.cellHEd.SetText(strconv.Itoa(cells[0].Dy()))
			}
		}
	} else if p.UseCanvas {
		u.sizeMode.Value = "canvas"
		u.widthEd.SetText(strconv.Itoa(p.CanvasW))
		u.heightEd.SetText(strconv.Itoa(p.CanvasH))
		if u.cellWEd.Text() == "" {
			u.cellWEd.SetText("1000")
			u.cellHEd.SetText("1000")
		}
	} else {
		u.sizeMode.Value = "cell"
		u.cellWEd.SetText(strconv.Itoa(p.CellW))
		u.cellHEd.SetText(strconv.Itoa(p.CellH))
	}
	u.snapRows = u.rowsEd.Text()
	u.snapCols = u.colsEd.Text()
	u.snapMode = u.sizeMode.Value
	u.dirty = true
}

func (u *UI) savePrefs() {
	if u.prefsPath == "" {
		return
	}
	_ = prefs.Save(u.prefsPath, u.prefs)
}

func (u *UI) openLastFolder() {
	if u.prefs.LastOutput == "" {
		u.setStatus("还没有导出过，没有可打开的文件夹。", toneErr)
		return
	}
	if err := prefs.OpenFolder(u.prefs.LastOutput); err != nil {
		u.setStatus("导出位置："+u.prefs.LastOutput+"。"+err.Error(), toneInfo)
		return
	}
	u.setStatus("已打开文件夹："+u.prefs.LastOutput, toneOK)
}
