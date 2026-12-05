package compose

import (
	"bytes"
	"image"
	"image/draw"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"strings"

	"github.com/rwcarlsen/goexif/exif"
	_ "golang.org/x/image/bmp"
	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

// SupportedExt reports whether path has a format this app imports.
func SupportedExt(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".jpg", ".jpeg", ".png", ".webp", ".bmp", ".gif":
		return true
	default:
		return false
	}
}

// Open decodes the image at path and applies JPEG/WebP EXIF orientation.
// GIF files contribute their first frame only.
func Open(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, format, err := image.Decode(f)
	if err != nil {
		return nil, err
	}
	if format == "jpeg" || format == "webp" {
		if oriented, oerr := applyFileOrientation(path, img); oerr == nil && oriented != nil {
			img = oriented
		}
	}
	return img, nil
}

// Thumb decodes path and downscales so the longer edge is at most maxEdge.
func Thumb(path string, maxEdge int) (image.Image, error) {
	img, err := Open(path)
	if err != nil {
		return nil, err
	}
	return FitMaxEdge(img, maxEdge), nil
}

// FitMaxEdge returns img unchanged when it already fits, otherwise a
// high-quality downscale that preserves aspect ratio.
func FitMaxEdge(img image.Image, maxEdge int) image.Image {
	if img == nil || maxEdge < 1 {
		return img
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= maxEdge && h <= maxEdge {
		return img
	}
	var nw, nh int
	if w >= h {
		nw = maxEdge
		nh = h * maxEdge / w
	} else {
		nh = maxEdge
		nw = w * maxEdge / h
	}
	if nw < 1 {
		nw = 1
	}
	if nh < 1 {
		nh = 1
	}
	dst := image.NewNRGBA(image.Rect(0, 0, nw, nh))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), img, b, draw.Over, nil)
	return dst
}

func applyFileOrientation(path string, img image.Image) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	// goexif only understands JPEG APP1. WebP EXIF is ignored on failure.
	x, err := exif.Decode(f)
	if err != nil {
		return img, nil
	}
	tag, err := x.Get(exif.Orientation)
	if err != nil {
		return img, nil
	}
	orient, err := tag.Int(0)
	if err != nil {
		return img, nil
	}
	return applyOrientation(img, orient), nil
}

func applyOrientation(src image.Image, orientation int) image.Image {
	switch orientation {
	case 2:
		return flipH(src)
	case 3:
		return rotate180(src)
	case 4:
		return flipV(src)
	case 5:
		return rotate90CW(flipH(src))
	case 6:
		return rotate90CW(src)
	case 7:
		return rotate90CW(flipV(src))
	case 8:
		return rotate90CCW(src)
	default:
		return src
	}
}

func toNRGBA(src image.Image) *image.NRGBA {
	if d, ok := src.(*image.NRGBA); ok {
		return d
	}
	b := src.Bounds()
	dst := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Bounds(), src, b.Min, draw.Src)
	return dst
}

func flipH(src image.Image) *image.NRGBA {
	s := toNRGBA(src)
	b := s.Bounds()
	w, h := b.Dx(), b.Dy()
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dst.SetNRGBA(x, y, s.NRGBAAt(b.Min.X+w-1-x, b.Min.Y+y))
		}
	}
	return dst
}

func flipV(src image.Image) *image.NRGBA {
	s := toNRGBA(src)
	b := s.Bounds()
	w, h := b.Dx(), b.Dy()
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		copy(dst.Pix[y*dst.Stride:y*dst.Stride+w*4], s.Pix[(b.Min.Y+h-1-y)*s.Stride+b.Min.X*4:(b.Min.Y+h-1-y)*s.Stride+b.Min.X*4+w*4])
	}
	return dst
}

func rotate180(src image.Image) *image.NRGBA {
	return flipV(flipH(src))
}

func rotate90CW(src image.Image) *image.NRGBA {
	s := toNRGBA(src)
	b := s.Bounds()
	w, h := b.Dx(), b.Dy()
	dst := image.NewNRGBA(image.Rect(0, 0, h, w))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dst.SetNRGBA(h-1-y, x, s.NRGBAAt(b.Min.X+x, b.Min.Y+y))
		}
	}
	return dst
}

func rotate90CCW(src image.Image) *image.NRGBA {
	s := toNRGBA(src)
	b := s.Bounds()
	w, h := b.Dx(), b.Dy()
	dst := image.NewNRGBA(image.Rect(0, 0, h, w))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dst.SetNRGBA(y, w-1-x, s.NRGBAAt(b.Min.X+x, b.Min.Y+y))
		}
	}
	return dst
}

// DecodeBytes decodes an in-memory image (used by tests and clipboard-less imports).
func DecodeBytes(data []byte) (image.Image, string, error) {
	return image.Decode(bytes.NewReader(data))
}
