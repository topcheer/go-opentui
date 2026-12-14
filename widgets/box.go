package widgets

import "github.com/topcheer/go-opentui/core"

type BoxOptions struct {
	Style       core.Style
	Border      bool
	BorderStyle core.Style
}

func NewBox(id string, opts BoxOptions) *core.Node {
	n := core.NewNode(id)
	if opts.Border {
		n.Style.Padding.Top++
		n.Style.Padding.Right++
		n.Style.Padding.Bottom++
		n.Style.Padding.Left++
	}
	if !opts.Style.Bg.IsDefault() || opts.Border {
		n.DrawFunc = func(n *core.Node, ctx *core.DrawContext) {
			if !opts.Style.Bg.IsDefault() {
				ctx.Fill(n.Bounds, core.Style{Bg: opts.Style.Bg})
			}
			if !opts.Border {
				return
			}
			if n.Bounds.W < 2 || n.Bounds.H < 2 {
				return
			}
			bs := opts.BorderStyle
			if bs.Fg.IsDefault() {
				bs.Fg = opts.Style.Fg
			}
			x1 := n.Bounds.X
			y1 := n.Bounds.Y
			x2 := n.Bounds.Right() - 1
			y2 := n.Bounds.Bottom() - 1
			for x := x1 + 1; x < x2; x++ {
				ctx.Text(x, y1, "─", bs, "")
				ctx.Text(x, y2, "─", bs, "")
			}
			for y := y1 + 1; y < y2; y++ {
				ctx.Text(x1, y, "│", bs, "")
				ctx.Text(x2, y, "│", bs, "")
			}
			ctx.Text(x1, y1, "╭", bs, "")
			ctx.Text(x2, y1, "╮", bs, "")
			ctx.Text(x1, y2, "╰", bs, "")
			ctx.Text(x2, y2, "╯", bs, "")
		}
	}
	return n
}
