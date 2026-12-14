package widgets

import "github.com/topcheer/go-opentui/core"

type ScrollBoxOptions struct {
	Background    core.Style
	Scrollbar     core.Style
	StickyBottom  bool
	ShowScrollbar bool
	Step          int
}

type ScrollBox struct {
	Node          *core.Node
	Content       *core.Node
	StickyBottom  bool
	ShowScrollbar bool
	Step          int
	Background    core.Style
	Scrollbar     core.Style

	offset     int
	applied    int
	maxOffset  int
	viewportH  int
	contentH   int
	dragging   bool
	autoFollow bool
}

func NewScrollBox(id string, opts ScrollBoxOptions) *ScrollBox {
	s := &ScrollBox{
		Node:          core.NewNode(id),
		Content:       core.NewNode(id + ".content"),
		StickyBottom:  opts.StickyBottom,
		ShowScrollbar: opts.ShowScrollbar,
		Step:          opts.Step,
		Background:    opts.Background,
		Scrollbar:     opts.Scrollbar,
		autoFollow:    opts.StickyBottom,
	}
	if s.Step <= 0 {
		s.Step = 1
	}
	if !styleSet(s.Scrollbar) {
		s.Scrollbar = core.Style{Fg: core.Palette(240), Dim: true}
	}
	s.Node.Style.Direction = core.Column
	s.Node.ClipChildren = true
	if s.ShowScrollbar {
		s.Node.Style.Padding.Right++
	}
	s.Content.Style.Direction = core.Column
	s.Content.Style.FlexShrink = 0
	s.Node.AddChild(s.Content)
	s.Node.DrawFunc = s.draw
	s.Node.EventFunc = s.event
	s.Node.BlockSelection = true
	s.Node.OnLayoutFunc = s.layout
	return s
}

func (s *ScrollBox) Append(child *core.Node) {
	s.Content.AddChild(child)
	if s.StickyBottom && s.autoFollow {
		s.offset = max(s.offset, s.maxOffset)
	}
	s.Node.MarkDirty()
}

func (s *ScrollBox) Clear() {
	s.Content.ClearChildren()
	s.offset = 0
	s.applied = 0
	s.maxOffset = 0
	s.Node.MarkDirty()
}

func (s *ScrollBox) ScrollToBottom() {
	s.autoFollow = true
	s.shiftTo(s.maxOffset)
	s.Node.MarkDirty()
}

func (s *ScrollBox) ScrollToTop() {
	s.autoFollow = false
	s.shiftTo(0)
	s.Node.MarkDirty()
}

// ScrollBy moves the viewport by delta rows (positive scrolls toward the
// bottom), clamped to the content bounds. Sticky-bottom auto-follow turns off
// while scrolled away from the bottom and re-arms at the bottom.
func (s *ScrollBox) ScrollBy(delta int) {
	if delta == 0 || s.maxOffset <= 0 {
		return
	}
	s.shiftTo(s.offset + delta)
	s.autoFollow = s.offset >= s.maxOffset
	s.Node.MarkDirty()
}

func (s *ScrollBox) Offset() int {
	return s.offset
}

func (s *ScrollBox) MaxOffset() int {
	return s.maxOffset
}

func (s *ScrollBox) layout(n *core.Node) {
	inner := n.Bounds.Inset(n.Style.Padding)
	viewport := max(0, inner.H)
	contentH := s.Content.Bounds.H
	maxOff := max(0, contentH-viewport)
	wasAtBottom := maxOff > 0 && s.offset >= maxOff

	s.viewportH = viewport
	s.contentH = contentH
	s.maxOffset = maxOff
	if s.StickyBottom && (s.autoFollow || wasAtBottom) {
		s.offset = maxOff
		s.autoFollow = true
	}
	s.offset = clamp(s.offset, 0, maxOff)
	s.applied = 0
	s.shiftTo(s.offset)
}

func (s *ScrollBox) shiftTo(offset int) {
	offset = clamp(offset, 0, s.maxOffset)
	delta := offset - s.applied
	if delta != 0 {
		translate(s.Content, -delta)
		s.applied = offset
	}
	s.offset = offset
}

func (s *ScrollBox) event(n *core.Node, ev *core.Event) bool {
	if ev.Type != core.EventMouse {
		return false
	}
	m := &ev.Mouse
	switch m.Action {
	case core.MouseScroll:
		s.shiftTo(s.offset + m.Scroll*s.Step*3)
		s.autoFollow = s.offset >= s.maxOffset
		n.MarkDirty()
		return true
	case core.MouseDown:
		if s.ShowScrollbar && s.contentH > s.viewportH && m.X == n.Bounds.Right()-1 {
			s.dragging = true
			s.setFromY(m.Y)
			return true
		}
	case core.MouseMove:
		if s.dragging {
			s.setFromY(m.Y)
			return true
		}
	case core.MouseUp:
		if s.dragging {
			s.dragging = false
			return true
		}
	}
	return false
}

func (s *ScrollBox) setFromY(y int) {
	if s.maxOffset <= 0 || s.viewportH <= 0 || s.contentH <= 0 {
		return
	}
	inner := s.Node.Bounds.Inset(s.Node.Style.Padding)
	thumbH := max(1, s.viewportH*s.viewportH/s.contentH)
	rangeH := s.viewportH - thumbH
	if rangeH <= 0 {
		return
	}
	rel := clamp(y-inner.Y, 0, rangeH)
	s.shiftTo(rel * s.maxOffset / rangeH)
	s.autoFollow = s.offset >= s.maxOffset
	s.Node.MarkDirty()
}

func (s *ScrollBox) draw(n *core.Node, ctx *core.DrawContext) {
	if !s.Background.Bg.IsDefault() {
		ctx.Fill(n.Bounds, core.Style{Bg: s.Background.Bg})
	}
	if !s.ShowScrollbar || s.contentH <= s.viewportH || s.viewportH <= 0 {
		return
	}
	inner := n.Bounds.Inset(n.Style.Padding)
	x := n.Bounds.Right() - 1
	thumbH := max(1, s.viewportH*s.viewportH/s.contentH)
	rangeH := s.viewportH - thumbH
	thumbTop := inner.Y
	if rangeH > 0 {
		thumbTop = inner.Y + s.offset*rangeH/max(1, s.maxOffset)
	}
	for y := inner.Y; y < inner.Y+s.viewportH; y++ {
		glyph := "│"
		st := s.Scrollbar
		if y >= thumbTop && y < thumbTop+thumbH {
			glyph = "█"
			st = core.Style{Fg: s.Scrollbar.Fg}
		}
		ctx.Text(x, y, glyph, st, "")
	}
}

func translate(n *core.Node, dy int) {
	n.Bounds.Y += dy
	for _, c := range n.ChildNodes {
		translate(c, dy)
	}
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
