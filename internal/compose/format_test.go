package compose

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestEXIFOrientation6(t *testing.T) {
	img, err := Open(filepath.Join("..", "..", "testdata", "orient6.jpg"))
	if err != nil {
		t.Fatal(err)
	}
	b := img.Bounds()
	if b.Dx() != 40 || b.Dy() != 80 {
		t.Fatalf("oriented bounds %v, want 40x80", b)
	}
	// Left side of the stored JPEG is red. Orientation 6 rotates it to the top.
	if !near(img.At(20, 8), color.NRGBA{R: 255, A: 255}) {
		t.Fatalf("top pixel %v", img.At(20, 8))
	}
	if !near(img.At(20, 70), color.NRGBA{B: 255, A: 255}) {
		t.Fatalf("bottom pixel %v", img.At(20, 70))
	}
}

func TestWebPDecode(t *testing.T) {
	img, err := Open(filepath.Join("..", "..", "testdata", "tiny.webp"))
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != 16 || img.Bounds().Dy() != 10 {
		t.Fatalf("bounds %v", img.Bounds())
	}
	if !near(img.At(1, 1), color.NRGBA{R: 200, G: 10, B: 10, A: 255}) {
		t.Fatalf("pixel %v", img.At(1, 1))
	}
}

func near(got color.Color, want color.NRGBA) bool {
	r, g, b, a := got.RGBA()
	wr, wg, wb, wa := want.RGBA()
	d := func(x, y uint32) uint32 {
		if x > y {
			return x - y
		}
		return y - x
	}
	return d(r, wr) < 0x1800 && d(g, wg) < 0x1800 && d(b, wb) < 0x1800 && d(a, wa) < 0x1800
}

func TestSaveLayouts(t *testing.T) {
	dir := os.Getenv("SAVE_GRID")
	if dir == "" {
		t.Skip()
	}
	colors := []color.NRGBA{
		{R: 220, A: 255}, {G: 180, A: 255}, {B: 210, A: 255},
		{R: 230, G: 180, A: 255}, {R: 180, B: 200, A: 255}, {G: 180, B: 200, A: 255},
		{R: 230, G: 120, A: 255}, {R: 120, G: 80, B: 180, A: 255}, {R: 80, G: 80, B: 80, A: 255},
	}
	imgs := make([]image.Image, 9)
	for i, c := range colors {
		// Different aspect ratios so cover and contain are visible.
		w, h := 60, 40
		if i%2 == 1 {
			w, h = 30, 70
		}
		imgs[i] = solid(w, h, c)
	}
	for _, fit := range []Fit{FitCover, FitContain} {
		img, err := Compose(imgs[:4], Options{Width: 630, Height: 630, Gutter: 30, Fit: fit})
		if err != nil {
			t.Fatal(err)
		}
		name := "cover.png"
		if fit == FitContain {
			name = "contain.png"
		}
		if err := writePNG(filepath.Join(dir, name), img); err != nil {
			t.Fatal(err)
		}
	}
	matches, _ := filepath.Glob("/agent/uploads/*.jpg")
	if len(matches) > 0 {
		img, err := RenderFiles(matches, Options{Width: 1200, Height: 1200, Gutter: 24, Fit: FitCover})
		if err != nil {
			t.Fatal(err)
		}
		if err := writePNG(filepath.Join(dir, "samples.png"), img); err != nil {
			t.Fatal(err)
		}
	}
}

func writePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}
