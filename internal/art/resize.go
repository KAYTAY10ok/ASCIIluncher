package art

import (
	"image"
	"image/color"
)

// Resize scales img to w x h with an area (box) filter, keeping alpha.
func Resize(img image.Image, w, h int) *image.NRGBA {
	b := img.Bounds()
	sw, sh := b.Dx(), b.Dy()
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		y0 := y * sh / h
		y1 := (y + 1) * sh / h
		if y1 <= y0 {
			y1 = y0 + 1
		}
		for x := 0; x < w; x++ {
			x0 := x * sw / w
			x1 := (x + 1) * sw / w
			if x1 <= x0 {
				x1 = x0 + 1
			}
			var r, g, bl, a, n float64
			for yy := y0; yy < y1; yy++ {
				for xx := x0; xx < x1; xx++ {
					c := color.NRGBA64Model.Convert(img.At(b.Min.X+xx, b.Min.Y+yy)).(color.NRGBA64)
					ca := float64(c.A)
					r += float64(c.R) * ca
					g += float64(c.G) * ca
					bl += float64(c.B) * ca
					a += ca
					n++
				}
			}
			if a > 0 {
				dst.SetNRGBA(x, y, color.NRGBA{
					R: uint8(r / a / 257), G: uint8(g / a / 257), B: uint8(bl / a / 257), A: uint8(a / n / 257),
				})
			}
		}
	}
	return dst
}
