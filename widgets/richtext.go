package widgets

import (
	"strings"

	"github.com/topcheer/go-opentui/core"
	"github.com/topcheer/go-opentui/textutil"
)

// Span is one styled run of text inside a RichText. Adjacent spans flow on the
// same visual line; a "\n" inside Text starts a new line.
type Span struct {
	Text  string
	Style core.Style
	Link  string
}

type RichTextOptions struct {
	Spans []Span
	// Style is the base style; a span with a zero Style renders in it, and a
	// span style overrides the fields it sets.
	Style core.Style
	Wrap  textutil.Mode
	// Truncate clips every line to the available width with an ellipsis. It is
	// meant for NoWrap single-line labels.
	Truncate bool
}

// RichText lays out styled spans with wrapping. Unlike Text (one string, one
// style) it can put a muted label and a normal value on the same line, colour
// a hash inside a log line, or underline a link. HeightFor matches Draw so it
// can be used inside VirtualList rows.
type RichText struct {
	Node *core.Node

	Spans    []Span
	Style    core.Style
	Wrap     textutil.Mode
	Truncate bool

	version  uint64
	cacheVer uint64
	cacheW   int
	cacheOK  bool
	cache    []richLine
}

func NewRichText(id string, opts RichTextOptions) *RichText {
	rt := &RichText{
		Node:     core.NewNode(id),
		Spans:    append([]Span(nil), opts.Spans...),
		Style:    opts.Style,
		Wrap:     opts.Wrap,
		Truncate: opts.Truncate,
	}
	rt.Node.MeasureFunc = rt.measure
	rt.Node.DrawFunc = rt.draw
	return rt
}

// SetSpans replaces the content (the slice is copied).
func (rt *RichText) SetSpans(spans []Span) {
	rt.Spans = append(rt.Spans[:0], spans...)
	rt.Invalidate()
}

func (rt *RichText) SetStyle(st core.Style) {
	rt.Style = st
	rt.Invalidate()
}

func (rt *RichText) SetWrap(mode textutil.Mode) {
	if rt.Wrap != mode {
		rt.Wrap = mode
		rt.Invalidate()
	}
}

func (rt *RichText) SetTruncate(on bool) {
	if rt.Truncate != on {
		rt.Truncate = on
		rt.Invalidate()
	}
}

// Invalidate drops the cached layout after direct field changes.
func (rt *RichText) Invalidate() {
	rt.version++
	rt.cache = nil
	rt.cacheW = -1
	rt.cacheOK = false
	rt.Node.MarkDirty()
}

// HeightFor returns the number of visual lines rendered at width.
func (rt *RichText) HeightFor(width int) int {
	return len(rt.lines(width))
}

// lines is one visual line of the laid-out content (a span cut at "\n").
func (rt *RichText) linesOfSpans() [][]richGlyph {
	var out [][]richGlyph
	cur := []richGlyph(nil)
	for _, sp := range rt.Spans {
		st := rt.Style
		if styleSet(sp.Style) {
			st = applyStyle(rt.Style, sp.Style)
		}
		parts := strings.Split(sp.Text, "\n")
		for i, p := range parts {
			if i > 0 {
				out = append(out, cur)
				cur = nil
			}
			cur = append(cur, glyphsFromText(p, st, sp.Link)...)
		}
	}
	return append(out, cur)
}

func (rt *RichText) lines(width int) []richLine {
	if width < 1 {
		width = 1
	}
	if rt.cacheOK && rt.cacheW == width {
		return rt.cache
	}
	var out []richLine
	for _, para := range rt.linesOfSpans() {
		for _, chunk := range wrapRichGlyphs(para, width, rt.Wrap) {
			if rt.Truncate {
				chunk = truncateGlyphs(chunk, width, rt.Style)
			}
			out = append(out, richLine{Glyphs: chunk})
		}
	}
	rt.cache = out
	rt.cacheW = width
	rt.cacheVer = rt.version
	rt.cacheOK = true
	return out
}

func (rt *RichText) measure(n *core.Node, availW int) (int, int) {
	lines := rt.lines(availW)
	maxW := 0
	for _, l := range lines {
		maxW = max(maxW, glyphsWidth(l.Glyphs))
	}
	if availW > 0 && maxW > availW {
		maxW = availW
	}
	return maxW, len(lines)
}

func (rt *RichText) draw(n *core.Node, ctx *core.DrawContext) {
	if n.Bounds.W <= 0 || n.Bounds.H <= 0 {
		return
	}
	if !rt.Style.Bg.IsDefault() {
		ctx.Fill(n.Bounds, core.Style{Bg: rt.Style.Bg})
	}
	drawRichLines(rt.lines(n.Bounds.W), n.Bounds, ctx)
}

// LinkAt returns the link target of the span under the given root coordinate.
func (rt *RichText) LinkAt(x, y int) string {
	return richLinkAt(rt.lines(rt.Node.Bounds.W), rt.Node.Bounds, x, y)
}
