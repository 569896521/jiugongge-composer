package compose

import (
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"path/filepath"
	"strings"
)

// RenderFiles composes the first nine paths (fewer leaves white cells).
func RenderFiles(paths []string, opt Options) (*image.RGBA, error) {
	cells, err := UniformCells(3, 3, opt.Width, opt.Height, opt.Gutter)
	if err != nil {
		return nil, err
	}
	return RenderCells(paths, opt.Width, opt.Height, cells, opt.Fit)
}

// RenderCells composes paths into an explicit cell layout.
func RenderCells(paths []string, width, height int, cells []image.Rectangle, fit Fit) (*image.RGBA, error) {
	n := len(cells)
	if len(paths) < n {
		n = len(paths)
	}
	imgs := make([]image.Image, n)
	for i := 0; i < n; i++ {
		img, err := Open(paths[i])
		if err != nil {
			return nil, err
		}
		imgs[i] = img
	}
	return ComposeCells(imgs, width, height, cells, fit)
}

// EncodePNG writes a lossless PNG.
func EncodePNG(w io.Writer, img image.Image) error {
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	return enc.Encode(w, img)
}

// EncodeJPEG writes a JPEG at quality 1–100. The canvas is opaque white, so
// no alpha is preserved.
func EncodeJPEG(w io.Writer, img image.Image, quality int) error {
	if quality < 1 {
		quality = 1
	}
	if quality > 100 {
		quality = 100
	}
	return jpeg.Encode(w, img, &jpeg.Options{Quality: quality})
}

// FormatFromName reports "png" or "jpg" from a file name, defaulting to png.
func FormatFromName(name string) string {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".jpg", ".jpeg":
		return "jpg"
	default:
		return "png"
	}
}
