// framedump writes animation frames as JSON so tools/frames_to_png.py can
// draw them: a quick way to look at the art without a terminal.
//
//	go run ./tools/framedump -app claude -size 180x48 -at 0.3,0.9,1.4,1.8 > frames.json
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/KAYTAY10ok/ASCIIluncher/internal/anim"
	"github.com/KAYTAY10ok/ASCIIluncher/internal/assets"
	"github.com/KAYTAY10ok/ASCIIluncher/internal/render"
)

type frame struct {
	T      float64  `json:"t"`
	Rows   []string `json:"rows"`
	Colors [][]int  `json:"colors"` // packed 0xRRGGBB per cell
}

func main() {
	app := flag.String("app", "claude", "logo name")
	size := flag.String("size", "180x48", "canvas WxH")
	at := flag.String("at", "0.2,0.5,0.9,1.3,1.7,1.9", "times in seconds")
	aspect := flag.Float64("aspect", 2.0, "cell height/width")
	flag.Parse()
	var w, h int
	fmt.Sscanf(*size, "%dx%d", &w, &h)
	img, err := assets.Logo(*app)
	if err != nil {
		panic(err)
	}
	opt := anim.Defaults()
	opt.AppName = *app
	opt.Detail = []string{"binary ..... " + *app + ".exe", "pid ........ 4242"}
	sc, err := anim.New(w, h, *aspect, img, opt)
	if err != nil {
		panic(err)
	}
	var out []frame
	g := render.NewGrid(w, h)
	for _, ts := range strings.Split(*at, ",") {
		t, _ := strconv.ParseFloat(ts, 64)
		f := sc.Frame(time.Duration(t * float64(time.Second)))
		f.Flatten(g)
		fr := frame{T: t}
		for y := 0; y < h; y++ {
			var sb strings.Builder
			cols := make([]int, w)
			for x := 0; x < w; x++ {
				c := g.Cells[y*w+x]
				if c.Ch == 0 {
					sb.WriteByte(' ')
				} else {
					sb.WriteByte(c.Ch)
				}
				cols[x] = int(c.FG.R)<<16 | int(c.FG.G)<<8 | int(c.FG.B)
			}
			fr.Rows = append(fr.Rows, sb.String())
			fr.Colors = append(fr.Colors, cols)
		}
		out = append(out, fr)
	}
	json.NewEncoder(os.Stdout).Encode(out)
}
