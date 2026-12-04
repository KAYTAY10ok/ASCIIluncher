//go:build !windows

package term

import (
	"os"

	"golang.org/x/sys/unix"
)

const truecolorDefault = false

func enableVT(*os.File) {}

// cellAspect asks the kernel for the window size in pixels; most terminals
// fill it in, which gives the real cell shape. Defaults to 2.
func cellAspect(f *os.File) float64 {
	ws, err := unix.IoctlGetWinsize(int(f.Fd()), unix.TIOCGWINSZ)
	if err != nil || ws.Xpixel == 0 || ws.Ypixel == 0 || ws.Col == 0 || ws.Row == 0 {
		return 2
	}
	cw := float64(ws.Xpixel) / float64(ws.Col)
	ch := float64(ws.Ypixel) / float64(ws.Row)
	a := ch / cw
	if a < 1.2 || a > 3 {
		return 2
	}
	return a
}
