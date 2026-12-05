package compose

import "errors"

var (
	// ErrSize is returned when the canvas is too small.
	ErrSize = errors.New("输出宽高至少为 16 像素")
	// ErrGutter is returned when the gutter cannot fit on the canvas.
	ErrGutter = errors.New("白间隔必须 ≥ 0，且小于宽和高的一半")
)
