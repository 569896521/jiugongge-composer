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
	"jiugongge/internal/prefs"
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
	rows, cols                     int
	fit                            compose.Fit
	cells                          []image.Rectangle
	preset                         string
	board                          bool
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
	path  string
}

type UI struct {
	win  *app.Window
	expl *explorer.Explorer
	th   *material.Theme

	addBtn, removeBtn, clearBtn widget.Clickable
	upBtn, downBtn              widget.Clickable
	pngBtn, jpgBtn              widget.Clickable
	openFolderBtn               widget.Clickable
	fit                         widget.Enum
	sizeMode                    widget.Enum
	openBox                     widget.Bool

	widthEd, heightEd, gutterEd, qualityEd    widget.Editor
	rowsEd, colsEd, cellWEd, cellHEd, scaleEd widget.Editor

	groupBtns    map[string]*widget.Clickable
	presetBtns   map[string]*widget.Clickable
	templateList widget.List
	settingsList widget.List

	groupID                      string
	active                       compose.Preset
	snapRows, snapCols, snapMode string
	prefs                        prefs.Prefs
	prefsPath                    string

	items    []photo
	rows     []rowState
	selected int
	list     widget.List

	dragFrom, dragTo int
	dragY            float32

	settings   settings
	slotN      int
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
	ui.sizeMode.Value = "canvas"
	ui.groupBtns = map[string]*widget.Clickable{}
	ui.presetBtns = map[string]*widget.Clickable{}
	ui.templateList.Axis = layout.Horizontal
	ui.settingsList.Axis = layout.Vertical
	ui.prefs = prefs.Default()
	if path, err := prefs.File(); err == nil {
		ui.prefsPath = path
		if loaded, lerr := prefs.Load(path); lerr == nil {
			ui.prefs = loaded
		}
	}
	ui.openBox.Value = ui.prefs.OpenAfterExport
	for _, ed := range []*widget.Editor{&ui.widthEd, &ui.heightEd, &ui.gutterEd, &ui.qualityEd, &ui.rowsEd, &ui.colsEd, &ui.cellWEd, &ui.cellHEd, &ui.scaleEd} {
		ed.SingleLine = true
		ed.Filter = "0123456789"
		ed.MaxLen = 5
	}
	ui.qualityEd.SetText("92")
	if p, ok := compose.PresetByID("custom"); ok {
		ui.applyPreset(p)
	}
	ui.syncSettings()
	ui.win.Option(
		app.Title("九宫格拼图"),
		app.Size(unit.Dp(1240), unit.Dp(860)),
		app.MinSize(unit.Dp(1080), unit.Dp(760)),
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
	rows, rok := parseInt(u.rowsEd.Text(), 1, compose.MaxGrid)
	cols, cok := parseInt(u.colsEd.Text(), 1, compose.MaxGrid)
	g, gok := parseInt(u.gutterEd.Text(), 0, compose.MaxSide)
	q, qok := parseInt(u.qualityEd.Text(), 1, 100)
	scale, sok := parseInt(u.scaleEd.Text(), 1, 8)
	if !rok || !cok || !gok || !qok || !sok {
		u.formErr = "请填写整数：行列 1–10，白间隔 ≥ 0，倍数 1–8，JPG 质量 1–100。"
		return
	}
	useBoard := len(u.active.Board) > 0 &&
		u.rowsEd.Text() == u.snapRows &&
		u.colsEd.Text() == u.snapCols &&
		u.sizeMode.Value == u.snapMode
	var (
		width, height int
		cells         []image.Rectangle
		err           error
	)
	if useBoard {
		width, height, cells, err = compose.BoardCanvas(u.active.Board, scale, g)
	} else if u.sizeMode.Value == "cell" {
		cw, cwok := parseInt(u.cellWEd.Text(), 16, compose.MaxSide)
		ch, chok := parseInt(u.cellHEd.Text(), 16, compose.MaxSide)
		if !cwok || !chok {
			u.formErr = "单格宽高需为 16–8192 的整数。"
			return
		}
		width, height, cells, err = compose.CellCanvas(cols, rows, cw, ch, g)
	} else {
		var wok, hok bool
		width, wok = parseInt(u.widthEd.Text(), minCanvas, compose.MaxSide)
		height, hok = parseInt(u.heightEd.Text(), minCanvas, compose.MaxSide)
		if !wok || !hok {
			u.formErr = fmt.Sprintf("整图宽高需为 %d–%d 的整数。", minCanvas, compose.MaxSide)
			return
		}
		cells, err = compose.UniformCells(cols, rows, width, height, g)
	}
	if err != nil {
		u.formErr = err.Error()
		return
	}
	u.formErr = ""
	fit := compose.FitCover
	if u.fit.Value == "contain" {
		fit = compose.FitContain
	}
	next := settings{
		width: width, height: height, gutter: g, quality: q,
		rows: rows, cols: cols, fit: fit, cells: cells,
		preset: u.active.Name, board: useBoard,
	}
	if settingsKey(u.settings) != settingsKey(next) {
		u.settings = next
		u.slotN = len(cells)
		u.dirty = true
	}
}

func settingsKey(s settings) string {
	b := fmt.Sprintf("%d|%d|%d|%d|%d|%d|%t|%s", s.width, s.height, s.gutter, s.quality, int(s.fit), len(s.cells), s.board, s.preset)
	for _, c := range s.cells {
		b += fmt.Sprintf("/%d,%d,%d,%d", c.Min.X, c.Min.Y, c.Max.X, c.Max.Y)
	}
	return b
}

func (u *UI) rebuildPreview() {
	if !u.dirty {
		return
	}
	pw, ph, cells := compose.ScaleCells(u.settings.width, u.settings.height, u.settings.cells, 900)
	n := len(cells)
	if len(u.items) < n {
		n = len(u.items)
	}
	imgs := make([]image.Image, n)
	for i := 0; i < n; i++ {
		imgs[i] = u.items[i].thumb
	}
	img, err := compose.ComposeCells(imgs, pw, ph, cells, u.settings.fit)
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
		if msg.path != "" {
			u.prefs.LastOutput = msg.path
			u.savePrefs()
		}
		u.setStatus(msg.text, toneOK)
		if u.prefs.OpenAfterExport && msg.path != "" {
			if err := prefs.OpenFolder(msg.path); err != nil && !errors.Is(err, prefs.ErrExplorerUnavailable) {
				u.setStatus(msg.text+" 但没能打开文件夹："+err.Error(), toneErr)
			}
		}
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
	n := len(u.settings.cells)
	if len(u.items) < n {
		n = len(u.items)
	}
	paths := make([]string, n)
	for i := 0; i < n; i++ {
		paths[i] = u.items[i].path
	}
	cells := append([]image.Rectangle(nil), u.settings.cells...)
	width, height := u.settings.width, u.settings.height
	fit := u.settings.fit
	quality := u.settings.quality
	total := len(u.items)
	slots := len(u.settings.cells)
	name := "拼图.png"
	if kind == "jpg" {
		name = "拼图.jpg"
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
		img, err := compose.RenderCells(paths, width, height, cells, fit)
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
			note += "（当前没有图片，导出的是纯白画布）"
		} else if total > slots {
			note += fmt.Sprintf("（按当前顺序使用了前 %d 张）", slots)
		}
		u.inbox <- uiMsg{kind: "export-ok", text: note, path: outName}
		u.win.Invalidate()
	}()
}
