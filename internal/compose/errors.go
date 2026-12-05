package compose

import "errors"

var (
	// ErrSize is returned when the canvas is too small or too large.
	ErrSize = errors.New("输出宽高需在 16 到 8192 像素之间")
	// ErrGutter is returned when the gutter cannot fit between the cells.
	ErrGutter = errors.New("白间隔必须 ≥ 0，且要留得出格子")
	// ErrGrid is returned when the row or column count is out of range.
	ErrGrid = errors.New("行数和列数需在 1 到 10 之间")
	// ErrScale is returned when the integer multiple is out of range.
	ErrScale = errors.New("输出倍数需在 1 到 8 之间")
)
