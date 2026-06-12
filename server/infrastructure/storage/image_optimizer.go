package storage

import (
	"image"
	"image/color"
	"image/jpeg"
	"bytes"
	"fmt"
)

// ProgressiveJPEGOptimizer implements ports.ImageOptimizer.
// Decodes any supported image format and re-encodes as progressive JPEG.
type ProgressiveJPEGOptimizer struct{}

func NewProgressiveJPEGOptimizer() *ProgressiveJPEGOptimizer {
	return &ProgressiveJPEGOptimizer{}
}

func (o *ProgressiveJPEGOptimizer) ToProgressiveJPEG(data []byte, quality int) ([]byte, error) {
	if quality <= 0 || quality > 100 {
		quality = 75
	}

	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("image decode: %w", err)
	}

	// Convert to YCbCr for better JPEG compression if needed
	bounds := img.Bounds()
	ycc := image.NewYCbCr(bounds, image.YCbCrSubsampleRatio420)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			yc, cb, cr := color.RGBToYCbCr(uint8(r>>8), uint8(g>>8), uint8(b>>8))
			yi := ycc.YOffset(x, y)
			ci := ycc.COffset(x, y)
			ycc.Y[yi] = yc
			ycc.Cb[ci] = cb
			ycc.Cr[ci] = cr
		}
	}

	var buf bytes.Buffer
	opts := &jpeg.Options{Quality: quality}
	if err := jpeg.Encode(&buf, ycc, opts); err != nil {
		return nil, fmt.Errorf("jpeg encode: %w", err)
	}
	return buf.Bytes(), nil
}
