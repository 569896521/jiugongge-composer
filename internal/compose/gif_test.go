package compose

import (
	"image"
	"image/gif"
	"io"
)

func encodeGIF(w io.Writer, img image.Image) error {
	return gif.Encode(w, img, nil)
}
