package main

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"log"
	"os"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"strings"

	"gioui.org/app"
	"gioui.org/font/opentype"
	"gioui.org/gesture"
	"gioui.org/layout"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"gioui.org/x/explorer"

	"jiugongge/fonts"
	"jiugongge/internal/compose"
)

const (
	minCanvas = 64
	maxCanvas = 8192
	maxPhotos = 100
	thumbEdge = 1024
	rowDp     = 72
)

type tone int

const (
	toneInfo tone = iota
	toneOK
	toneErr
)

type settings struct {
	width, height, gutter, quality int
	fit                            compose.Fit
}

type photo struct {
	path  string
	name  string
	thumb image.Image
	op    paint.ImageOp
}

type rowState struct {
	click widget.Clickable
	drag  gesture.Drag
}

type uiMsg struct {
	kind  string
	items []photo
	err   error
	text  string
}

type UI struct {
	win  *app.Window
	expl *explorer.Explorer
	th   *material.Theme

	addBtn, removeBtn, clearBtn widget.Clickable
	upBtn, downBtn              widget.Clickable
	pngBtn, jpgBtn              widget.Clickable
	fit                         widget.Enum

	widthEd, heightEd, gutterEd, qualityEd widget.Editor

	items    []photo
	rows     []rowState
	selected int
	list     widget.List

	dragFrom, dragTo int
	dragY            float32

	settings   settings
	dirty      bool
	preview    image.Image
	previewOp  paint.ImageOp
	hasPreview bool

	inbox      chan uiMsg
	dialogOpen bool

	status     string
	statusTone tone
	formErr    string
}

func main() {
	ui, err := newUI()
	if err != nil {
		log.Fatal(err)
	}
	go func() {
		defer func() {
			if r := recover(); r != nil {
				writeCrash(fmt.Sprintf("%v\n%s", r, debug.Stack()))
			}
		}()
		if err := ui.run(); err != nil {
			writeCrash(err.Error())
			os.Exit(1)
		}
		os.Exit(0)
	}()
	app.Main()
}

func newUI() (*UI, error) {
	faces, err := opentype.ParseCollection(fonts.Regular)
	if err != nil {
		return nil, fmt.Errorf("字体加载失败: %w", err)
	}
	if len(faces) == 0 {
		return nil, errors.New("字体里没有可用字形")
	}
	th := material.NewTheme()
	th.Shaper = text.NewShaper(text.NoSystemFonts(), text.WithCollection(faces))
	th.Face = faces[0].Font.Typeface
	th.TextSize = unit.Sp(16)
	th.Palette = material.Palette{
		Bg:         color.NRGBA{R: 255, G: 255, B: 255, A: 255},
		Fg:         colText,
		ContrastBg: colAccent,
		ContrastFg: color.NRGBA{R: 255, G: 255, B: 255, A: 255},
	}

	ui := &UI{
		win:        new(app.Window),
		th:         th,
		selected:   -1,
		dragFrom:   -1,
		dragTo:     -1,
		inbox:      make(chan uiMsg, 8),
		settings:   settings{width: 3000, height: 3000, gutter: 36, quality: 92, fit: compose.FitCover},
		dirty:      true,
		status:     "添加图片后，右侧会显示九宫格预览。",
		statusTone: toneInfo,
		list:       widget.List{List: layout.List{Axis: layout.Vertical}},
	}
	ui.expl = explorer.NewExplorer(ui.win)
	ui.fit.Value = "cover"
	for _, ed := range []struct {
		e *widget.Editor
		t string
	}{
		{&ui.widthEd, "3000"},
		{&ui.heightEd, "3000"},
		{&ui.gutterEd, "36"},
		{&ui.qualityEd, "92"},
	} {
		ed.e.SingleLine = true
		ed.e.Filter = "0123456789"
		ed.e.MaxLen = 5
		ed.e.SetText(ed.t)
	}
	ui.win.Option(
		app.Title("九宫格拼图"),
		app.Size(unit.Dp(1180), unit.Dp(780)),
		app.MinSize(unit.Dp(980), unit.Dp(680)),
	)
	if len(os.Args) > 1 {
		ui.enqueuePaths(os.Args[1:])
	}
	return ui, nil
}

func (u *UI) enqueuePaths(paths []string) {
	if u.dialogOpen {
		return
	}
	u.dialogOpen = true
	u.setStatus("正在读取图片…", toneInfo)
	have := len(u.items)
	go u.loadPaths(paths, have)
}

func writeCrash(msg string) {
	exe, err := os.Executable()
	dir := "."
	if err == nil {
		dir = filepath.Dir(exe)
	}
	_ = os.WriteFile(filepath.Join(dir, "九宫格拼图-错误日志.txt"), []byte(msg), 0o644)
}

func parseInt(s string, min, max int) (int, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < min || n > max {
		return 0, false
	}
	return n, true
}

func (u *UI) row(i int) *rowState {
	for len(u.rows) <= i {
		u.rows = append(u.rows, rowState{})
	}
	return &u.rows[i]
}

func (u *UI) setStatus(text string, t tone) {
	u.status = text
	u.statusTone = t
}

func (u *UI) syncSettings() {
	w, wok := parseInt(u.widthEd.Text(), minCanvas, maxCanvas)
	h, hok := parseInt(u.heightEd.Text(), minCanvas, maxCanvas)
	g, gok := parseInt(u.gutterEd.Text(), 0, maxCanvas)
	q, qok := parseInt(u.qualityEd.Text(), 1, 100)
	if !wok || !hok || !gok || !qok {
		u.formErr = fmt.Sprintf("请填写整数：宽和高 %d–%d，白间隔 ≥ 0，JPG 质量 1–100。", minCanvas, maxCanvas)
		return
	}
	if g*2 >= w || g*2 >= h {
		u.formErr = "白间隔过大，需要小于宽和高的一半。"
		return
	}
	u.formErr = ""
	fit := compose.FitCover
	if u.fit.Value == "contain" {
		fit = compose.FitContain
	}
	next := settings{width: w, height: h, gutter: g, quality: q, fit: fit}
	if next != u.settings {
		u.settings = next
		u.dirty = true
	}
}

func (u *UI) rebuildPreview() {
	if !u.dirty {
		return
	}
	pw, ph := fitPreview(u.settings.width, u.settings.height, 900)
	g := 0
	if u.settings.width > 0 {
		g = u.settings.gutter * pw / u.settings.width
	}
	if u.settings.gutter > 0 && g < 1 && pw > 32 && ph > 32 {
		g = 1
	}
	if g*2 >= pw || g*2 >= ph {
		g = 0
	}
	n := len(u.items)
	if n > 9 {
		n = 9
	}
	imgs := make([]image.Image, n)
	for i := 0; i < n; i++ {
		imgs[i] = u.items[i].thumb
	}
	img, err := compose.Compose(imgs, compose.Options{
		Width: pw, Height: ph, Gutter: g, Fit: u.settings.fit,
	})
	if err != nil {
		u.setStatus(err.Error(), toneErr)
		u.dirty = false
		return
	}
	u.preview = img
	u.previewOp = paint.NewImageOp(img)
	u.hasPreview = true
	u.dirty = false
}

func fitPreview(w, h, maxEdge int) (int, int) {
	if w < 1 || h < 1 {
		return 16, 16
	}
	if w <= maxEdge && h <= maxEdge {
		return w, h
	}
	if w >= h {
		nh := h * maxEdge / w
		if nh < 1 {
			nh = 1
		}
		return maxEdge, nh
	}
	nw := w * maxEdge / h
	if nw < 1 {
		nw = 1
	}
	return nw, maxEdge
}

func (u *UI) drain() {
	for {
		select {
		case msg := <-u.inbox:
			u.apply(msg)
		default:
			return
		}
	}
}

func (u *UI) apply(msg uiMsg) {
	u.dialogOpen = false
	switch msg.kind {
	case "added":
		u.items = append(u.items, msg.items...)
		if u.selected < 0 && len(u.items) > 0 {
			u.selected = 0
		}
		u.dirty = true
		u.setStatus(msg.text, toneOK)
	case "add-err":
		if errors.Is(msg.err, explorer.ErrUserDecline) {
			u.setStatus("已取消选择。", toneInfo)
			return
		}
		u.setStatus("无法打开文件："+msg.err.Error(), toneErr)
	case "export-ok":
		u.setStatus(msg.text, toneOK)
	case "export-cancel":
		u.setStatus("已取消导出。", toneInfo)
	case "export-err":
		u.setStatus("导出失败："+msg.err.Error(), toneErr)
	}
}

func (u *UI) pickImages() {
	if u.dialogOpen {
		return
	}
	u.dialogOpen = true
	u.setStatus("请选择图片…", toneInfo)
	have := len(u.items)
	go func() {
		files, err := u.expl.ChooseFiles(".jpg", ".jpeg", ".png", ".webp", ".bmp", ".gif")
		if err != nil {
			u.inbox <- uiMsg{kind: "add-err", err: err}
			u.win.Invalidate()
			return
		}
		paths := make([]string, 0, len(files))
		for _, f := range files {
			if n, ok := f.(interface{ Name() string }); ok {
				paths = append(paths, n.Name())
			}
			f.Close()
		}
		u.loadPaths(paths, have)
	}()
}

func (u *UI) loadPaths(paths []string, have int) {
	room := maxPhotos - have
	var added []photo
	var failed []string
	var skipped int
	for _, p := range paths {
		if room <= 0 {
			skipped++
			continue
		}
		if !compose.SupportedExt(p) {
			failed = append(failed, filepath.Base(p))
			continue
		}
		thumb, err := compose.Thumb(p, thumbEdge)
		if err != nil {
			failed = append(failed, filepath.Base(p))
			continue
		}
		added = append(added, photo{path: p, name: filepath.Base(p), thumb: thumb})
		room--
	}
	text := fmt.Sprintf("已加入 %d 张。", len(added))
	if skipped > 0 {
		text += fmt.Sprintf(" 列表最多 %d 张，有 %d 张未加入。", maxPhotos, skipped)
	}
	if len(failed) > 0 {
		show := failed
		if len(show) > 3 {
			show = show[:3]
		}
		text += " 无法读取：" + strings.Join(show, "、")
		if len(failed) > 3 {
			text += fmt.Sprintf(" 等 %d 张", len(failed))
		}
		text += "。"
	}
	if len(added) == 0 && len(failed) == 0 && skipped == 0 {
		text = "没有新的图片。"
	}
	for i := range added {
		added[i].op = paint.NewImageOp(added[i].thumb)
	}
	u.inbox <- uiMsg{kind: "added", items: added, text: text}
	u.win.Invalidate()
}

func (u *UI) removeSelected() {
	if u.dialogOpen {
		return
	}
	if u.selected < 0 || u.selected >= len(u.items) {
		u.setStatus("请先选中一张图片。", toneErr)
		return
	}
	name := u.items[u.selected].name
	u.items = append(u.items[:u.selected], u.items[u.selected+1:]...)
	if u.selected >= len(u.items) {
		u.selected = len(u.items) - 1
	}
	u.dirty = true
	u.setStatus("已从列表移除 "+name+"（原文件还在）。", toneInfo)
}

func (u *UI) clearAll() {
	if u.dialogOpen {
		return
	}
	u.items = nil
	u.selected = -1
	u.dragFrom, u.dragTo = -1, -1
	u.dirty = true
	u.setStatus("已清空列表，原文件未删除。", toneInfo)
}

func (u *UI) nudge(delta int) {
	if u.dialogOpen {
		return
	}
	if u.selected < 0 || u.selected >= len(u.items) {
		u.setStatus("请先选中一张图片。", toneErr)
		return
	}
	to := u.selected + delta
	if to < 0 || to >= len(u.items) {
		return
	}
	u.items = moveItems(u.items, u.selected, to)
	u.selected = to
	u.dirty = true
}

func (u *UI) export(kind string) {
	if u.dialogOpen {
		return
	}
	if u.formErr != "" {
		u.setStatus(u.formErr, toneErr)
		return
	}
	n := len(u.items)
	if n > 9 {
		n = 9
	}
	paths := make([]string, n)
	for i := 0; i < n; i++ {
		paths[i] = u.items[i].path
	}
	opt := compose.Options{
		Width:  u.settings.width,
		Height: u.settings.height,
		Gutter: u.settings.gutter,
		Fit:    u.settings.fit,
	}
	quality := u.settings.quality
	total := len(u.items)
	name := "九宫格.png"
	if kind == "jpg" {
		name = "九宫格.jpg"
	}
	u.dialogOpen = true
	u.setStatus("请选择保存位置…", toneInfo)
	go func() {
		wc, err := u.expl.CreateFile(name)
		if err != nil {
			if errors.Is(err, explorer.ErrUserDecline) {
				u.inbox <- uiMsg{kind: "export-cancel"}
			} else {
				u.inbox <- uiMsg{kind: "export-err", err: err}
			}
			u.win.Invalidate()
			return
		}
		outName := name
		if namer, ok := wc.(interface{ Name() string }); ok && namer.Name() != "" {
			outName = namer.Name()
		}
		format := kind
		if compose.FormatFromName(outName) == "jpg" {
			format = "jpg"
		} else if compose.FormatFromName(outName) == "png" && strings.HasSuffix(strings.ToLower(outName), ".png") {
			format = "png"
		}
		img, err := compose.RenderFiles(paths, opt)
		if err != nil {
			wc.Close()
			u.inbox <- uiMsg{kind: "export-err", err: err}
			u.win.Invalidate()
			return
		}
		if format == "jpg" {
			err = compose.EncodeJPEG(wc, img, quality)
		} else {
			err = compose.EncodePNG(wc, img)
		}
		closeErr := wc.Close()
		if err == nil {
			err = closeErr
		}
		if err != nil {
			u.inbox <- uiMsg{kind: "export-err", err: err}
			u.win.Invalidate()
			return
		}
		label := "PNG"
		if format == "jpg" {
			label = "JPG"
		}
		note := fmt.Sprintf("已导出 %s：%s", label, outName)
		if len(paths) == 0 {
			note += "（当前没有图片，导出的是纯白九宫格）"
		} else if total > 9 {
			note += "（按当前顺序使用了前 9 张）"
		}
		u.inbox <- uiMsg{kind: "export-ok", text: note}
		u.win.Invalidate()
	}()
}
