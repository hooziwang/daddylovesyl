package daddylovesyl

import (
	"crypto/rand"
	"fmt"
	"io"
	"math"
	"math/big"
	"os"
	"strings"
)

type rgb struct {
	r int
	g int
	b int
}

func hsvToRGB(h, s, v float64) rgb {
	h = math.Mod(h, 360)
	if h < 0 {
		h += 360
	}
	c := v * s
	x := c * (1 - math.Abs(math.Mod(h/60.0, 2)-1))
	m := v - c

	r1, g1, b1 := 0.0, 0.0, 0.0
	switch {
	case h < 60:
		r1, g1, b1 = c, x, 0
	case h < 120:
		r1, g1, b1 = x, c, 0
	case h < 180:
		r1, g1, b1 = 0, c, x
	case h < 240:
		r1, g1, b1 = 0, x, c
	case h < 300:
		r1, g1, b1 = x, 0, c
	default:
		r1, g1, b1 = c, 0, x
	}

	return rgb{
		r: int(math.Round((r1 + m) * 255)),
		g: int(math.Round((g1 + m) * 255)),
		b: int(math.Round((b1 + m) * 255)),
	}
}

func randomBaseHue() float64 {
	n, err := rand.Int(rand.Reader, big.NewInt(360))
	if err != nil {
		return 215
	}
	return float64(n.Int64())
}

func rgbToANSI256(c rgb) int {
	r6 := int(math.Round(float64(c.r) * 5.0 / 255.0))
	g6 := int(math.Round(float64(c.g) * 5.0 / 255.0))
	b6 := int(math.Round(float64(c.b) * 5.0 / 255.0))
	if r6 < 0 {
		r6 = 0
	} else if r6 > 5 {
		r6 = 5
	}
	if g6 < 0 {
		g6 = 0
	} else if g6 > 5 {
		g6 = 5
	}
	if b6 < 0 {
		b6 = 0
	} else if b6 > 5 {
		b6 = 5
	}
	return 16 + 36*r6 + 6*g6 + b6
}

func supportsColor(w io.Writer) bool {
	if os.Getenv("NO_COLOR") != "" || os.Getenv("CLICOLOR") == "0" {
		return false
	}
	if os.Getenv("FORCE_COLOR") != "" || os.Getenv("CLICOLOR_FORCE") != "" {
		return true
	}
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	if err != nil || (info.Mode()&os.ModeCharDevice) == 0 {
		return false
	}
	term := strings.ToLower(strings.TrimSpace(os.Getenv("TERM")))
	return term != "" && term != "dumb"
}

func supportsTrueColor(w io.Writer) bool {
	if !supportsColor(w) {
		return false
	}
	ct := strings.ToLower(os.Getenv("COLORTERM"))
	if strings.Contains(ct, "truecolor") || strings.Contains(ct, "24bit") {
		return true
	}
	term := strings.ToLower(os.Getenv("TERM"))
	if strings.Contains(term, "truecolor") || strings.Contains(term, "24bit") {
		return true
	}
	program := strings.ToLower(os.Getenv("TERM_PROGRAM"))
	return program == "iterm.app" || program == "apple_terminal" || program == "wezterm" || strings.Contains(program, "vscode") || program == "ghostty"
}

func gradientPaint(line string, baseHue float64, trueColor bool) string {
	runes := []rune(line)
	if len(runes) == 0 {
		return ""
	}
	var b strings.Builder
	max := len(runes) - 1
	for i, r := range runes {
		if r == ' ' {
			b.WriteRune(' ')
			continue
		}
		t := 0.0
		if max > 0 {
			t = float64(i) / float64(max)
		}
		h := math.Mod(baseHue+180*t, 360)
		c := hsvToRGB(h, 0.82, 0.95)
		if trueColor {
			b.WriteString(fmt.Sprintf("\x1b[38;2;%d;%d;%dm%c\x1b[0m", c.r, c.g, c.b, r))
			continue
		}
		b.WriteString(fmt.Sprintf("\x1b[38;5;%dm%c\x1b[0m", rgbToANSI256(c), r))
	}
	return b.String()
}

const DefaultText = "DADDYLOVESYL"

// Render 返回默认文案 DADDYLOVESYL 的 ANSI 渐变色文字。
func Render(w io.Writer) string {
	return RenderText(w, DefaultText)
}

// RenderText 返回带 ANSI 渐变色的文字；若终端不支持颜色则原样返回 text。
func RenderText(w io.Writer, text string) string {
	if text == "" {
		return ""
	}
	if !supportsColor(w) {
		return text
	}
	baseHue := randomBaseHue()
	return gradientPaint(text, baseHue, supportsTrueColor(w))
}
