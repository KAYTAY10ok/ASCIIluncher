// overlaypreview composes overlay frames exactly like the Windows window
// does (rounded panel, rim, shadow, translucency, glyph atlas) and saves
// them over a test wallpaper, so the result can be checked on any OS.
//
//	python3 tools/make_atlas.py atlas.bin 13
//	go run ./tools/overlaypreview -atlas atlas.bin -app claude -t 1.4 -out frame.png
package main

import (
	"encoding/binary"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"strings"
	"time"

	"github.com/KAYTAY10ok/ASCIIluncher/internal/anim"
	"github.com/KAYTAY10ok/ASCIIluncher/internal/assets"
	"github.com/KAYTAY10ok/ASCIIluncher/internal/overlay"
	"github.com/KAYTAY10ok/ASCIIluncher/internal/render"
)

func main() {
	atlasPath := flag.String("atlas", "atlas.bin", "glyph atlas from tools/make_atlas.py")
	app := flag.String("app", "claude", "logo")
	t := flag.Float64("t", 1.4, "time in seconds")
	cols := flag.Int("cols", 200, "")
	rows := flag.Int("rows", 54, "")
	out := flag.String("out", "frame.png", "")
	seq := flag.Int("seq", 0, "if > 0, write the whole animation at this frame rate as out-0000.png, out-0001.png...")
	flag.Parse()

	data, err := os.ReadFile(*atlasPath)
	if err != nil {
		panic(err)
	}
	cw, ch := int(binary.LittleEndian.Uint16(data)), int(binary.LittleEndian.Uint16(data[2:]))
	at := &overlay.Atlas{CW: cw, CH: ch}
	for i := 0; i < 95; i++ {
		off := 4 + i*cw*ch
		at.Glyphs[32+i] = data[off : off+cw*ch]
	}
	logo, _ := assets.Logo(*app)
	opt := anim.Defaults()
	opt.Subcell = true
	opt.AppName = *app
	opt.Detail = []string{"binary ..... " + *app + ".exe", "pid ........ 4242"}
	sc, err := anim.New(*cols, *rows, float64(ch)/float64(cw), logo, opt)
	if err != nil {
		panic(err)
	}
	if *seq > 0 {
		base := strings.TrimSuffix(*out, ".png")
		n := int(sc.Duration().Seconds()*float64(*seq)) + 1
		for i := 0; i < n; i++ {
			d := time.Duration(float64(i) / float64(*seq) * float64(time.Second))
			save(fmt.Sprintf("%s-%04d.png", base, i), compose(sc, at, *cols, *rows, d))
		}
		return
	}
	save(*out, compose(sc, at, *cols, *rows, time.Duration(*t*float64(time.Second))))
}

func save(path string, img image.Image) {
	fo, err := os.Create(path)
	if err != nil {
		panic(err)
	}
	png.Encode(fo, img)
	fo.Close()
}

func compose(sc *anim.Scene, at *overlay.Atlas, cols, rows int, t time.Duration) *image.RGBA {
	cw, ch := at.CW, at.CH
	scale := 1.0
	pad, shadow := overlay.Margins(scale)
	W, H := cols*cw+2*pad+2*shadow, rows*ch+2*pad+2*shadow
	px := overlay.Background(W, H, shadow, scale, render.Hex("#09090b"), 0.9)
	f := sc.Frame(t)
	overlay.Draw(px, W, H, f, at, shadow+pad)

	// composite over a colourful "desktop" to judge transparency
	M := 60
	img := image.NewRGBA(image.Rect(0, 0, W+2*M, H+2*M))
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			r := uint8(40 + 120*x/img.Bounds().Dx())
			g := uint8(70 + 60*y/img.Bounds().Dy())
			b := uint8(160 - 80*x/img.Bounds().Dx())
			if (x/40+y/40)%2 == 0 {
				r, g, b = r+25, g+25, b+25
			}
			img.Set(x, y, color.RGBA{r, g, b, 255})
		}
	}
	ga := f.Opacity
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			p := px[y*W+x]
			a := float64(p>>24) / 255 * ga
			sr, sg, sb := float64((p>>16)&255)*ga, float64((p>>8)&255)*ga, float64(p&255)*ga
			d := img.RGBAAt(x+M, y+M)
			img.SetRGBA(x+M, y+M, color.RGBA{
				uint8(sr + float64(d.R)*(1-a)), uint8(sg + float64(d.G)*(1-a)), uint8(sb + float64(d.B)*(1-a)), 255})
		}
	}
	return img
}
