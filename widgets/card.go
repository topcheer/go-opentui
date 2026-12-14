package widgets

import "github.com/topcheer/go-opentui/core"

type CardOptions struct {
	Style   core.Style
	Hover   core.Style
	OnClick func()
}

type Card struct {
	Node    *core.Node
	Style   core.Style
	Hover   core.Style
	OnClick func()
}

func NewCard(id string, opts CardOptions) *Card {
	c := &Card{
		Node:    core.NewNode(id),
		Style:   opts.Style,
		Hover:   opts.Hover,
		OnClick: opts.OnClick,
	}
	c.Node.DrawFunc = c.draw
	c.Node.EventFunc = c.event
	return c
}

func (c *Card) draw(n *core.Node, ctx *core.DrawContext) {
	st := c.Style
	if n.Hovered {
		if styleSet(c.Hover) {
			st = c.Hover
		} else {
			st.Reverse = true
		}
	}
	if !st.Bg.IsDefault() {
		ctx.Fill(n.Bounds, core.Style{Bg: st.Bg})
	}
}

func (c *Card) event(n *core.Node, ev *core.Event) bool {
	if ev.Type != core.EventMouse {
		return false
	}
	switch ev.Mouse.Action {
	case core.MouseEnter, core.MouseLeave:
		n.Hovered = ev.Mouse.Action == core.MouseEnter
		n.MarkDirty()
		return true
	case core.MouseClick:
		if c.OnClick != nil {
			c.OnClick()
		}
		return true
	}
	return false
}
