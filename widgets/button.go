package widgets

import (
	"github.com/topcheer/go-opentui/core"
	"github.com/topcheer/go-opentui/textutil"
)

type ButtonOptions struct {
	Label   string
	Style   core.Style
	Hover   core.Style
	Padding core.Insets
	OnClick func()
}

type Button struct {
	Node    *core.Node
	Label   string
	Style   core.Style
	Hover   core.Style
	Padding core.Insets
	OnClick func()
}

func NewButton(id string, opts ButtonOptions) *Button {
	b := &Button{
		Node:    core.NewNode(id),
		Label:   opts.Label,
		Style:   opts.Style,
		Hover:   opts.Hover,
		Padding: opts.Padding,
		OnClick: opts.OnClick,
	}
	b.Node.Focusable = true
	b.Node.MeasureFunc = b.measure
	b.Node.DrawFunc = b.draw
	b.Node.EventFunc = b.event
	b.Node.KeyFunc = b.key
	return b
}

func (b *Button) SetLabel(label string) {
	b.Label = label
	b.Node.MarkDirty()
}

func (b *Button) measure(n *core.Node, availW int) (int, int) {
	w := textutil.Width(b.Label) + b.Padding.Horizontal()
	h := 1 + b.Padding.Vertical()
	if availW > 0 && w > availW {
		w = availW
	}
	return w, h
}

func (b *Button) draw(n *core.Node, ctx *core.DrawContext) {
	st := b.Style
	if n.Hovered || n.Focused {
		if styleSet(b.Hover) {
			st = b.Hover
		} else {
			st.Reverse = true
		}
	}
	if !st.Bg.IsDefault() {
		ctx.Fill(n.Bounds, core.Style{Bg: st.Bg})
	}
	inner := n.Bounds.Inset(b.Padding)
	ctx.Text(inner.X, inner.Y, textutil.Truncate(b.Label, inner.W, "…"), st, "")
}

func (b *Button) event(n *core.Node, ev *core.Event) bool {
	switch ev.Type {
	case core.EventMouse:
		switch ev.Mouse.Action {
		case core.MouseEnter, core.MouseLeave:
			n.Hovered = ev.Mouse.Action == core.MouseEnter
			n.MarkDirty()
			return true
		case core.MouseClick:
			if b.OnClick != nil {
				b.OnClick()
			}
			return true
		}
	}
	return false
}

func styleSet(s core.Style) bool {
	return !s.Bg.IsDefault() || !s.Fg.IsDefault() || s.Bold || s.Dim || s.Italic || s.Underline || s.Reverse
}

func (b *Button) key(n *core.Node, ev *core.KeyEvent) bool {
	switch ev.Key {
	case core.KeyEnter, core.KeySpace:
		if b.OnClick != nil {
			b.OnClick()
		}
		return true
	case core.KeyRune:
		if ev.Mods == 0 && ev.Rune == ' ' {
			if b.OnClick != nil {
				b.OnClick()
			}
			return true
		}
	}
	return false
}
