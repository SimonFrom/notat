package theme

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Sections are the colours a ```colour section can have, in the order
// the cheatsheet lists them.
var Sections = []string{"black", "grey", "blue", "red"}

// minContrast is the WCAG contrast normal text needs to be easy to read.
const minContrast = 4.5

// terminalSections uses the 256-colour palette, which looks the same in
// most terminals, so the text colour is known to contrast.
var terminalSections = map[string]string{
	"section_black": "232", "section_black_text": "252",
	"section_grey": "252", "section_grey_text": "235",
	"section_blue": "25", "section_blue_text": "15",
	"section_red": "124", "section_red_text": "15",
}

// sections tailors the section colours to a built-in theme: tints of its
// own blue and red, and a black and a grey that stand out from its
// background.
func (p palette) sections() map[string]string {
	dark := luminance(p.bg) < 0.5
	bg := map[string]string{}
	if dark {
		bg["black"] = mix("#000000", p.bg, 0.8)
		bg["grey"] = mix("#e4e4e7", p.fg, 0.7)
		bg["blue"] = mix(p.blue, p.bg, 0.4)
		bg["red"] = mix(p.red, p.bg, 0.4)
	} else {
		bg["black"] = mix("#000000", p.fg, 0.6)
		bg["grey"] = p.bgSel
		bg["blue"] = mix(p.blue, p.bg, 0.25)
		bg["red"] = mix(p.red, p.bg, 0.25)
	}
	colors := map[string]string{}
	for _, s := range Sections {
		colors["section_"+s] = bg[s]
		colors["section_"+s+"_text"] = readableOn(bg[s], p.fg, p.bg)
	}
	return colors
}

// readableOn picks the first of the theme's text colours that is easy to
// read on bg, or else black or white, whichever reads best.
func readableOn(bg string, text ...string) string {
	best, bestC := "", 0.0
	for _, t := range append(text, "#000000", "#ffffff") {
		c := contrast(bg, t)
		if c >= minContrast {
			return t
		}
		if c > bestC {
			best, bestC = t, c
		}
	}
	return best
}

func rgb(hex string) (r, g, b float64) {
	h := strings.TrimPrefix(hex, "#")
	if len(h) == 3 {
		h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
	}
	n, _ := strconv.ParseUint(h, 16, 32)
	return float64(n >> 16 & 255), float64(n >> 8 & 255), float64(n & 255)
}

// mix is a with amount, and b with the rest.
func mix(a, b string, amount float64) string {
	ar, ag, ab := rgb(a)
	br, bg, bb := rgb(b)
	m := func(x, y float64) int { return int(math.Round(x*amount + y*(1-amount))) }
	return fmt.Sprintf("#%02x%02x%02x", m(ar, br), m(ag, bg), m(ab, bb))
}

// luminance is the WCAG relative luminance of a hex colour.
func luminance(hex string) float64 {
	r, g, b := rgb(hex)
	lin := func(c float64) float64 {
		c /= 255
		if c <= 0.03928 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(r) + 0.7152*lin(g) + 0.0722*lin(b)
}

// contrast is the WCAG contrast ratio of two hex colours, 1 to 21.
func contrast(a, b string) float64 {
	la, lb := luminance(a), luminance(b)
	return (max(la, lb) + 0.05) / (min(la, lb) + 0.05)
}
