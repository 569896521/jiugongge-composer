package main

import (
	"fmt"
	"image"
	"image/color"

	"gioui.org/app"
	"gioui.org/gesture"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"jiugongge/internal/compose"
)

var (
	colPage       = color.NRGBA{R: 244, G: 246, B: 248, A: 255}
	colCard       = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	colBorder     = color.NRGBA{R: 218, G: 223, B: 230, A: 255}
	colText       = color.NRGBA{R: 31, G: 35, B: 40, A: 255}
	colMuted      = color.NRGBA{R: 102, G: 112, B: 133, A: 255}
	colAccent     = color.NRGBA{R: 37, G: 99, B: 235, A: 255}
	colAccentSoft = color.NRGBA{R: 232, G: 240, B: 254, A: 255}
	colDanger     = color.NRGBA{R: 180, G: 35, B: 24, A: 255}
	colDangerBg   = color.NRGBA{R: 254, G: 236, B: 236, A: 255}
	colOK         = color.NRGBA{R: 18, G: 122, B: 58, A: 255}
	colOKBg       = color.NRGBA{R: 226, G: 245, B: 233, A: 255}
	colSkipBg     = color.NRGBA{R: 242, G: 244, B: 247, A: 255}
	colWell       = color.NRGBA{R: 232, G: 234, B: 237, A: 255}
	colWhite      = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	colLine       = color.NRGBA{R: 37, G: 99, B: 235, A: 255}
)

func (u *UI) run() error {
	var ops op.Ops
	for {
		ev := u.win.Event()
		u.expl.ListenEvents(ev)
		switch ev := ev.(type) {
		case app.DestroyEvent:
			return ev.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, ev)
			u.frame(gtx)
			ev.Frame(gtx.Ops)
		}
	}
}

func (u *UI) frame(gtx layout.Context) {
	u.drain()
	u.syncSettings()
	u.rebuildPreview()
	u.draw(gtx)
	before := u.settings
	u.syncSettings()
	if u.settings != before {
		u.win.Invalidate()
	}
}

func (u *UI) draw(gtx layout.Context) layout.Dimensions {
	// Clicks must be read before Button.Layout, which also drains pointer events.
	u.handleClicks(gtx)
	paint.Fill(gtx.Ops, colPage)
	return layout.UniformInset(unit.Dp(16)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
			layout.Rigid(u.leftPanel),
			layout.Rigid(layout.Spacer{Width: unit.Dp(16)}.Layout),
			layout.Flexed(1, u.rightPanel),
		)
	})
}

func (u *UI) leftPanel(gtx layout.Context) layout.Dimensions {
	w := gtx.Dp(unit.Dp(420))
	gtx.Constraints.Min.X = w
	gtx.Constraints.Max.X = w
	gtx.Constraints.Min.Y = gtx.Constraints.Max.Y
	return u.card(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(unit.Dp(16)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(u.label(unit.Sp(22), colText, "九宫格拼图")),
				layout.Rigid(layout.Spacer{Height: unit.Dp(4)}.Layout),
				layout.Rigid(u.label(unit.Sp(13), colMuted, "把商品图排成 3×3，导出一张大图。")),
				layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(u.button(&u.addBtn, "添加图片", colAccent, colWhite)),
						layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
						layout.Rigid(u.button(&u.removeBtn, "移除", colSkipBg, colText)),
						layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
						layout.Rigid(u.button(&u.clearBtn, "清空", colDangerBg, colDanger)),
					)
				}),
				layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(u.button(&u.upBtn, "上移", colSkipBg, colText)),
						layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
						layout.Rigid(u.button(&u.downBtn, "下移", colSkipBg, colText)),
						layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
						layout.Flexed(1, u.label(unit.Sp(13), colMuted, "或按住「拖」排序")),
					)
				}),
				layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
				layout.Rigid(u.label(unit.Sp(13), colMuted, u.countLine())),
				layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
				layout.Flexed(1, u.photoList),
			)
		})
	})
}

func (u *UI) countLine() string {
	n := len(u.items)
	switch {
	case n == 0:
		return "还没有图片。空格子会是纯白。"
	case n < 9:
		return fmt.Sprintf("已添加 %d 张，空出的 %d 格为纯白 #FFFFFF。", n, 9-n)
	case n == 9:
		return "已添加 9 张，将全部导出。"
	default:
		return fmt.Sprintf("已添加 %d 张。按当前顺序只导出前 9 张，其余不导出。", n)
	}
}

func (u *UI) handleClicks(gtx layout.Context) {
	if u.addBtn.Clicked(gtx) {
		u.pickImages()
	}
	if u.removeBtn.Clicked(gtx) {
		u.removeSelected()
	}
	if u.clearBtn.Clicked(gtx) {
		u.clearAll()
	}
	if u.upBtn.Clicked(gtx) {
		u.nudge(-1)
	}
	if u.downBtn.Clicked(gtx) {
		u.nudge(1)
	}
	if u.pngBtn.Clicked(gtx) {
		u.export("png")
	}
	if u.jpgBtn.Clicked(gtx) {
		u.export("jpg")
	}
}

func (u *UI) photoList(gtx layout.Context) layout.Dimensions {
	if len(u.items) == 0 {
		return u.emptyList(gtx)
	}
	return material.List(u.th, &u.list).Layout(gtx, len(u.items), func(gtx layout.Context, i int) layout.Dimensions {
		return u.photoRow(gtx, i)
	})
}

func (u *UI) emptyList(gtx layout.Context) layout.Dimensions {
	return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(u.label(unit.Sp(15), colText, "点击「添加图片」")),
			layout.Rigid(layout.Spacer{Height: unit.Dp(6)}.Layout),
			layout.Rigid(u.label(unit.Sp(13), colMuted, "支持 jpg、jpeg、png、webp、bmp、gif")),
			layout.Rigid(layout.Spacer{Height: unit.Dp(4)}.Layout),
			layout.Rigid(u.label(unit.Sp(13), colMuted, "可以一次选很多张")),
		)
	})
}

func (u *UI) photoRow(gtx layout.Context, i int) layout.Dimensions {
	row := u.row(i)
	h := gtx.Dp(unit.Dp(rowDp))
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	gtx.Constraints.Min.Y = h
	gtx.Constraints.Max.Y = h
	u.consumeDrag(gtx, i, row, float32(h))
	if row.click.Clicked(gtx) {
		u.selected = i
	}
	bg := colCard
	if i == u.selected {
		bg = colAccentSoft
	}
	return layout.Stack{}.Layout(gtx,
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			rr := gtx.Dp(unit.Dp(8))
			fillRRect(gtx, bg, gtx.Constraints.Min, rr)
			return row.click.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Dimensions{Size: gtx.Constraints.Min}
			})
		}),
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			if u.dragFrom >= 0 && u.dragTo == i && u.dragTo != u.dragFrom {
				bar := image.Rectangle{Max: image.Pt(gtx.Constraints.Max.X, gtx.Dp(unit.Dp(3)))}
				if u.dragTo > u.dragFrom {
					bar = bar.Add(image.Pt(0, h-bar.Dy()))
				}
				stack := clip.Rect(bar).Push(gtx.Ops)
				paint.Fill(gtx.Ops, colLine)
				stack.Pop()
			}
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return u.dragHandle(gtx, i, row)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return u.thumb(gtx, u.items[i])
				}),
				layout.Rigid(layout.Spacer{Width: unit.Dp(10)}.Layout),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = 0
					name := fmt.Sprintf("%d. %s", i+1, u.items[i].name)
					l := material.Label(u.th, unit.Sp(14), name)
					l.Color = colText
					l.MaxLines = 1
					return l.Layout(gtx)
				}),
				layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return u.badge(gtx, i < 9)
				}),
				layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
			)
		}),
	)
}

func (u *UI) consumeDrag(gtx layout.Context, i int, row *rowState, rowH float32) {
	for {
		ev, ok := row.drag.Update(gtx.Metric, gtx.Source, gesture.Vertical)
		if !ok {
			break
		}
		switch ev.Kind {
		case pointer.Press:
			u.dragFrom = i
			u.dragTo = i
			u.dragY = ev.Position.Y
			u.selected = i
		case pointer.Drag:
			if u.dragFrom != i {
				continue
			}
			u.dragTo = dragTarget(u.dragFrom, len(u.items), ev.Position.Y-u.dragY, rowH)
		case pointer.Release, pointer.Cancel:
			if u.dragFrom != i {
				continue
			}
			if u.dragFrom != u.dragTo {
				u.items = moveItems(u.items, u.dragFrom, u.dragTo)
				u.selected = u.dragTo
				u.dirty = true
			}
			u.dragFrom = -1
			u.dragTo = -1
		}
	}
}

func (u *UI) dragHandle(gtx layout.Context, i int, row *rowState) layout.Dimensions {
	w := gtx.Dp(unit.Dp(40))
	h := gtx.Constraints.Max.Y
	if h < 1 {
		h = gtx.Dp(unit.Dp(rowDp))
	}
	size := image.Pt(w, h)
	defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
	bg := color.NRGBA{R: 241, G: 245, B: 249, A: 255}
	if u.dragFrom == i {
		bg = color.NRGBA{R: 219, G: 231, B: 255, A: 255}
	}
	paint.Fill(gtx.Ops, bg)
	row.drag.Add(gtx.Ops)
	cgtx := gtx
	cgtx.Constraints.Min = size
	cgtx.Constraints.Max = size
	layout.Center.Layout(cgtx, func(gtx layout.Context) layout.Dimensions {
		l := material.Label(u.th, unit.Sp(13), "拖")
		l.Color = colAccent
		return l.Layout(gtx)
	})
	return layout.Dimensions{Size: size}
}

func (u *UI) thumb(gtx layout.Context, p photo) layout.Dimensions {
	side := gtx.Dp(unit.Dp(52))
	size := image.Pt(side, side)
	defer clip.RRect{
		Rect: image.Rectangle{Max: size},
		NW:   gtx.Dp(unit.Dp(4)), NE: gtx.Dp(unit.Dp(4)),
		SW: gtx.Dp(unit.Dp(4)), SE: gtx.Dp(unit.Dp(4)),
	}.Push(gtx.Ops).Pop()
	paint.Fill(gtx.Ops, colWhite)
	cgtx := gtx
	cgtx.Constraints.Min = image.Point{}
	cgtx.Constraints.Max = size
	widget.Image{
		Src:      p.op,
		Fit:      widget.Cover,
		Position: layout.Center,
		Scale:    pxScale(gtx),
	}.Layout(cgtx)
	return layout.Dimensions{Size: size}
}

func (u *UI) badge(gtx layout.Context, export bool) layout.Dimensions {
	txt := "不导出"
	bg, fg := colSkipBg, colMuted
	if export {
		txt = "将导出"
		bg, fg = colOKBg, colOK
	}
	macro := op.Record(gtx.Ops)
	dims := layout.Inset{Top: unit.Dp(4), Bottom: unit.Dp(4), Left: unit.Dp(8), Right: unit.Dp(8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		l := material.Label(u.th, unit.Sp(12), txt)
		l.Color = fg
		return l.Layout(gtx)
	})
	call := macro.Stop()
	rr := gtx.Dp(unit.Dp(10))
	fillRRect(gtx, bg, dims.Size, rr)
	call.Add(gtx.Ops)
	return dims
}

func (u *UI) rightPanel(gtx layout.Context) layout.Dimensions {
	gtx.Constraints.Min.Y = gtx.Constraints.Max.Y
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Flexed(1, u.previewCard),
		layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
		layout.Rigid(u.settingsCard),
	)
}

func (u *UI) previewCard(gtx layout.Context) layout.Dimensions {
	return u.card(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(unit.Dp(16)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle, Spacing: layout.SpaceBetween}.Layout(gtx,
						layout.Rigid(u.label(unit.Sp(16), colText, "预览")),
						layout.Rigid(u.label(unit.Sp(13), colMuted, u.previewCaption())),
					)
				}),
				layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
				layout.Flexed(1, u.previewWell),
			)
		})
	})
}

func (u *UI) previewCaption() string {
	mode := "居中裁剪"
	if u.settings.fit == compose.FitContain {
		mode = "完整显示"
	}
	return fmt.Sprintf("输出 %d×%d · 白间隔 %d · %s", u.settings.width, u.settings.height, u.settings.gutter, mode)
}

func (u *UI) previewWell(gtx layout.Context) layout.Dimensions {
	return layout.Stack{}.Layout(gtx,
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			rr := gtx.Dp(unit.Dp(8))
			fillRRect(gtx, colWell, gtx.Constraints.Min, rr)
			return layout.Dimensions{Size: gtx.Constraints.Min}
		}),
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			return layout.UniformInset(unit.Dp(12)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				if !u.hasPreview {
					return layout.Center.Layout(gtx, u.label(unit.Sp(14), colMuted, "预览会显示在这里"))
				}
				return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return widget.Image{
						Src:      u.previewOp,
						Fit:      widget.Contain,
						Position: layout.Center,
						Scale:    pxScale(gtx),
					}.Layout(gtx)
				})
			})
		}),
	)
}

func (u *UI) settingsCard(gtx layout.Context) layout.Dimensions {
	return u.card(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(unit.Dp(16)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							return u.field(gtx, "输出宽度", &u.widthEd)
						}),
						layout.Rigid(layout.Spacer{Width: unit.Dp(12)}.Layout),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							return u.field(gtx, "输出高度", &u.heightEd)
						}),
						layout.Rigid(layout.Spacer{Width: unit.Dp(12)}.Layout),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							return u.field(gtx, "白间隔", &u.gutterEd)
						}),
						layout.Rigid(layout.Spacer{Width: unit.Dp(12)}.Layout),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							return u.field(gtx, "JPG 质量", &u.qualityEd)
						}),
					)
				}),
				layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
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
				}),
				layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
				layout.Rigid(u.hintLine),
				layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(u.button(&u.pngBtn, "导出 PNG", colAccent, colWhite)),
						layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
						layout.Rigid(u.button(&u.jpgBtn, "导出 JPG", colAccent, colWhite)),
						layout.Rigid(layout.Spacer{Width: unit.Dp(12)}.Layout),
						layout.Flexed(1, u.statusLabel),
					)
				}),
			)
		})
	})
}

func (u *UI) hintLine(gtx layout.Context) layout.Dimensions {
	if u.formErr != "" {
		return u.label(unit.Sp(13), colDanger, u.formErr)(gtx)
	}
	msg := "白间隔是格子之间的纯白分隔（#FFFFFF），方便以后把大图切成九张。"
	if u.settings.width%3 == 0 && u.settings.height%3 == 0 {
		msg += " 当前宽高能被 3 整除，等分切片会落在白间隔里。"
	} else {
		msg += " 建议把宽和高设为 3 的倍数，等分切片更整齐。"
	}
	return u.label(unit.Sp(13), colMuted, msg)(gtx)
}

func (u *UI) statusLabel(gtx layout.Context) layout.Dimensions {
	col := colMuted
	switch u.statusTone {
	case toneOK:
		col = colOK
	case toneErr:
		col = colDanger
	}
	l := material.Label(u.th, unit.Sp(13), u.status)
	l.Color = col
	l.MaxLines = 2
	return l.Layout(gtx)
}

func (u *UI) field(gtx layout.Context, name string, ed *widget.Editor) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(u.label(unit.Sp(13), colMuted, name)),
		layout.Rigid(layout.Spacer{Height: unit.Dp(4)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return u.editorBox(gtx, ed)
		}),
	)
}

func (u *UI) editorBox(gtx layout.Context, ed *widget.Editor) layout.Dimensions {
	macro := op.Record(gtx.Ops)
	dims := layout.UniformInset(unit.Dp(8)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		e := material.Editor(u.th, ed, "")
		e.TextSize = unit.Sp(15)
		e.Color = colText
		return e.Layout(gtx)
	})
	call := macro.Stop()
	rr := gtx.Dp(unit.Dp(6))
	// Border: fill border color, then the content sits on top. A 1px ring is
	// approximated by painting the border and letting the inset editor cover the middle.
	fillRRect(gtx, colBorder, dims.Size, rr)
	inner := image.Rectangle{Max: dims.Size}.Inset(gtx.Dp(unit.Dp(1)))
	defer clip.RRect{
		Rect: inner,
		NW:   rr, NE: rr, SW: rr, SE: rr,
	}.Push(gtx.Ops).Pop()
	paint.Fill(gtx.Ops, colWhite)
	call.Add(gtx.Ops)
	return dims
}

func (u *UI) button(click *widget.Clickable, txt string, bg, fg color.NRGBA) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		if u.dialogOpen {
			gtx = gtx.Disabled()
		}
		b := material.Button(u.th, click, txt)
		b.Background = bg
		b.Color = fg
		b.TextSize = unit.Sp(14)
		b.CornerRadius = 6
		b.Inset = layout.Inset{Top: unit.Dp(8), Bottom: unit.Dp(8), Left: unit.Dp(12), Right: unit.Dp(12)}
		return b.Layout(gtx)
	}
}

func (u *UI) label(size unit.Sp, col color.NRGBA, txt string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		l := material.Label(u.th, size, txt)
		l.Color = col
		return l.Layout(gtx)
	}
}

func (u *UI) card(gtx layout.Context, w layout.Widget) layout.Dimensions {
	macro := op.Record(gtx.Ops)
	dims := w(gtx)
	call := macro.Stop()
	rr := gtx.Dp(unit.Dp(12))
	fillRRect(gtx, colCard, dims.Size, rr)
	// Hairline border.
	defer clip.RRect{
		Rect: image.Rectangle{Max: dims.Size},
		NW:   rr, NE: rr, SW: rr, SE: rr,
	}.Push(gtx.Ops).Pop()
	paint.Fill(gtx.Ops, colBorder)
	inner := image.Rectangle{Max: dims.Size}.Inset(gtx.Dp(unit.Dp(1)))
	innerRR := rr - gtx.Dp(unit.Dp(1))
	if innerRR < 0 {
		innerRR = 0
	}
	stack := clip.RRect{Rect: inner, NW: innerRR, NE: innerRR, SW: innerRR, SE: innerRR}.Push(gtx.Ops)
	paint.Fill(gtx.Ops, colCard)
	stack.Pop()
	call.Add(gtx.Ops)
	return dims
}

func fillRRect(gtx layout.Context, col color.NRGBA, size image.Point, radius int) {
	if size.X < 1 || size.Y < 1 {
		return
	}
	defer clip.RRect{
		Rect: image.Rectangle{Max: size},
		NW:   radius, NE: radius, SW: radius, SE: radius,
	}.Push(gtx.Ops).Pop()
	paint.Fill(gtx.Ops, col)
}

func pxScale(gtx layout.Context) float32 {
	if gtx.Metric.PxPerDp == 0 {
		return 1
	}
	return 1 / gtx.Metric.PxPerDp
}
