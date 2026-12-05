// Package compose arranges images into a 3×3 grid on a pure-white canvas.
package compose

import (
	"image"
	"image/color"
	"image/draw"
	"math"

	xdraw "golang.org/x/image/draw"
)

// Fit selects how a photo is placed inside its cell.
type Fit int

const (
	// FitCover scales the photo until the cell is full, then center-crops.
	FitCover Fit = iota
	// FitContain scales the photo so the whole picture is visible, letterboxed on white.
	FitContain
)

// Options controls the exported canvas.
type Options struct {
	Width  int
	Height int
	// Gutter is the pure-white separator thickness between cells, in pixels.
	// There is no outer margin: gutters sit only between the nine cells.
	Gutter int
	Fit    Fit
}

// White is #FFFFFF, used for the canvas, empty cells, gutters, and letterbox bars.
var White = color.NRGBA{R: 255, G: 255, B: 255, A: 255}

// Compose draws up to nine images. Slots past the end of images, and nil
// entries, stay solid white. Images after the ninth are ignored.
func Compose(images []image.Image, opt Options) (*image.RGBA, error) {
	cells, err := Cells(opt.Width, opt.Height, opt.Gutter)
	if err != nil {
		return nil, err
	}
	dst := image.NewRGBA(image.Rect(0, 0, opt.Width, opt.Height))
	draw.Draw(dst, dst.Bounds(), &image.Uniform{White}, image.Point{}, draw.Src)
	n := len(images)
	if n > 9 {
		n = 9
	}
	for i := 0; i < n; i++ {
		if images[i] == nil {
			continue
		}
		blit(dst, cells[i], images[i], opt.Fit)
	}
	return dst, nil
}

// Cells returns the nine cell rectangles in row-major order.
// Leftover pixels (when the inner size is not divisible by 3) go to the last
// column and the last row so the cells plus two gutters equal width and height.
func Cells(width, height, gutter int) ([9]image.Rectangle, error) {
	var cells [9]image.Rectangle
	got, err := UniformCells(3, 3, width, height, gutter)
	if err != nil {
		return cells, err
	}
	copy(cells[:], got)
	return cells, nil
}

func blit(dst *image.RGBA, cell image.Rectangle, src image.Image, fit Fit) {
	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	cw, ch := cell.Dx(), cell.Dy()
	if sw < 1 || sh < 1 || cw < 1 || ch < 1 {
		return
	}
	if fit == FitContain {
		dw, dh := containSize(cw, ch, sw, sh)
		ox := cell.Min.X + (cw-dw)/2
		oy := cell.Min.Y + (ch-dh)/2
		dest := image.Rect(ox, oy, ox+dw, oy+dh)
		xdraw.CatmullRom.Scale(dst, dest, src, sb, draw.Over, nil)
		return
	}
	srcRect := coverSource(sb, cw, ch)
	xdraw.CatmullRom.Scale(dst, cell, src, srcRect, draw.Over, nil)
}

func containSize(cw, ch, sw, sh int) (int, int) {
	var dw, dh int
	if cw*sh <= ch*sw {
		dw = cw
		dh = int(math.Round(float64(sh) * float64(cw) / float64(sw)))
		if dh > ch {
			dh = ch
		}
	} else {
		dh = ch
		dw = int(math.Round(float64(sw) * float64(ch) / float64(sh)))
		if dw > cw {
			dw = cw
		}
	}
	if dw < 1 {
		dw = 1
	}
	if dh < 1 {
		dh = 1
	}
	return dw, dh
}

func coverSource(sb image.Rectangle, cw, ch int) image.Rectangle {
	sw, sh := sb.Dx(), sb.Dy()
	var visW, visH int
	if cw*sh >= ch*sw {
		visW = sw
		visH = int(math.Round(float64(sw) * float64(ch) / float64(cw)))
	} else {
		visH = sh
		visW = int(math.Round(float64(sh) * float64(cw) / float64(ch)))
	}
	if visW > sw {
		visW = sw
	}
	if visH > sh {
		visH = sh
	}
	if visW < 1 {
		visW = 1
	}
	if visH < 1 {
		visH = 1
	}
	x := sb.Min.X + (sw-visW)/2
	y := sb.Min.Y + (sh-visH)/2
	return image.Rect(x, y, x+visW, y+visH)
}
