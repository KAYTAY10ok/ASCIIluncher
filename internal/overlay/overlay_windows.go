//go:build windows

package overlay

import (
	"errors"
	"math"
	"runtime"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32 = windows.NewLazySystemDLL("user32.dll")
	gdi32  = windows.NewLazySystemDLL("gdi32.dll")
	shcore = windows.NewLazySystemDLL("shcore.dll")
	winmm  = windows.NewLazySystemDLL("winmm.dll")

	pSetProcessDpiAwarenessContext = user32.NewProc("SetProcessDpiAwarenessContext")
	pSetProcessDPIAware            = user32.NewProc("SetProcessDPIAware")
	pGetCursorPos                  = user32.NewProc("GetCursorPos")
	pMonitorFromPoint              = user32.NewProc("MonitorFromPoint")
	pGetMonitorInfoW               = user32.NewProc("GetMonitorInfoW")
	pRegisterClassExW              = user32.NewProc("RegisterClassExW")
	pCreateWindowExW               = user32.NewProc("CreateWindowExW")
	pDestroyWindow                 = user32.NewProc("DestroyWindow")
	pShowWindow                    = user32.NewProc("ShowWindow")
	pUpdateLayeredWindow           = user32.NewProc("UpdateLayeredWindow")
	pPeekMessageW                  = user32.NewProc("PeekMessageW")
	pTranslateMessage              = user32.NewProc("TranslateMessage")
	pDispatchMessageW              = user32.NewProc("DispatchMessageW")
	pDefWindowProcW                = user32.NewProc("DefWindowProcW")
	pGetDC                         = user32.NewProc("GetDC")
	pReleaseDC                     = user32.NewProc("ReleaseDC")
	pLoadCursorW                   = user32.NewProc("LoadCursorW")

	pCreateCompatibleDC    = gdi32.NewProc("CreateCompatibleDC")
	pDeleteDC              = gdi32.NewProc("DeleteDC")
	pCreateDIBSection      = gdi32.NewProc("CreateDIBSection")
	pSelectObject          = gdi32.NewProc("SelectObject")
	pDeleteObject          = gdi32.NewProc("DeleteObject")
	pCreateFontW           = gdi32.NewProc("CreateFontW")
	pGetTextMetricsW       = gdi32.NewProc("GetTextMetricsW")
	pGetTextExtentPoint32W = gdi32.NewProc("GetTextExtentPoint32W")
	pGetTextFaceW          = gdi32.NewProc("GetTextFaceW")
	pSetTextColor          = gdi32.NewProc("SetTextColor")
	pSetBkMode             = gdi32.NewProc("SetBkMode")
	pTextOutW              = gdi32.NewProc("TextOutW")
	pGdiFlush              = gdi32.NewProc("GdiFlush")

	pGetDpiForMonitor = shcore.NewProc("GetDpiForMonitor")
	pTimeBeginPeriod  = winmm.NewProc("timeBeginPeriod")
	pTimeEndPeriod    = winmm.NewProc("timeEndPeriod")
)

type point struct{ X, Y int32 }
type size struct{ CX, CY int32 }
type rect struct{ Left, Top, Right, Bottom int32 }

type monitorInfo struct {
	Size    uint32
	Monitor rect
	Work    rect
	Flags   uint32
}

type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   windows.Handle
	Icon       windows.Handle
	Cursor     windows.Handle
	Background windows.Handle
	MenuName   *uint16
	ClassName  *uint16
	IconSm     windows.Handle
}

type msg struct {
	Hwnd    windows.Handle
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
	private uint32
}

type bitmapInfoHeader struct {
	Size          uint32
	Width         int32
	Height        int32
	Planes        uint16
	BitCount      uint16
	Compression   uint32
	SizeImage     uint32
	XPelsPerMeter int32
	YPelsPerMeter int32
	ClrUsed       uint32
	ClrImportant  uint32
}

type bitmapInfo struct {
	Header bitmapInfoHeader
	Colors [1]uint32
}

type textMetric struct {
	Height, Ascent, Descent, InternalLeading, ExternalLeading int32
	AveCharWidth, MaxCharWidth, Weight, Overhang              int32
	DigitizedAspectX, DigitizedAspectY                        int32
	FirstChar, LastChar, DefaultChar, BreakChar               uint16
	Italic, Underlined, StruckOut, PitchAndFamily, CharSet    byte
}

type blendFunction struct {
	BlendOp, BlendFlags, SourceConstantAlpha, AlphaFormat byte
}

const (
	wsPopup         = 0x80000000
	wsExLayered     = 0x00080000
	wsExTopmost     = 0x00000008
	wsExToolWindow  = 0x00000080
	wsExNoActivate  = 0x08000000
	swShowNoActive  = 4
	pmRemove        = 1
	ulwAlpha        = 2
	acSrcAlpha      = 1
	wmDestroy       = 0x0002
	wmLButtonDown   = 0x0201
	wmRButtonDown   = 0x0204
	wmMouseActivate = 0x0021
	maNoActivate    = 3
	monitorNearest  = 2
	antialiased     = 4
	fixedPitch      = 1
	ffModern        = 0x30
	transparentBk   = 1
	idcArrow        = 32512
)

var clicked bool

func wndProc(hwnd windows.Handle, m uint32, wp, lp uintptr) uintptr {
	switch m {
	case wmMouseActivate:
		return maNoActivate
	case wmLButtonDown, wmRButtonDown:
		clicked = true
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(uintptr(hwnd), uintptr(m), wp, lp)
	return r
}

func utf16(s string) *uint16 { p, _ := windows.UTF16PtrFromString(s); return p }

func makeFont(face string, height int) uintptr {
	f, _, _ := pCreateFontW.Call(uintptr(-height), 0, 0, 0, 400, 0, 0, 0, 1 /*DEFAULT_CHARSET*/, 0, 0,
		antialiased, fixedPitch|ffModern, uintptr(unsafe.Pointer(utf16(face))))
	return f
}

// pickFont finds the largest font of the first available face whose cell
// fits maxW x maxH pixels.
func pickFont(dc uintptr, faces []string, maxW, maxH int) (uintptr, int, int, error) {
	for _, face := range faces {
		if face == "" {
			continue
		}
		var best uintptr
		bw, bh := 0, 0
		for h := 6; h <= 64; h++ {
			f := makeFont(face, h)
			if f == 0 {
				break
			}
			old, _, _ := pSelectObject.Call(dc, f)
			// make sure Windows did not substitute another face
			var buf [64]uint16
			pGetTextFaceW.Call(dc, 64, uintptr(unsafe.Pointer(&buf[0])))
			got := windows.UTF16ToString(buf[:])
			var sz size
			m := utf16("M")
			pGetTextExtentPoint32W.Call(dc, uintptr(unsafe.Pointer(m)), 1, uintptr(unsafe.Pointer(&sz)))
			var tm textMetric
			pGetTextMetricsW.Call(dc, uintptr(unsafe.Pointer(&tm)))
			pSelectObject.Call(dc, old)
			if !equalFold(got, face) {
				pDeleteObject.Call(f)
				break
			}
			if int(sz.CX) > maxW || int(tm.Height) > maxH {
				pDeleteObject.Call(f)
				break
			}
			if best != 0 {
				pDeleteObject.Call(best)
			}
			best, bw, bh = f, int(sz.CX), int(tm.Height)
		}
		if best != 0 {
			return best, bw, bh, nil
		}
	}
	return 0, 0, 0, errors.New("no monospace font")
}

func equalFold(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		x, y := a[i]|0x20, b[i]|0x20
		if x != y {
			return false
		}
	}
	return true
}

func dibSection(dc uintptr, w, h int) (uintptr, []uint32, error) {
	bi := bitmapInfo{Header: bitmapInfoHeader{Size: uint32(unsafe.Sizeof(bitmapInfoHeader{})),
		Width: int32(w), Height: -int32(h), Planes: 1, BitCount: 32}}
	var bits unsafe.Pointer
	bmp, _, _ := pCreateDIBSection.Call(dc, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bmp == 0 || bits == nil {
		return 0, nil, errors.New("CreateDIBSection failed")
	}
	return bmp, unsafe.Slice((*uint32)(bits), w*h), nil
}

func buildAtlas(dc, font uintptr, cw, ch int) (*Atlas, error) {
	n := 95
	w, h := cw*n, ch
	bmp, px, err := dibSection(dc, w, h)
	if err != nil {
		return nil, err
	}
	defer pDeleteObject.Call(bmp)
	oldB, _, _ := pSelectObject.Call(dc, bmp)
	oldF, _, _ := pSelectObject.Call(dc, font)
	pSetBkMode.Call(dc, transparentBk)
	pSetTextColor.Call(dc, 0x00FFFFFF)
	for i := range px {
		px[i] = 0
	}
	for i := 0; i < n; i++ {
		c := utf16(string(rune(32 + i)))
		pTextOutW.Call(dc, uintptr(i*cw), 0, uintptr(unsafe.Pointer(c)), 1)
	}
	pGdiFlush.Call()
	a := &Atlas{CW: cw, CH: ch}
	for i := 0; i < n; i++ {
		g := make([]uint8, cw*ch)
		any := false
		for y := 0; y < ch; y++ {
			for x := 0; x < cw; x++ {
				p := px[y*w+i*cw+x]
				r, gg, b := uint8(p>>16), uint8(p>>8), uint8(p)
				v := r
				if gg > v {
					v = gg
				}
				if b > v {
					v = b
				}
				g[y*cw+x] = v
				any = any || v > 0
			}
		}
		if any {
			a.Glyphs[32+i] = g
		}
	}
	pSelectObject.Call(dc, oldF)
	pSelectObject.Call(dc, oldB)
	return a, nil
}

// Play runs the animation in an overlay window until it ends (or a click).
func Play(opt Options, build Builder) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if pSetProcessDpiAwarenessContext.Find() == nil {
		pSetProcessDpiAwarenessContext.Call(^uintptr(3)) // PER_MONITOR_AWARE_V2 = -4
	} else if pSetProcessDPIAware.Find() == nil {
		pSetProcessDPIAware.Call()
	}
	pTimeBeginPeriod.Call(1)
	defer pTimeEndPeriod.Call(1)

	// Monitor under the mouse: that is where the user just clicked.
	var cur point
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&cur)))
	mon, _, _ := pMonitorFromPoint.Call(uintptr(uint32(cur.X))|uintptr(uint32(cur.Y))<<32, monitorNearest)
	mi := monitorInfo{Size: uint32(unsafe.Sizeof(monitorInfo{}))}
	pGetMonitorInfoW.Call(mon, uintptr(unsafe.Pointer(&mi)))
	work := mi.Work
	ww, wh := int(work.Right-work.Left), int(work.Bottom-work.Top)
	scale := 1.0
	if pGetDpiForMonitor.Find() == nil {
		var dx, dy uint32
		if r, _, _ := pGetDpiForMonitor.Call(mon, 0, uintptr(unsafe.Pointer(&dx)), uintptr(unsafe.Pointer(&dy))); r == 0 && dx > 0 {
			scale = float64(dx) / 96
		}
	}

	screenDC, _, _ := pGetDC.Call(0)
	defer pReleaseDC.Call(0, screenDC)
	memDC, _, _ := pCreateCompatibleDC.Call(screenDC)
	defer pDeleteDC.Call(memDC)

	cols, rows := opt.Cols, opt.Rows
	width := opt.Width
	if width <= 0.2 || width > 1 {
		width = 0.62
	}
	pad, shadow := Margins(scale)
	faces := []string{opt.Font, "Cascadia Mono", "Cascadia Code", "Consolas", "Lucida Console", "Courier New"}
	var font uintptr
	var cw, ch int
	var err error
	for {
		maxW := (int(float64(ww)*width) - 2*pad) / cols
		maxH := (int(float64(wh)*0.86) - 2*pad - 2*shadow) / rows
		font, cw, ch, err = pickFont(memDC, faces, maxW, maxH)
		if err == nil {
			break
		}
		// Small screen: use more of it, then fewer, larger characters.
		if width < 0.9 {
			width = 0.9
			continue
		}
		if cols <= 60 {
			return err
		}
		cols, rows = cols*4/5, max(rows*4/5, 16)
	}
	defer pDeleteObject.Call(font)
	at, err := buildAtlas(memDC, font, cw, ch)
	if err != nil {
		return err
	}
	scene, err := build(cols, rows, float64(ch)/float64(cw))
	if err != nil {
		return err
	}

	// Window = panel + shadow margin all around.
	pw, ph := cols*cw+2*pad, rows*ch+2*pad
	W, H := pw+2*shadow, ph+2*shadow
	x := int(work.Left) + (ww-W)/2
	y := int(work.Top) + (wh-H)/2

	var inst windows.Handle
	windows.GetModuleHandleEx(0, nil, &inst)
	cursor, _, _ := pLoadCursorW.Call(0, idcArrow)
	cls := wndClassEx{Size: uint32(unsafe.Sizeof(wndClassEx{})), WndProc: windows.NewCallback(wndProc),
		Instance: inst, Cursor: windows.Handle(cursor), ClassName: utf16("ASCIILauncherOverlay")}
	pRegisterClassExW.Call(uintptr(unsafe.Pointer(&cls)))
	hwnd, _, e := pCreateWindowExW.Call(wsExLayered|wsExTopmost|wsExToolWindow|wsExNoActivate,
		uintptr(unsafe.Pointer(cls.ClassName)), uintptr(unsafe.Pointer(utf16("ASCII Launcher"))),
		wsPopup, uintptr(x), uintptr(y), uintptr(W), uintptr(H), 0, 0, uintptr(inst), 0)
	if hwnd == 0 {
		return e
	}
	defer pDestroyWindow.Call(hwnd)

	bmp, px, err := dibSection(memDC, W, H)
	if err != nil {
		return err
	}
	defer pDeleteObject.Call(bmp)
	oldB, _, _ := pSelectObject.Call(memDC, bmp)
	defer pSelectObject.Call(memDC, oldB)

	base := Background(W, H, shadow, scale, opt.BG, opt.Alpha)
	fps := opt.FPS
	if fps <= 0 {
		fps = 60
	}
	frameDur := time.Second / time.Duration(fps)
	dst := point{int32(x), int32(y)}
	sz := size{int32(W), int32(H)}
	src := point{}
	shown := false
	start := time.Now()
	total := scene.Duration()
	skipAt := time.Duration(-1)
	for {
		t := time.Since(start)
		if clicked && skipAt < 0 {
			// jump to the dissolve
			skipAt = t
		}
		st := t
		if skipAt >= 0 {
			st = total - 380*time.Millisecond + (t - skipAt)
		}
		if st >= total {
			break
		}
		f := scene.Frame(st)
		copy(px, base)
		Draw(px, W, H, f, at, shadow+pad)
		bl := blendFunction{SourceConstantAlpha: uint8(math.Round(255 * clamp(f.Opacity))), AlphaFormat: acSrcAlpha}
		pUpdateLayeredWindow.Call(hwnd, screenDC, uintptr(unsafe.Pointer(&dst)), uintptr(unsafe.Pointer(&sz)),
			memDC, uintptr(unsafe.Pointer(&src)), 0, uintptr(unsafe.Pointer(&bl)), ulwAlpha)
		if !shown {
			pShowWindow.Call(hwnd, swShowNoActive)
			shown = true
		}
		var m msg
		for {
			r, _, _ := pPeekMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0, pmRemove)
			if r == 0 {
				break
			}
			pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
			pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
		}
		next := start.Add(((time.Since(start) / frameDur) + 1) * frameDur)
		time.Sleep(time.Until(next))
	}
	return nil
}
