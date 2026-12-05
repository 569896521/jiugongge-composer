package compose

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/image/bmp"
)

func solid(w, h int, c color.NRGBA) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetNRGBA(x, y, c)
		}
	}
	return img
}

func nrgbaAt(img image.Image, x, y int) color.NRGBA {
	r, g, b, a := img.At(x, y).RGBA()
	return color.NRGBA{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8), uint8(a >> 8)}
}

func mustNear(t *testing.T, got color.Color, want color.NRGBA) {
	t.Helper()
	r, g, b, a := got.RGBA()
	wr, wg, wb, wa := want.RGBA()
	d := func(a, b uint32) uint32 {
		if a > b {
			return a - b
		}
		return b - a
	}
	if d(r, wr) > 0x200 || d(g, wg) > 0x200 || d(b, wb) > 0x200 || d(a, wa) > 0x200 {
		t.Fatalf("color got %v want %v", got, want)
	}
}

func TestComposeEmptyIsWhite(t *testing.T) {
	img, err := Compose(nil, Options{Width: 90, Height: 90, Gutter: 6, Fit: FitCover})
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != 90 || img.Bounds().Dy() != 90 {
		t.Fatalf("size %v", img.Bounds())
	}
	for y := 0; y < 90; y++ {
		for x := 0; x < 90; x++ {
			if nrgbaAt(img, x, y) != White {
				t.Fatalf("pixel %d,%d = %v", x, y, img.At(x, y))
			}
		}
	}
}

func TestGutterIsPureWhiteAndCellsFilled(t *testing.T) {
	red := solid(20, 20, color.NRGBA{R: 255, A: 255})
	blue := solid(40, 10, color.NRGBA{B: 255, A: 255})
	imgs := []image.Image{red, blue}
	const w, h, g = 96, 96, 6
	img, err := Compose(imgs, Options{Width: w, Height: h, Gutter: g, Fit: FitCover})
	if err != nil {
		t.Fatal(err)
	}
	cells, err := Cells(w, h, g)
	if err != nil {
		t.Fatal(err)
	}
	// Gutters between col0 and col1 sit at x = cell0.Max.X .. cell1.Min.X.
	for x := cells[0].Max.X; x < cells[1].Min.X; x++ {
		for y := 0; y < h; y++ {
			if nrgbaAt(img, x, y) != White {
				t.Fatalf("vertical gutter %d,%d = %v", x, y, img.At(x, y))
			}
		}
	}
	for y := cells[0].Max.Y; y < cells[3].Min.Y; y++ {
		for x := 0; x < w; x++ {
			if nrgbaAt(img, x, y) != White {
				t.Fatalf("horizontal gutter %d,%d = %v", x, y, img.At(x, y))
			}
		}
	}
	// Cell 0 is fully red (cover of a red square).
	cx := (cells[0].Min.X + cells[0].Max.X) / 2
	cy := (cells[0].Min.Y + cells[0].Max.Y) / 2
	mustNear(t, img.At(cx, cy), color.NRGBA{R: 255, A: 255})
	mustNear(t, img.At(cells[0].Min.X, cells[0].Min.Y), color.NRGBA{R: 255, A: 255})
	// Cell 1 is a wide blue image, cover should fill the cell with blue.
	cx = (cells[1].Min.X + cells[1].Max.X) / 2
	cy = (cells[1].Min.Y + cells[1].Max.Y) / 2
	mustNear(t, img.At(cx, cy), color.NRGBA{B: 255, A: 255})
	// Cell 2 is empty white.
	cx = (cells[2].Min.X + cells[2].Max.X) / 2
	cy = (cells[2].Min.Y + cells[2].Max.Y) / 2
	mustNear(t, img.At(cx, cy), White)
}

func TestContainLetterboxes(t *testing.T) {
	// Very wide red image inside a square cell leaves white bars top and bottom.
	red := solid(100, 10, color.NRGBA{R: 200, A: 255})
	const w, h, g = 90, 90, 0
	img, err := Compose([]image.Image{red}, Options{Width: w, Height: h, Gutter: g, Fit: FitContain})
	if err != nil {
		t.Fatal(err)
	}
	cells, _ := Cells(w, h, g)
	cell := cells[0]
	midX := (cell.Min.X + cell.Max.X) / 2
	mustNear(t, img.At(midX, cell.Min.Y), White)
	mustNear(t, img.At(midX, cell.Max.Y-1), White)
	mustNear(t, img.At(midX, (cell.Min.Y+cell.Max.Y)/2), color.NRGBA{R: 200, A: 255})
}

func TestCoverCropsCenter(t *testing.T) {
	// Wide image: left red, right blue. Cover of a square keeps the center, which is the boundary.
	img := image.NewNRGBA(image.Rect(0, 0, 100, 20))
	for y := 0; y < 20; y++ {
		for x := 0; x < 100; x++ {
			if x < 40 {
				img.SetNRGBA(x, y, color.NRGBA{R: 255, A: 255})
			} else if x >= 60 {
				img.SetNRGBA(x, y, color.NRGBA{B: 255, A: 255})
			} else {
				img.SetNRGBA(x, y, color.NRGBA{G: 255, A: 255})
			}
		}
	}
	out, err := Compose([]image.Image{img}, Options{Width: 30, Height: 30, Gutter: 0, Fit: FitCover})
	if err != nil {
		t.Fatal(err)
	}
	cells, _ := Cells(30, 30, 0)
	cell := cells[0]
	// Center of the filled cell must be the green middle band, not the red/blue edges.
	mustNear(t, out.At((cell.Min.X+cell.Max.X)/2, (cell.Min.Y+cell.Max.Y)/2), color.NRGBA{G: 255, A: 255})
}

func TestIgnoresPastNine(t *testing.T) {
	imgs := make([]image.Image, 12)
	for i := range imgs {
		imgs[i] = solid(8, 8, color.NRGBA{R: uint8(i * 20), A: 255})
	}
	// A distinct color only on the 10th image must not appear.
	imgs[9] = solid(8, 8, color.NRGBA{R: 1, G: 2, B: 3, A: 255})
	out, err := Compose(imgs, Options{Width: 90, Height: 90, Gutter: 0, Fit: FitCover})
	if err != nil {
		t.Fatal(err)
	}
	cells, _ := Cells(90, 90, 0)
	for _, c := range cells {
		p := nrgbaAt(out, (c.Min.X+c.Max.X)/2, (c.Min.Y+c.Max.Y)/2)
		if p.R == 1 && p.G == 2 && p.B == 3 {
			t.Fatal("10th image was drawn")
		}
	}
}

func TestCellsFillCanvas(t *testing.T) {
	cells, err := Cells(3000, 3000, 36)
	if err != nil {
		t.Fatal(err)
	}
	if cells[0].Min != (image.Point{}) {
		t.Fatal(cells[0])
	}
	if cells[2].Max.X != 3000 || cells[8].Max.Y != 3000 || cells[8].Max.X != 3000 {
		t.Fatalf("last cell %v", cells[8])
	}
	// Equal-third cuts fall inside the white gutters.
	cut1, cut2 := 1000, 2000
	if cut1 < cells[0].Max.X || cut1 >= cells[1].Min.X {
		t.Fatalf("cut1 %d not in gutter %d-%d", cut1, cells[0].Max.X, cells[1].Min.X)
	}
	if cut2 < cells[1].Max.X || cut2 >= cells[2].Min.X {
		t.Fatalf("cut2 %d not in gutter %d-%d", cut2, cells[1].Max.X, cells[2].Min.X)
	}
}

func TestRejectsBadGutter(t *testing.T) {
	if _, err := Compose(nil, Options{Width: 100, Height: 100, Gutter: 50}); err != ErrGutter {
		t.Fatal(err)
	}
	if _, err := Compose(nil, Options{Width: 10, Height: 100, Gutter: 0}); err != ErrSize {
		t.Fatal(err)
	}
}

func TestRoundTripFormats(t *testing.T) {
	dir := t.TempDir()
	src := solid(16, 12, color.NRGBA{R: 10, G: 20, B: 30, A: 255})
	write := func(name string, enc func(path string) error) {
		t.Helper()
		if err := enc(filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
	write("a.png", func(path string) error {
		f, err := os.Create(path)
		if err != nil {
			return err
		}
		defer f.Close()
		return png.Encode(f, src)
	})
	write("a.jpg", func(path string) error {
		f, err := os.Create(path)
		if err != nil {
			return err
		}
		defer f.Close()
		return jpeg.Encode(f, src, &jpeg.Options{Quality: 95})
	})
	write("a.gif", func(path string) error {
		// GIF via png re-encoded is not needed; use image/gif.
		f, err := os.Create(path)
		if err != nil {
			return err
		}
		defer f.Close()
		return encodeGIF(f, src)
	})
	write("a.bmp", func(path string) error {
		f, err := os.Create(path)
		if err != nil {
			return err
		}
		defer f.Close()
		return bmp.Encode(f, src)
	})
	for _, name := range []string{"a.png", "a.jpg", "a.gif", "a.bmp"} {
		img, err := Open(filepath.Join(dir, name))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if img.Bounds().Dx() != 16 || img.Bounds().Dy() != 12 {
			t.Fatalf("%s bounds %v", name, img.Bounds())
		}
	}
	if !SupportedExt("X.JPEG") || !SupportedExt("a.WebP") || SupportedExt("a.tiff") {
		t.Fatal("ext filter")
	}
}

func TestPNGTransparencyCompositesOnWhite(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 8, 8))
	// fully transparent
	out, err := Compose([]image.Image{src}, Options{Width: 30, Height: 30, Gutter: 0, Fit: FitCover})
	if err != nil {
		t.Fatal(err)
	}
	mustNear(t, out.At(5, 5), White)
}

func TestEncodeRoundTrip(t *testing.T) {
	img, err := Compose([]image.Image{solid(4, 4, color.NRGBA{R: 255, A: 255})}, Options{Width: 32, Height: 32, Gutter: 2, Fit: FitCover})
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := EncodePNG(&buf, img); err != nil {
		t.Fatal(err)
	}
	if buf.Len() < 32 || buf.Bytes()[0] != 0x89 {
		t.Fatal("png header")
	}
	buf.Reset()
	if err := EncodeJPEG(&buf, img, 90); err != nil {
		t.Fatal(err)
	}
	if buf.Bytes()[0] != 0xFF || buf.Bytes()[1] != 0xD8 {
		t.Fatal("jpeg header")
	}
	if FormatFromName("九宫格.JPG") != "jpg" || FormatFromName("a.png") != "png" {
		t.Fatal("format")
	}
}
