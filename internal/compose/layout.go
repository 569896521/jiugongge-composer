package compose

import (
	"image"
	"image/draw"
)

// MaxSide is the largest exported width or height, in pixels.
const MaxSide = 8192

// MaxGrid is the largest uniform row or column count.
const MaxGrid = 10

// UniformCells divides a canvas into cols×rows equal cells.
// Leftover pixels go to the last column and last row.
// Gutters sit only between cells. A positive gutter puts an equal-fraction
// cut (k*width/cols) inside a white gutter whenever that cut is an integer.
func UniformCells(cols, rows, width, height, gutter int) ([]image.Rectangle, error) {
	if cols < 1 || rows < 1 || cols > MaxGrid || rows > MaxGrid {
		return nil, ErrGrid
	}
	if width < 16 || height < 16 || width > MaxSide || height > MaxSide {
		return nil, ErrSize
	}
	if gutter < 0 || (cols-1)*gutter >= width || (rows-1)*gutter >= height {
		return nil, ErrGutter
	}
	widths := splitSpan(width, cols, gutter)
	heights := splitSpan(height, rows, gutter)
	cells := make([]image.Rectangle, 0, cols*rows)
	y := 0
	for r := 0; r < rows; r++ {
		x := 0
		for c := 0; c < cols; c++ {
			cells = append(cells, image.Rect(x, y, x+widths[c], y+heights[r]))
			x += widths[c]
			if c+1 < cols {
				x += gutter
			}
		}
		y += heights[r]
		if r+1 < rows {
			y += gutter
		}
	}
	return cells, nil
}

// CellCanvas builds a uniform grid from a cell size. The canvas is
// cols*cellW + (cols-1)*gutter by rows*cellH + (rows-1)*gutter.
func CellCanvas(cols, rows, cellW, cellH, gutter int) (int, int, []image.Rectangle, error) {
	if cellW < 16 || cellH < 16 {
		return 0, 0, nil, ErrSize
	}
	if gutter < 0 {
		return 0, 0, nil, ErrGutter
	}
	if cols < 1 || rows < 1 || cols > MaxGrid || rows > MaxGrid {
		return 0, 0, nil, ErrGrid
	}
	width := cols*cellW + (cols-1)*gutter
	height := rows*cellH + (rows-1)*gutter
	cells, err := UniformCells(cols, rows, width, height, gutter)
	if err != nil {
		return 0, 0, nil, err
	}
	return width, height, cells, nil
}

// Span is one cell's official pixel size before an integer scale is applied.
type Span struct {
	W, H int
}

// BoardCanvas stacks rows of cells. Cells in a row are top-aligned and may
// differ in size. Gutters separate cells in a row and separate rows.
// Shorter rows leave white space on the right.
func BoardCanvas(rows [][]Span, scale, gutter int) (int, int, []image.Rectangle, error) {
	if scale < 1 || scale > 8 {
		return 0, 0, nil, ErrScale
	}
	if gutter < 0 {
		return 0, 0, nil, ErrGutter
	}
	if len(rows) == 0 {
		return 0, 0, nil, ErrGrid
	}
	var cells []image.Rectangle
	y := 0
	maxW := 0
	usedRows := 0
	for _, row := range rows {
		if len(row) == 0 {
			continue
		}
		x := 0
		rowH := 0
		for i, sp := range row {
			if sp.W < 1 || sp.H < 1 {
				return 0, 0, nil, ErrSize
			}
			cw, ch := sp.W*scale, sp.H*scale
			cells = append(cells, image.Rect(x, y, x+cw, y+ch))
			x += cw
			if i+1 < len(row) {
				x += gutter
			}
			if ch > rowH {
				rowH = ch
			}
		}
		if x > maxW {
			maxW = x
		}
		y += rowH
		usedRows++
		if usedRows < countNonEmpty(rows) {
			y += gutter
		}
	}
	if len(cells) == 0 || maxW < 16 || y < 16 || maxW > MaxSide || y > MaxSide {
		return 0, 0, nil, ErrSize
	}
	return maxW, y, cells, nil
}

func countNonEmpty(rows [][]Span) int {
	n := 0
	for _, row := range rows {
		if len(row) > 0 {
			n++
		}
	}
	return n
}

func splitSpan(total, n, gutter int) []int {
	inner := total - (n-1)*gutter
	base, extra := inner/n, inner%n
	out := make([]int, n)
	for i := range out {
		out[i] = base
	}
	out[n-1] += extra
	return out
}

// ComposeCells paints images into cells on a white canvas.
// Images past the last cell are ignored. Missing images leave white cells.
func ComposeCells(images []image.Image, width, height int, cells []image.Rectangle, fit Fit) (*image.RGBA, error) {
	if width < 16 || height < 16 || width > MaxSide || height > MaxSide {
		return nil, ErrSize
	}
	dst := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(dst, dst.Bounds(), &image.Uniform{White}, image.Point{}, draw.Src)
	n := len(cells)
	if len(images) < n {
		n = len(images)
	}
	for i := 0; i < n; i++ {
		if images[i] == nil {
			continue
		}
		blit(dst, cells[i], images[i], fit)
	}
	return dst, nil
}

// ScaleCells maps a layout into a preview that fits in maxEdge pixels.
func ScaleCells(width, height int, cells []image.Rectangle, maxEdge int) (int, int, []image.Rectangle) {
	if width < 1 || height < 1 {
		return 16, 16, nil
	}
	pw, ph := fitEdge(width, height, maxEdge)
	if pw == width && ph == height {
		out := append([]image.Rectangle(nil), cells...)
		return pw, ph, out
	}
	out := make([]image.Rectangle, len(cells))
	for i, c := range cells {
		x0 := c.Min.X * pw / width
		y0 := c.Min.Y * ph / height
		x1 := c.Max.X * pw / width
		y1 := c.Max.Y * ph / height
		if x1 <= x0 {
			x1 = x0 + 1
		}
		if y1 <= y0 {
			y1 = y0 + 1
		}
		if x1 > pw {
			x1 = pw
		}
		if y1 > ph {
			y1 = ph
		}
		out[i] = image.Rect(x0, y0, x1, y1)
	}
	return pw, ph, out
}

func fitEdge(w, h, maxEdge int) (int, int) {
	if w < 1 || h < 1 {
		return 16, 16
	}
	if maxEdge < 16 {
		maxEdge = 16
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

// ColumnIsContent reports whether pixel column x lies inside any cell.
func ColumnIsContent(cells []image.Rectangle, x int) bool {
	for _, c := range cells {
		if x >= c.Min.X && x < c.Max.X {
			return true
		}
	}
	return false
}
