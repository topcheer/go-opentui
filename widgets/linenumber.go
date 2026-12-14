package widgets

import (
	"strconv"
	"strings"

	"github.com/topcheer/go-opentui/core"
	"github.com/topcheer/go-opentui/textutil"
)

// LineNumberOptions configures a standalone line-number gutter. Start is the
// first displayed number (default 1). Current highlights a 1-based line number
// (zero means no highlight; CurrentStyle falls back to reverse video).
// Separator is appended after each number and defaults to " ".
type LineNumberOptions struct {
	Start        int
	Count        int
	Style        core.Style
	Current      int
	CurrentStyle core.Style
	Separator    string
}

// LineNumber renders a right-aligned gutter of line numbers, one per row. It
// can sit next to a code viewer or inside a row-oriented virtual list; height
// is always Count.
type LineNumber struct {
	Node *core.Node

	Start        int
	Count        int
	Style        core.Style
	Current      int
	CurrentStyle core.Style
	Separator    string
}

func NewLineNumber(id string, opts LineNumberOptions) *LineNumber {
	ln := &LineNumber{
		Node:         core.NewNode(id),
		Start:        opts.Start,
		Count:        opts.Count,
		Style:        opts.Style,
		Current:      opts.Current,
		CurrentStyle: opts.CurrentStyle,
		Separator:    opts.Separator,
	}
	if ln.Start == 0 {
		ln.Start = 1
	}
	if ln.Count < 0 {
		ln.Count = 0
	}
	if ln.Separator == "" {
		ln.Separator = " "
	}
	ln.Node.MeasureFunc = ln.measure
	ln.Node.DrawFunc = ln.draw
	return ln
}

func (ln *LineNumber) SetCount(n int) {
	if n < 0 {
		n = 0
	}
	ln.Count = n
	ln.Node.MarkDirty()
}

func (ln *LineNumber) SetStart(start int) {
	ln.Start = start
	ln.Node.MarkDirty()
}

func (ln *LineNumber) SetCurrent(line int) {
	ln.Current = line
	ln.Node.MarkDirty()
}

// HeightFor returns the gutter height at any width: always Count rows.
func (ln *LineNumber) HeightFor(width int) int {
	return ln.Count
}

func (ln *LineNumber) digitWidth() int {
	last := ln.Start + max(0, ln.Count-1)
	if last < ln.Start {
		last = ln.Start
	}
	return len(strconv.Itoa(last))
}

func (ln *LineNumber) measure(n *core.Node, availW int) (int, int) {
	w := ln.digitWidth() + textutil.Width(ln.Separator)
	if availW > 0 && w > availW {
		w = availW
	}
	return w, ln.Count
}

func (ln *LineNumber) draw(n *core.Node, ctx *core.DrawContext) {
	if n.Bounds.W <= 0 || n.Bounds.H <= 0 || ln.Count == 0 {
		return
	}
	base := ln.Style
	if !base.Bg.IsDefault() {
		ctx.Fill(n.Bounds, core.Style{Bg: base.Bg})
	}
	sep := ln.Separator
	sepW := textutil.Width(sep)
	digits := max(ln.digitWidth(), n.Bounds.W-sepW)
	if digits < 1 {
		digits = 1
	}
	curStyle := ln.CurrentStyle
	if !styleSet(curStyle) {
		curStyle = base
		curStyle.Reverse = true
	} else {
		curStyle = applyStyle(base, curStyle)
	}
	for i := 0; i < ln.Count && i < n.Bounds.H; i++ {
		num := ln.Start + i
		st := base
		if ln.Current != 0 && num == ln.Current {
			st = curStyle
		}
		text := strings.Repeat(" ", max(0, digits-len(strconv.Itoa(num)))) + strconv.Itoa(num) + sep
		ctx.Text(n.Bounds.X, n.Bounds.Y+i, textutil.Truncate(text, n.Bounds.W, ""), st, "")
	}
}
