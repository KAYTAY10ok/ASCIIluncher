// Package term draws animation frames in a terminal with ANSI escape
// sequences: alternate screen, hidden cursor, 24-bit colour (or the
// 256-colour palette), and only the cells that changed since the last frame.
package term

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"golang.org/x/term"

	"github.com/KAYTAY10ok/ASCIIluncher/internal/render"
)

// Term is an open terminal session.
type Term struct {
	out       *os.File
	w         *bufio.Writer
	W, H      int
	Aspect    float64 // cell height / width
	truecolor bool
	prev      *render.Grid
	flat      *render.Grid
	inState   *term.State
	keys      chan byte
	first     bool
	bg        *render.RGB
}

// IsTerminal reports whether f is an interactive terminal.
func IsTerminal(f *os.File) bool {
	return term.IsTerminal(int(f.Fd()))
}

// Open takes over the terminal on stdout. Keys typed meanwhile are
// delivered on Keys() (stdin is put in raw mode when it is a terminal).
func Open() (*Term, error) {
	out := os.Stdout
	if !IsTerminal(out) {
		return nil, fmt.Errorf("stdout is not a terminal")
	}
	enableVT(out)
	w, h, err := term.GetSize(int(out.Fd()))
	if err != nil {
		return nil, err
	}
	t := &Term{out: out, w: bufio.NewWriterSize(out, 1<<16), W: w, H: h,
		Aspect: cellAspect(out), truecolor: detectTruecolor(), first: true,
		keys: make(chan byte, 16)}
	if v := os.Getenv("ASCIILAUNCHER_BG"); v != "" {
		c := render.Hex(v)
		t.bg = &c
	}
	if IsTerminal(os.Stdin) {
		if st, err := term.MakeRaw(int(os.Stdin.Fd())); err == nil {
			t.inState = st
			go t.readKeys()
		}
	}
	// alternate screen, hide cursor, no wrap, clear
	t.w.WriteString("\x1b[?1049h\x1b[?25l\x1b[?7l")
	if t.bg != nil {
		t.w.WriteString(bgSeq(*t.bg, t.truecolor))
	}
	t.w.WriteString("\x1b[2J\x1b[H")
	t.w.Flush()
	t.prev = render.NewGrid(w, h)
	t.flat = render.NewGrid(w, h)
	return t, nil
}

func (t *Term) readKeys() {
	buf := make([]byte, 16)
	for {
		n, err := os.Stdin.Read(buf)
		if err != nil {
			return
		}
		for _, b := range buf[:n] {
			select {
			case t.keys <- b:
			default:
			}
		}
	}
}

// Keys delivers bytes typed during the animation.
func (t *Term) Keys() <-chan byte { return t.keys }

// Draw renders a frame, sending only what changed.
func (t *Term) Draw(f *render.Frame) error {
	f.Flatten(t.flat)
	g := t.flat
	var sb strings.Builder
	sb.WriteString("\x1b[?2026h") // synchronized update (ignored if unsupported)
	cur := render.RGB{R: 1, G: 2, B: 3}
	haveColor := false
	for y := 0; y < g.H && y < t.H; y++ {
		x := 0
		for x < g.W && x < t.W {
			i := y*g.W + x
			if !t.first && g.Cells[i] == t.prev.Cells[i] {
				x++
				continue
			}
			// start of a changed run
			sb.WriteString("\x1b[")
			sb.WriteString(strconv.Itoa(y + 1))
			sb.WriteByte(';')
			sb.WriteString(strconv.Itoa(x + 1))
			sb.WriteByte('H')
			for x < g.W && x < t.W {
				i = y*g.W + x
				c := g.Cells[i]
				if !t.first && c == t.prev.Cells[i] {
					break
				}
				if c.Ch == 0 {
					sb.WriteByte(' ')
				} else {
					if !haveColor || c.FG != cur {
						sb.WriteString(fgSeq(c.FG, t.truecolor))
						cur, haveColor = c.FG, true
					}
					sb.WriteByte(c.Ch)
				}
				t.prev.Cells[i] = c
				x++
			}
		}
	}
	sb.WriteString("\x1b[?2026l")
	t.first = false
	t.w.WriteString(sb.String())
	return t.w.Flush()
}

// Close restores the terminal exactly as it was.
func (t *Term) Close() {
	t.w.WriteString("\x1b[0m\x1b[2J\x1b[?7h\x1b[?25h\x1b[?1049l")
	t.w.Flush()
	if t.inState != nil {
		term.Restore(int(os.Stdin.Fd()), t.inState)
	}
}

func fgSeq(c render.RGB, truecolor bool) string {
	if truecolor {
		return "\x1b[38;2;" + strconv.Itoa(int(c.R)) + ";" + strconv.Itoa(int(c.G)) + ";" + strconv.Itoa(int(c.B)) + "m"
	}
	return "\x1b[38;5;" + strconv.Itoa(to256(c)) + "m"
}

func bgSeq(c render.RGB, truecolor bool) string {
	if truecolor {
		return "\x1b[48;2;" + strconv.Itoa(int(c.R)) + ";" + strconv.Itoa(int(c.G)) + ";" + strconv.Itoa(int(c.B)) + "m"
	}
	return "\x1b[48;5;" + strconv.Itoa(to256(c)) + "m"
}

// to256 maps a colour to the xterm 256-colour palette (cube or grey ramp).
func to256(c render.RGB) int {
	r, g, b := int(c.R), int(c.G), int(c.B)
	if max3(r, g, b)-min3(r, g, b) < 12 {
		// grey ramp 232..255 (8..238), plus black/white cube corners
		v := (r + g + b) / 3
		if v < 5 {
			return 16
		}
		if v > 246 {
			return 231
		}
		return 232 + (v-8)*24/231
	}
	q := func(v int) int {
		if v < 48 {
			return 0
		}
		if v < 115 {
			return 1
		}
		return (v - 35) / 40
	}
	return 16 + 36*q(r) + 6*q(g) + q(b)
}

func max3(a, b, c int) int {
	if b > a {
		a = b
	}
	if c > a {
		a = c
	}
	return a
}

func min3(a, b, c int) int {
	if b < a {
		a = b
	}
	if c < a {
		a = c
	}
	return a
}

func detectTruecolor() bool {
	if v := strings.ToLower(os.Getenv("COLORTERM")); v == "truecolor" || v == "24bit" {
		return true
	}
	if os.Getenv("WT_SESSION") != "" || os.Getenv("KITTY_WINDOW_ID") != "" ||
		os.Getenv("ALACRITTY_WINDOW_ID") != "" || os.Getenv("WEZTERM_PANE") != "" ||
		os.Getenv("GHOSTTY_RESOURCES_DIR") != "" || os.Getenv("ASCIILAUNCHER_TRUECOLOR") != "" {
		return true
	}
	switch os.Getenv("TERM_PROGRAM") {
	case "vscode", "iTerm.app", "WezTerm", "ghostty", "Hyper", "Tabby", "rio":
		return true
	}
	t := os.Getenv("TERM")
	if strings.Contains(t, "truecolor") || strings.Contains(t, "24bit") || strings.Contains(t, "direct") ||
		strings.HasPrefix(t, "xterm-kitty") || strings.HasPrefix(t, "alacritty") || strings.HasPrefix(t, "foot") ||
		strings.HasPrefix(t, "xterm-ghostty") || strings.HasPrefix(t, "wezterm") {
		return true
	}
	return truecolorDefault
}
