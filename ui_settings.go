package main

import (
	"fmt"
	"image/color"

	"gioui.org/layout"
	"gioui.org/unit"
	"gioui.org/widget/material"

	"jiugongge/internal/compose"
)

func (u *UI) settingsBody(gtx layout.Context) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(u.groupRow),
		layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
		layout.Rigid(u.templateRow),
		layout.Rigid(layout.Spacer{Height: unit.Dp(6)}.Layout),
		layout.Rigid(u.presetDetail),
		layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
		layout.Rigid(u.numberRow),
		layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
		layout.Rigid(u.sizeRow),
		layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
		layout.Rigid(u.fillRow),
		layout.Rigid(layout.Spacer{Height: unit.Dp(6)}.Layout),
		layout.Rigid(u.hintLine),
		layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
		layout.Rigid(u.folderRow),
	)
}

func (u *UI) groupRow(gtx layout.Context) layout.Dimensions {
	groups := compose.Groups()
	kids := make([]layout.FlexChild, 0, len(groups)*2)
	for i, g := range groups {
		g := g
		if i > 0 {
			kids = append(kids, layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout))
		}
		on := u.groupID == g.ID
		bg, fg := colSkipBg, colText
		if on {
			bg, fg = colAccent, colWhite
		}
		kids = append(kids, layout.Rigid(u.button(u.clicker(u.groupBtns, g.ID), g.Name, bg, fg)))
	}
	return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, kids...)
}

func (u *UI) templateRow(gtx layout.Context) layout.Dimensions {
	presets := compose.PresetsIn(u.groupID)
	gtx.Constraints.Max.Y = gtx.Dp(unit.Dp(44))
	gtx.Constraints.Min.Y = gtx.Constraints.Max.Y
	return material.List(u.th, &u.templateList).Layout(gtx, len(presets), func(gtx layout.Context, i int) layout.Dimensions {
		p := presets[i]
		on := u.active.ID == p.ID
		bg, fg := colSkipBg, colText
		if on {
			bg, fg = colAccentSoft, colAccent
		}
		return layout.Inset{Right: unit.Dp(6)}.Layout(gtx, u.button(u.clicker(u.presetBtns, p.ID), p.Name, bg, fg))
	})
}

func (u *UI) presetDetail(gtx layout.Context) layout.Dimensions {
	text := u.active.Detail
	if text == "" {
		text = "选择一种版式，或自己填行列和尺寸。"
	}
	if u.settings.board {
		text += fmt.Sprintf(" 当前整图 %d×%d。", u.settings.width, u.settings.height)
	}
	l := material.Label(u.th, unit.Sp(13), text)
	l.Color = colMuted
	l.MaxLines = 4
	return l.Layout(gtx)
}

func (u *UI) numberRow(gtx layout.Context) layout.Dimensions {
	kids := []layout.FlexChild{
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return u.field(gtx, "行数", &u.rowsEd) }),
		layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return u.field(gtx, "列数", &u.colsEd) }),
		layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return u.field(gtx, "白间隔", &u.gutterEd) }),
		layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return u.field(gtx, "JPG 质量", &u.qualityEd) }),
	}
	if len(u.active.Board) > 0 {
		kids = append(kids,
			layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return u.field(gtx, "输出倍数", &u.scaleEd) }),
		)
	}
	return layout.Flex{Axis: layout.Horizontal}.Layout(gtx, kids...)
}

func (u *UI) sizeRow(gtx layout.Context) layout.Dimensions {
	radios := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(u.label(unit.Sp(14), colText, "尺寸")),
			layout.Rigid(layout.Spacer{Width: unit.Dp(12)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return material.RadioButton(u.th, &u.sizeMode, "canvas", "按整图宽高").Layout(gtx)
			}),
			layout.Rigid(layout.Spacer{Width: unit.Dp(12)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return material.RadioButton(u.th, &u.sizeMode, "cell", "按单格尺寸").Layout(gtx)
			}),
		)
	})
	if u.settings.board {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			radios,
			layout.Rigid(layout.Spacer{Height: unit.Dp(4)}.Layout),
			layout.Rigid(u.label(unit.Sp(13), color.NRGBA{R: 71, G: 84, B: 103, A: 255}, "这是模块拼版，输出倍数按官方尺寸放大。改行数、列数或尺寸方式后，会改成均匀格子。")),
		)
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		radios,
		layout.Rigid(layout.Spacer{Height: unit.Dp(6)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if u.sizeMode.Value == "cell" {
				return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return u.field(gtx, "单格宽度", &u.cellWEd) }),
					layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return u.field(gtx, "单格高度", &u.cellHEd) }),
					layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
					layout.Flexed(2, func(gtx layout.Context) layout.Dimensions {
						return u.label(unit.Sp(13), colMuted, fmt.Sprintf("整图将是 %d×%d。", u.settings.width, u.settings.height))(gtx)
					}),
				)
			}
			cell := "—"
			if len(u.settings.cells) > 0 {
				c := u.settings.cells[0]
				cell = fmt.Sprintf("约 %d×%d", c.Dx(), c.Dy())
			}
			return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return u.field(gtx, "输出宽度", &u.widthEd) }),
				layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return u.field(gtx, "输出高度", &u.heightEd) }),
				layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
				layout.Flexed(2, func(gtx layout.Context) layout.Dimensions {
					return u.label(unit.Sp(13), colMuted, "单格"+cell+"。")(gtx)
				}),
			)
		}),
	)
}

func (u *UI) fillRow(gtx layout.Context) layout.Dimensions {
	return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(u.label(unit.Sp(14), colText, "填充")),
		layout.Rigid(layout.Spacer{Width: unit.Dp(12)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return material.RadioButton(u.th, &u.fit, "cover", "居中裁剪（铺满格子）").Layout(gtx)
		}),
		layout.Rigid(layout.Spacer{Width: unit.Dp(16)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return material.RadioButton(u.th, &u.fit, "contain", "完整显示（白边）").Layout(gtx)
		}),
	)
}

func (u *UI) folderRow(gtx layout.Context) layout.Dimensions {
	return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return material.CheckBox(u.th, &u.openBox, "导出后打开所在文件夹").Layout(gtx)
		}),
		layout.Rigid(layout.Spacer{Width: unit.Dp(12)}.Layout),
		layout.Rigid(u.button(&u.openFolderBtn, "打开所在文件夹", colSkipBg, colText)),
	)
}

func (u *UI) exportRow(gtx layout.Context) layout.Dimensions {
	return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(u.button(&u.pngBtn, "导出 PNG", colAccent, colWhite)),
		layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
		layout.Rigid(u.button(&u.jpgBtn, "导出 JPG", colAccent, colWhite)),
		layout.Rigid(layout.Spacer{Width: unit.Dp(12)}.Layout),
		layout.Flexed(1, u.statusLabel),
	)
}
