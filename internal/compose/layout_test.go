package compose

import (
	"image"
	"image/color"
	"testing"
)

func TestUniformGridSizeAndCuts(t *testing.T) {
	cases := []struct {
		cols, rows, cell, gutter int
	}{
		{3, 3, 976, 36},
		{2, 4, 100, 8},
		{4, 1, 200, 12},
		{5, 2, 80, 5},
		{10, 1, 40, 10},
	}
	for _, tc := range cases {
		w, h, cells, err := CellCanvas(tc.cols, tc.rows, tc.cell, tc.cell, tc.gutter)
		if err != nil {
			t.Fatalf("%+v: %v", tc, err)
		}
		wantW := tc.cols*tc.cell + (tc.cols-1)*tc.gutter
		wantH := tc.rows*tc.cell + (tc.rows-1)*tc.gutter
		if w != wantW || h != wantH || len(cells) != tc.cols*tc.rows {
			t.Fatalf("%+v size %dx%d cells %d", tc, w, h, len(cells))
		}
		if cells[0] != image.Rect(0, 0, tc.cell, tc.cell) {
			t.Fatalf("first cell %v", cells[0])
		}
		if w%tc.cols == 0 {
			for k := 1; k < tc.cols; k++ {
				cut := k * w / tc.cols
				if ColumnIsContent(cells, cut) {
					t.Fatalf("%+v cut %d is inside a cell", tc, cut)
				}
			}
		}
		if h%tc.rows == 0 && tc.rows > 1 {
			for k := 1; k < tc.rows; k++ {
				cut := k * h / tc.rows
				if rowIsContent(cells, cut) {
					t.Fatalf("%+v row cut %d is inside a cell", tc, cut)
				}
			}
		}
	}
}

func rowIsContent(cells []image.Rectangle, y int) bool {
	for _, c := range cells {
		if y >= c.Min.Y && y < c.Max.Y {
			return true
		}
	}
	return false
}

func TestFewerAndExtraImages(t *testing.T) {
	_, _, cells, err := CellCanvas(2, 2, 40, 40, 4)
	if err != nil {
		t.Fatal(err)
	}
	red := solid(8, 8, color.NRGBA{R: 255, A: 255})
	imgs := []image.Image{red, red, red, red, red}
	out, err := ComposeCells(imgs[:1], 84, 84, cells, FitCover)
	if err != nil {
		t.Fatal(err)
	}
	if nrgbaAt(out, cells[0].Min.X+1, cells[0].Min.Y+1).R < 200 {
		t.Fatal("first cell empty")
	}
	if nrgbaAt(out, cells[1].Min.X+1, cells[1].Min.Y+1) != White {
		t.Fatal("second cell not white")
	}
	// fifth image must not be drawn; only four cells exist
	out, err = ComposeCells(imgs, 84, 84, cells, FitCover)
	if err != nil {
		t.Fatal(err)
	}
	if out.Bounds().Dx() != 84 {
		t.Fatal(out.Bounds())
	}
}

func TestBoardBannerPlusRow(t *testing.T) {
	p, ok := PresetByID("pa-banner-four")
	if !ok {
		t.Fatal("missing preset")
	}
	w, h, cells, err := p.Resolve(24, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(cells) != 5 {
		t.Fatalf("cells %d", len(cells))
	}
	if cells[0].Dx() != 1464 || cells[0].Dy() != 600 {
		t.Fatalf("banner %v", cells[0])
	}
	if cells[1].Min.Y != 600+24 {
		t.Fatalf("row y %d", cells[1].Min.Y)
	}
	if cells[1].Dx() != 300 || cells[1].Dy() != 225 {
		t.Fatalf("small %v", cells[1])
	}
	// gutter between the four squares
	gap := cells[2].Min.X - cells[1].Max.X
	if gap != 24 {
		t.Fatalf("gap %d", gap)
	}
	if w != 1464 || h != 600+24+225 {
		t.Fatalf("canvas %dx%d", w, h)
	}
	// scale 2 doubles official pixels, gutter stays
	w2, _, cells2, err := p.Resolve(24, 2)
	if err != nil {
		t.Fatal(err)
	}
	if cells2[0].Dx() != 2928 || w2 != 2928 {
		t.Fatalf("scaled banner %v w %d", cells2[0], w2)
	}
	if cells2[1].Dx() != 600 {
		t.Fatal(cells2[1])
	}
}

func TestGalleryCellIs2000(t *testing.T) {
	p, ok := PresetByID("gallery-grid")
	if !ok {
		t.Fatal("missing")
	}
	w, h, cells, err := p.Resolve(36, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(cells) != 9 || cells[0].Dx() != 2000 || cells[0].Dy() != 2000 {
		t.Fatalf("%v %dx%d", cells[0], w, h)
	}
	if w%3 != 0 || ColumnIsContent(cells, w/3) || ColumnIsContent(cells, 2*w/3) {
		t.Fatalf("cuts not in gutters, w=%d", w)
	}
}

func TestRejectsHugeAndBadGrid(t *testing.T) {
	if _, _, _, err := CellCanvas(10, 10, 2000, 2000, 0); err != ErrSize {
		t.Fatal(err)
	}
	if _, err := UniformCells(0, 3, 300, 300, 0); err != ErrGrid {
		t.Fatal(err)
	}
	if _, _, _, err := BoardCanvas([][]Span{{{100, 100}}}, 0, 0); err != ErrScale {
		t.Fatal(err)
	}
}

func TestThreeByThreeStillMatches(t *testing.T) {
	cells, err := Cells(3000, 3000, 36)
	if err != nil {
		t.Fatal(err)
	}
	if cells[2].Max.X != 3000 || cells[8].Max.Y != 3000 {
		t.Fatal(cells[8])
	}
	if ColumnIsContent(cells[:], 1000) || ColumnIsContent(cells[:], 2000) {
		t.Fatal("legacy cuts left the gutter")
	}
}
