package textutil

import (
	"strings"

	"github.com/rivo/uniseg"
)

type Mode uint8

const (
	NoWrap Mode = iota
	WrapChar
	WrapWord
)

func Width(s string) int {
	return uniseg.StringWidth(s)
}

func RuneWidth(r rune) int {
	return uniseg.StringWidth(string(r))
}

func Wrap(s string, width int, mode Mode) []string {
	if width <= 0 {
		return []string{""}
	}
	raw := strings.Split(s, "\n")
	var out []string
	for _, line := range raw {
		switch mode {
		case NoWrap:
			out = append(out, line)
		case WrapChar:
			out = append(out, wrapChar(line, width)...)
		case WrapWord:
			out = append(out, wrapWord(line, width)...)
		default:
			out = append(out, line)
		}
	}
	if len(out) == 0 {
		out = append(out, "")
	}
	return out
}

func wrapChar(line string, width int) []string {
	var out []string
	var cur strings.Builder
	curW := 0
	g := uniseg.NewGraphemes(line)
	for g.Next() {
		w := g.Width()
		if w <= 0 {
			continue
		}
		if curW > 0 && curW+w > width {
			out = append(out, cur.String())
			cur.Reset()
			curW = 0
		}
		cur.WriteString(g.Str())
		curW += w
	}
	if cur.Len() > 0 || len(out) == 0 {
		out = append(out, cur.String())
	}
	return out
}

type graphemeCell struct {
	s string
	w int
}

func wrapWord(line string, width int) []string {
	var cells []graphemeCell
	g := uniseg.NewGraphemes(line)
	for g.Next() {
		w := g.Width()
		if w <= 0 {
			continue
		}
		cells = append(cells, graphemeCell{s: g.Str(), w: w})
	}
	if len(cells) == 0 {
		return []string{""}
	}
	var out []string
	start := 0
	for start < len(cells) {
		w := 0
		end := start
		lastSpace := -1
		for end < len(cells) {
			cw := cells[end].w
			if w+cw > width && end > start {
				break
			}
			if cells[end].s == " " {
				lastSpace = end
			}
			w += cw
			end++
		}
		if end < len(cells) && lastSpace > start {
			end = lastSpace
		}
		var b strings.Builder
		for _, c := range cells[start:end] {
			b.WriteString(c.s)
		}
		out = append(out, strings.TrimRight(b.String(), " "))
		start = end
		for start < len(cells) && cells[start].s == " " {
			start++
		}
	}
	if len(out) == 0 {
		out = append(out, "")
	}
	return out
}

func Truncate(s string, width int, suffix string) string {
	if width <= 0 {
		return ""
	}
	if Width(s) <= width {
		return s
	}
	suffixW := Width(suffix)
	if suffixW > width {
		suffix = ""
		suffixW = 0
	}
	var b strings.Builder
	curW := 0
	g := uniseg.NewGraphemes(s)
	for g.Next() {
		w := g.Width()
		if w <= 0 {
			continue
		}
		if curW+w+suffixW > width {
			break
		}
		b.WriteString(g.Str())
		curW += w
	}
	b.WriteString(suffix)
	return b.String()
}

func Pad(s string, width int, suffix string) string {
	s = Truncate(s, width, suffix)
	w := Width(s)
	if w < width {
		s += strings.Repeat(" ", width-w)
	}
	return s
}
