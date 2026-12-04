//go:build windows

package term

import (
	"os"

	"golang.org/x/sys/windows"
)

// Windows 10 1703+ consoles and Windows Terminal render 24-bit colour.
const truecolorDefault = true

func enableVT(f *os.File) {
	h := windows.Handle(f.Fd())
	var mode uint32
	if windows.GetConsoleMode(h, &mode) == nil {
		windows.SetConsoleMode(h, mode|windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING|windows.ENABLE_PROCESSED_OUTPUT)
	}
	windows.SetConsoleOutputCP(65001)
}

func cellAspect(*os.File) float64 { return 2.05 }
