package compose

import "image"

// Group is a Chinese preset category shown in the UI.
type Group struct {
	ID   string
	Name string
}

// Preset fills rows, columns, size, and gutter. Board presets are not a
// uniform grid: each row lists official pixel sizes, multiplied by Scale.
type Preset struct {
	ID     string
	Group  string
	Name   string
	Detail string
	Rows   int
	Cols   int
	// CellW/CellH are the uniform cell size. Zero means the preset uses Board
	// or leaves the canvas size to the caller.
	CellW, CellH int
	// Canvas mode when true and Board is empty. Otherwise cell size is used.
	UseCanvas  bool
	CanvasW    int
	CanvasH    int
	Gutter     int
	Scale      int
	Board      [][]Span
	CellLabels []string
}

// Groups is the preset category order.
func Groups() []Group {
	return []Group{
		{ID: "custom", Name: "自定义"},
		{ID: "gallery", Name: "主图/附图"},
		{ID: "brand", Name: "品牌故事"},
		{ID: "aplus", Name: "A+"},
		{ID: "premium", Name: "高级A+"},
	}
}

// Presets is every built-in template. Sizes are official minimums or the
// documented product-image range; see README for sources. Scale is only an
// export multiple so AI tools get more pixels. The UI still shows the official size.
func Presets() []Preset {
	return []Preset{
		{
			ID: "custom", Group: "custom", Name: "自定义九宫格",
			Detail: "自行设置行列、整图尺寸或单格尺寸、白间隔。默认 3×3、3000×3000、间隔 36。",
			Rows:   3, Cols: 3, UseCanvas: true, CanvasW: 3000, CanvasH: 3000, Gutter: 36, Scale: 1,
		},
		{
			ID: "gallery-main", Group: "gallery", Name: "主图（单张方图）",
			Detail: "官方：最长边 500–10000 像素，建议大于 1000 才有缩放；主图纯白底 #FFFFFF。推荐输出 2000×2000（在该范围内）。未规定必须是正方形，画廊通常按方图展示。",
			Rows:   1, Cols: 1, CellW: 2000, CellH: 2000, Gutter: 0, Scale: 1,
		},
		{
			ID: "gallery-grid", Group: "gallery", Name: "附图方格（3×3）",
			Detail: "每格 2000×2000，间隔 36。同一套官方像素范围。空格和间隔为纯白，便于切开后做主图或附图。",
			Rows:   3, Cols: 3, CellW: 2000, CellH: 2000, Gutter: 36, Scale: 1,
		},
		board("bs-desktop", "brand", "背景横幅（桌面）", "官方最小 1464×625。", 1, 24, [][]Span{{{1464, 625}}}, []string{"桌面背景 1464×625"}),
		board("bs-mobile", "brand", "背景竖幅（手机）", "官方最小 463×625。", 2, 24, [][]Span{{{463, 625}}}, []string{"手机背景 463×625"}),
		board("bs-focus", "brand", "焦点图", "官方最小 362×453。", 2, 24, [][]Span{{{362, 453}}}, []string{"焦点图 362×453"}),
		board("bs-logo", "brand", "品牌标志", "官方最小 315×145。", 2, 24, [][]Span{{{315, 145}}}, []string{"标志 315×145"}),
		board("bs-four", "brand", "四产品卡", "每张官方最小 166×182，一排四张。", 2, 16, [][]Span{{{166, 182}, {166, 182}, {166, 182}, {166, 182}}}, []string{"产品 166×182", "产品 166×182", "产品 166×182", "产品 166×182"}),
		board("bs-banner-four", "brand", "横幅加四产品", "上：桌面背景 1464×625。下：四张 166×182。按白间隔切开。", 1, 24, [][]Span{{{1464, 625}}, {{166, 182}, {166, 182}, {166, 182}, {166, 182}}}, []string{"桌面背景 1464×625", "产品 166×182", "产品 166×182", "产品 166×182", "产品 166×182"}),
		board("ap-logo", "aplus", "公司标志", "官方最小 600×180。", 2, 24, [][]Span{{{600, 180}}}, []string{"标志 600×180"}),
		board("ap-overlay", "aplus", "图片叠字通栏", "官方最小 970×300。", 2, 24, [][]Span{{{970, 300}}}, []string{"叠字图 970×300"}),
		board("ap-header", "aplus", "标题大图", "官方最小 970×600。", 1, 24, [][]Span{{{970, 600}}}, []string{"标题图 970×600"}),
		board("ap-single", "aplus", "单图 300×300", "官方最小 300×300。单侧图、三图、卖点、参数模块都用这个尺寸。", 2, 24, [][]Span{{{300, 300}}}, []string{"300×300"}),
		board("ap-three", "aplus", "三图一行", "每张官方最小 300×300。", 2, 24, [][]Span{{{300, 300}, {300, 300}, {300, 300}}}, nil),
		board("ap-four", "aplus", "四图一行", "SP-API 写明最小 220×200。较旧的卖家模板 PDF 写成 200×200，这里不用那个数。", 2, 20, [][]Span{{{220, 200}, {220, 200}, {220, 200}, {220, 200}}}, nil),
		board("ap-quad", "aplus", "四图象限", "每张官方最小 135×135，2×2。", 2, 16, [][]Span{{{135, 135}, {135, 135}}, {{135, 135}, {135, 135}}}, nil),
		board("ap-sidebar", "aplus", "主图加侧栏", "主图最小 300×400，侧栏最小 300×175（SP-API）。旧 PDF 把侧栏写成 350×175，这里不用。", 2, 24, [][]Span{{{300, 400}, {300, 175}}}, []string{"主图 300×400", "侧栏 300×175"}),
		board("ap-compare", "aplus", "对比图六列", "每张官方最小 150×300，最多六列。", 2, 16, [][]Span{{{150, 300}, {150, 300}, {150, 300}, {150, 300}, {150, 300}, {150, 300}}}, nil),
		board("ap-banner-four", "aplus", "大图加四图", "上：970×600。下：四张 220×200。按白间隔切开。", 1, 24, [][]Span{{{970, 600}}, {{220, 200}, {220, 200}, {220, 200}, {220, 200}}}, []string{"标题图 970×600", "220×200", "220×200", "220×200", "220×200"}),
		board("pa-full", "premium", "全宽大图（桌面）", "官方最小 1464×600。全图、底图、轮播、热点桌面图都是这个尺寸。", 1, 24, [][]Span{{{1464, 600}}}, []string{"桌面 1464×600"}),
		board("pa-mobile", "premium", "全宽大图（手机）", "官方最小 600×450。", 2, 24, [][]Span{{{600, 450}}}, []string{"手机 600×450"}),
		board("pa-single", "premium", "单图配文", "官方最小 800×600。", 1, 24, [][]Span{{{800, 600}}}, []string{"800×600"}),
		board("pa-dual", "premium", "双图", "每张官方最小 650×350。", 1, 24, [][]Span{{{650, 350}, {650, 350}}}, nil),
		board("pa-four", "premium", "四图一行", "每张官方最小 300×225。", 2, 24, [][]Span{{{300, 225}, {300, 225}, {300, 225}, {300, 225}}}, nil),
		board("pa-banner-four", "premium", "大图加四图", "上：1464×600。下：四张 300×225。按白间隔切开。", 1, 24, [][]Span{{{1464, 600}}, {{300, 225}, {300, 225}, {300, 225}, {300, 225}}}, []string{"全宽 1464×600", "300×225", "300×225", "300×225", "300×225"}),
		board("pa-compare", "premium", "对比轮播图", "桌面官方最小 488×700。", 2, 24, [][]Span{{{488, 700}}}, []string{"488×700"}),
		board("pa-scroll", "premium", "对比滚动四图", "每张官方最小 200×225。模块本身不限定张数，这里排 4 张，改行列会变成均匀格子。", 2, 16, [][]Span{{{200, 225}, {200, 225}, {200, 225}, {200, 225}}}, nil),
	}
}

func board(id, group, name, detail string, scale, gutter int, rows [][]Span, labels []string) Preset {
	r, c := 0, 0
	for _, row := range rows {
		if len(row) == 0 {
			continue
		}
		r++
		if len(row) > c {
			c = len(row)
		}
	}
	if scale < 1 {
		scale = 1
	}
	return Preset{
		ID: id, Group: group, Name: name, Detail: detail,
		Rows: r, Cols: c, Gutter: gutter, Scale: scale, Board: rows, CellLabels: labels,
	}
}

// PresetsIn returns templates for one category, in display order.
func PresetsIn(group string) []Preset {
	var out []Preset
	for _, p := range Presets() {
		if p.Group == group {
			out = append(out, p)
		}
	}
	return out
}

// PresetByID finds a template.
func PresetByID(id string) (Preset, bool) {
	for _, p := range Presets() {
		if p.ID == id {
			return p, true
		}
	}
	return Preset{}, false
}

// Resolve turns the preset plus the caller's gutter and scale into a canvas.
// Scale is ignored for uniform cell-size and canvas presets.
func (p Preset) Resolve(gutter, scale int) (width, height int, cells []image.Rectangle, err error) {
	if gutter < 0 {
		gutter = p.Gutter
	}
	if len(p.Board) > 0 {
		if scale < 1 {
			scale = p.Scale
		}
		return BoardCanvas(p.Board, scale, gutter)
	}
	if p.UseCanvas {
		cells, err = UniformCells(p.Cols, p.Rows, p.CanvasW, p.CanvasH, gutter)
		return p.CanvasW, p.CanvasH, cells, err
	}
	return CellCanvas(p.Cols, p.Rows, p.CellW, p.CellH, gutter)
}
