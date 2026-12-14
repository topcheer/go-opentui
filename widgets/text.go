package widgets

import (
	"strings"

	"github.com/topcheer/go-opentui/core"
	"github.com/topcheer/go-opentui/textutil"
)

type TextAlign uint8

const (
	AlignLeft TextAlign = iota
	AlignCenter
	AlignRight
)

type TextOptions struct {
	Text     string
	Style    core.Style
	Wrap     textutil.Mode
	Align    TextAlign
	Truncate bool
	Link     string
}

type Text struct {
	Node  *core.Node
	Value string
	Style core.Style
	Wrap  textutil.Mode
	Align TextAlign
	Trunc bool
	Link  string

	cacheWidth int
	cacheText  string
	cacheLines []string
}

func NewText(id string, opts TextOptions) *Text {
	t := &Text{
		Node:  core.NewNode(id),
		Value: opts.Text,
		Style: opts.Style,
		Wrap:  opts.Wrap,
		Align: opts.Align,
		Trunc: opts.Truncate,
		Link:  opts.Link,
	}
	t.Node.MeasureFunc = t.measure
	t.Node.DrawFunc = t.draw
	return t
}

func (t *Text) SetText(s string) {
	if t.Value == s {
		return
	}
	t.Value = s
	t.Node.MarkDirty()
}

func (t *Text) SetStyle(st core.Style) {
	t.Style = st
	t.Node.MarkDirty()
}

func (t *Text) lines(width int) []string {
	if width < 0 {
		width = 0
	}
	if t.cacheText == t.Value && t.cacheWidth == width && t.cacheLines != nil {
		return t.cacheLines
	}
	var lines []string
	if t.Wrap == textutil.NoWrap {
		lines = strings.Split(t.Value, "\n")
	} else {
		lines = textutil.Wrap(t.Value, width, t.Wrap)
	}
	if len(lines) == 0 {
		lines = []string{""}
	}
	t.cacheWidth = width
	t.cacheText = t.Value
	t.cacheLines = lines
	return lines
}

func (t *Text) measure(n *core.Node, availW int) (int, int) {
	lines := t.lines(availW)
	maxW := 0
	for _, line := range lines {
		maxW = max(maxW, textutil.Width(line))
	}
	if len(lines) == 1 && t.Trunc && maxW > availW {
		maxW = availW
	}
	if availW > 0 && maxW > availW {
		maxW = availW
	}
	return maxW, len(lines)
}

func (t *Text) draw(n *core.Node, ctx *core.DrawContext) {
	w := n.Bounds.W
	h := n.Bounds.H
	if w <= 0 || h <= 0 {
		return
	}
	if !t.Style.Bg.IsDefault() {
		ctx.Fill(n.Bounds, core.Style{Bg: t.Style.Bg})
	}
	lines := t.lines(w)
	if len(lines) == 0 {
		return
	}
	y := n.Bounds.Y
	for i := 0; i < h && i < len(lines); i++ {
		line := lines[i]
		if t.Trunc {
			line = textutil.Truncate(line, w, "…")
		}
		lw := textutil.Width(line)
		x := n.Bounds.X
		switch t.Align {
		case AlignCenter:
			x += max(0, (w-lw)/2)
		case AlignRight:
			x += max(0, w-lw)
		}
		ctx.Text(x, y+i, line, t.Style, t.Link)
	}
}
