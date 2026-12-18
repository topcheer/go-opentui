package widgets

import (
	"github.com/rivo/uniseg"
	"github.com/topcheer/go-opentui/core"
	"github.com/topcheer/go-opentui/textutil"
)

// richGlyph is one grapheme cluster positioned on a rich text line.
// Markdown and CodeBlock both lay out into []richLine so height
// measurement and rendering share the exact same wrapping code.
type richGlyph struct {
	Text  string
	W     int
	Style core.Style
	Link  string
}

type richLine struct {
	Glyphs []richGlyph
	Bg     core.Color // optional full-width line background
}

func glyphsFromText(s string, st core.Style, link string) []richGlyph {
	var out []richGlyph
	g := uniseg.NewGraphemes(s)
	for g.Next() {
		w := g.Width()
		if w <= 0 {
			continue
		}
		out = append(out, richGlyph{Text: g.Str(), W: w, Style: st, Link: link})
	}
	return out
}

func glyphsWidth(gs []richGlyph) int {
	w := 0
	for _, g := range gs {
		w += g.W
	}
	return w
}

func leadingSpaces(n int) []richGlyph {
	if n <= 0 {
		return nil
	}
	out := make([]richGlyph, n)
	for i := range out {
		out[i] = richGlyph{Text: " ", W: 1}
	}
	return out
}

// wrapGlyphs word-wraps styled glyphs to width. Long words and CJK runs
// without spaces are broken at the boundary. At least one line is returned.
func wrapGlyphs(gs []richGlyph, width int) [][]richGlyph {
	if width < 1 {
		width = 1
	}
	if len(gs) == 0 {
		return [][]richGlyph{nil}
	}
	var out [][]richGlyph
	start := 0
	for start < len(gs) {
		for start < len(gs) && gs[start].Text == " " {
			start++
		}
		if start >= len(gs) {
			break
		}
		w := 0
		end := start
		lastSpace := -1
		for end < len(gs) {
			gw := gs[end].W
			if w+gw > width && end > start {
				break
			}
			if gs[end].Text == " " {
				lastSpace = end
			}
			w += gw
			end++
		}
		if end < len(gs) && lastSpace > start {
			end = lastSpace
		}
		lineEnd := end
		for lineEnd > start && gs[lineEnd-1].Text == " " {
			lineEnd--
		}
		out = append(out, gs[start:lineEnd])
		start = end
	}
	if len(out) == 0 {
		out = append(out, nil)
	}
	return out
}

// wrapGlyphsChar hard-wraps at the cell boundary, ignoring word breaks.
func wrapGlyphsChar(gs []richGlyph, width int) [][]richGlyph {
	if width < 1 {
		width = 1
	}
	if len(gs) == 0 {
		return [][]richGlyph{nil}
	}
	var out [][]richGlyph
	start := 0
	for start < len(gs) {
		w := 0
		end := start
		for end < len(gs) {
			gw := gs[end].W
			if w+gw > width && end > start {
				break
			}
			w += gw
			end++
		}
		out = append(out, gs[start:end])
		start = end
	}
	return out
}

func truncateGlyphs(gs []richGlyph, width int, st core.Style) []richGlyph {
	if width <= 0 {
		return nil
	}
	if glyphsWidth(gs) <= width {
		return gs
	}
	target := width - 1
	out := make([]richGlyph, 0, len(gs)+1)
	w := 0
	for _, g := range gs {
		if w+g.W > target {
			break
		}
		out = append(out, g)
		w += g.W
	}
	out = append(out, richGlyph{Text: "…", W: 1, Style: st})
	return out
}

// wrapGlyphsWithPrefix wraps content under a hanging prefix. prefixFirst is
// used on the first line, prefixRest on continuation lines; both are expected
// to have the same display width (markers are padded to match).
func wrapGlyphsWithPrefix(prefixFirst, prefixRest, content []richGlyph, width int, mode textutil.Mode) []richLine {
	prefixW := max(glyphsWidth(prefixFirst), glyphsWidth(prefixRest))
	chunks := wrapRichGlyphs(content, max(1, width-prefixW), mode)
	lines := make([]richLine, 0, len(chunks))
	for i, chunk := range chunks {
		p := prefixFirst
		if i > 0 {
			p = prefixRest
		}
		gl := make([]richGlyph, 0, len(p)+len(chunk))
		gl = append(gl, p...)
		gl = append(gl, chunk...)
		lines = append(lines, richLine{Glyphs: gl})
	}
	return lines
}

// wrapRichGlyphs applies the text wrapping mode to already-laid-out glyphs.
// NoWrap keeps the original line intact (draw clips it to the node bounds);
// WrapChar breaks at the cell boundary; WrapWord uses word boundaries.
func wrapRichGlyphs(gs []richGlyph, width int, mode textutil.Mode) [][]richGlyph {
	switch mode {
	case textutil.NoWrap:
		if len(gs) == 0 {
			return [][]richGlyph{nil}
		}
		return [][]richGlyph{gs}
	case textutil.WrapChar:
		return wrapGlyphsChar(gs, width)
	default:
		return wrapGlyphs(gs, width)
	}
}

func drawRichLines(lines []richLine, r core.Rect, ctx *core.DrawContext) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	for i := 0; i < r.H && i < len(lines); i++ {
		line := lines[i]
		y := r.Y + i
		// Fill mutates ctx.Bg, which TextGlyph then uses as the default
		// background for glyphs with no explicit style. Use a per-line copy so
		// a code block's background cannot leak into the following paragraph,
		// heading or separator.
		lineCtx := *ctx
		if !line.Bg.IsDefault() {
			lineCtx.Fill(core.Rect{X: r.X, Y: y, W: r.W, H: 1}, core.Style{Bg: line.Bg})
		}
		x := r.X
		for _, g := range line.Glyphs {
			if x >= r.Right() {
				break
			}
			x = lineCtx.TextGlyph(x, y, g.Text, g.W, g.Style, g.Link)
		}
	}
}

func richLinkAt(lines []richLine, r core.Rect, x, y int) string {
	i := y - r.Y
	if i < 0 || i >= len(lines) {
		return ""
	}
	gx := r.X
	for _, g := range lines[i].Glyphs {
		if x >= gx && x < gx+g.W {
			return g.Link
		}
		gx += g.W
	}
	return ""
}

func applyStyle(base, ov core.Style) core.Style {
	out := base
	if !ov.Fg.IsDefault() {
		out.Fg = ov.Fg
	}
	if !ov.Bg.IsDefault() {
		out.Bg = ov.Bg
	}
	out.Bold = out.Bold || ov.Bold
	out.Dim = out.Dim || ov.Dim
	out.Italic = out.Italic || ov.Italic
	out.Underline = out.Underline || ov.Underline
	out.Reverse = out.Reverse || ov.Reverse
	return out
}
