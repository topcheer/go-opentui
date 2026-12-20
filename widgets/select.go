package widgets

import (
	"github.com/topcheer/go-opentui/core"
	"github.com/topcheer/go-opentui/textutil"
)

type SelectItem struct {
	ID          string
	Label       string
	Description string
	Disabled    bool
	Data        any
}

type SelectOptions struct {
	Items         []SelectItem
	Style         core.Style
	SelectedStyle core.Style
	HoverStyle    core.Style
	Description   core.Style
	Padding       core.Insets
	// MaxVisible bounds the number of rendered rows; zero shows all items.
	// The window follows keyboard selection and mouse wheel movement.
	MaxVisible int
	OnSelect   func(item SelectItem, index int)
	OnMove     func(index int)
}

type Select struct {
	Node     *core.Node
	Items    []SelectItem
	Style    core.Style
	Selected core.Style
	Hover    core.Style
	Desc     core.Style
	Padding  core.Insets
	OnSelect func(SelectItem, int)
	OnMove   func(int)

	maxVisible  int
	windowStart int
	selected    int
	rows        []*core.Node
}

func NewSelect(id string, opts SelectOptions) *Select {
	s := &Select{
		Node:       core.NewNode(id),
		Items:      opts.Items,
		Style:      opts.Style,
		Selected:   opts.SelectedStyle,
		Hover:      opts.HoverStyle,
		Desc:       opts.Description,
		Padding:    opts.Padding,
		OnSelect:   opts.OnSelect,
		OnMove:     opts.OnMove,
		maxVisible: opts.MaxVisible,
	}
	s.Node.Style.Direction = core.Column
	s.Node.Focusable = true
	s.Node.KeyFunc = s.key
	s.Node.EventFunc = s.event
	s.rebuild()
	return s
}

func (s *Select) SetItems(items []SelectItem) {
	s.Items = items
	s.selected = 0
	s.windowStart = 0
	s.rebuild()
}

// SetMaxVisible bounds the rendered rows to n (zero shows every item) and
// re-windows around the current selection. Call it when the space available to
// the Select changes so the list fills its pane instead of a fixed row count.
func (s *Select) SetMaxVisible(n int) {
	if n < 0 {
		n = 0
	}
	if n == s.maxVisible {
		return
	}
	s.maxVisible = n
	s.rebuild()
}

func (s *Select) SelectedIndex() int {
	return s.selected
}

// VisibleRows reports how many rows the current window renders: every item,
// or MaxVisible when the list is longer.
func (s *Select) VisibleRows() int {
	start, end := s.windowRange()
	return end - start
}

func (s *Select) SelectedItem() (SelectItem, bool) {
	if s.selected < 0 || s.selected >= len(s.Items) {
		return SelectItem{}, false
	}
	return s.Items[s.selected], true
}

func (s *Select) SetSelected(index int) {
	if index < 0 || index >= len(s.Items) || index == s.selected {
		return
	}
	s.selected = index
	if s.Items[index].Disabled {
		s.snapToEnabled()
		if s.selected == index {
			return
		}
	}
	start, end := s.windowRange()
	if start != s.windowStart || len(s.rows) != end-start {
		s.rebuild()
	} else {
		for _, r := range s.rows {
			r.MarkDirty()
		}
	}
	if s.OnMove != nil {
		s.OnMove(index)
	}
}

func (s *Select) windowRange() (int, int) {
	n := len(s.Items)
	if n == 0 {
		return 0, 0
	}
	if s.maxVisible <= 0 || s.maxVisible >= n {
		return 0, n
	}
	start := s.windowStart
	if start < 0 {
		start = 0
	}
	if start > n-s.maxVisible {
		start = n - s.maxVisible
	}
	if s.selected < start {
		start = s.selected
	}
	if s.selected >= start+s.maxVisible {
		start = s.selected - s.maxVisible + 1
	}
	end := min(n, start+s.maxVisible)
	return start, end
}

// snapToEnabled moves the selection off a disabled row (a group header) to
// the nearest enabled one, forward first. Disabled rows are never selected:
// the keyboard and mouse skip them, and so do SetItems/SetSelected.
func (s *Select) snapToEnabled() {
	if s.selected < 0 || s.selected >= len(s.Items) || !s.Items[s.selected].Disabled {
		return
	}
	for i := s.selected; i < len(s.Items); i++ {
		if !s.Items[i].Disabled {
			s.selected = i
			return
		}
	}
	for i := s.selected; i >= 0; i-- {
		if !s.Items[i].Disabled {
			s.selected = i
			return
		}
	}
}

func (s *Select) rebuild() {
	s.snapToEnabled()
	start, end := s.windowRange()
	s.windowStart = start
	s.Node.ClearChildren()
	s.rows = s.rows[:0]
	for i := start; i < end; i++ {
		index := i
		row := core.NewNode(s.Node.ID + ".row." + itoa(index))
		row.Style.Height = core.Px(1)
		row.Style.FlexShrink = 0
		row.DrawFunc = func(n *core.Node, ctx *core.DrawContext) {
			s.drawRow(index, n, ctx)
		}
		row.EventFunc = func(n *core.Node, ev *core.Event) bool {
			return s.rowEvent(index, n, ev)
		}
		s.rows = append(s.rows, row)
		s.Node.AddChild(row)
	}
}

func (s *Select) event(n *core.Node, ev *core.Event) bool {
	if ev.Type != core.EventMouse || ev.Mouse.Action != core.MouseScroll {
		return false
	}
	if ev.Mouse.Scroll < 0 {
		s.move(-1)
	} else {
		s.move(1)
	}
	return true
}

func (s *Select) drawRow(index int, n *core.Node, ctx *core.DrawContext) {
	if index < 0 || index >= len(s.Items) {
		return
	}
	item := s.Items[index]
	st := s.Style
	if index == s.selected {
		if styleSet(s.Selected) {
			st = s.Selected
		} else {
			st.Reverse = true
		}
	} else if n.Hovered && styleSet(s.Hover) {
		st = s.Hover
	}
	if item.Disabled {
		st.Dim = true
	}
	if !st.Bg.IsDefault() {
		ctx.Fill(n.Bounds, core.Style{Bg: st.Bg})
	}
	x := n.Bounds.X + s.Padding.Left
	w := n.Bounds.W - s.Padding.Horizontal()
	label := textutil.Truncate(item.Label, w, "…")
	ctx.Text(x, n.Bounds.Y, label, st, "")
	if item.Description != "" {
		lw := textutil.Width(label)
		rest := w - lw - 2
		if rest > 4 {
			desc := textutil.Truncate(item.Description, rest, "…")
			dst := s.Desc
			if dst.Fg.IsDefault() {
				dst = st
				dst.Dim = true
			}
			ctx.Text(x+lw+2, n.Bounds.Y, desc, dst, "")
		}
	}
}

func (s *Select) rowEvent(index int, n *core.Node, ev *core.Event) bool {
	if ev.Type != core.EventMouse {
		return false
	}
	if index < 0 || index >= len(s.Items) {
		return false
	}
	item := s.Items[index]
	switch ev.Mouse.Action {
	case core.MouseEnter:
		n.Hovered = true
		n.MarkDirty()
		if !item.Disabled {
			s.SetSelected(index)
		}
		return true
	case core.MouseLeave:
		n.Hovered = false
		n.MarkDirty()
		return true
	case core.MouseDown:
		if !item.Disabled {
			s.SetSelected(index)
		}
		return true
	case core.MouseClick:
		if item.Disabled {
			return true
		}
		s.SetSelected(index)
		if s.OnSelect != nil {
			s.OnSelect(item, index)
		}
		return true
	}
	return false
}

func (s *Select) key(n *core.Node, ev *core.KeyEvent) bool {
	switch ev.Key {
	case core.KeyUp:
		s.move(-1)
		return true
	case core.KeyDown:
		s.move(1)
		return true
	case core.KeyHome:
		s.moveTo(0, 1)
		return true
	case core.KeyEnd:
		s.moveTo(len(s.Items)-1, -1)
		return true
	case core.KeyEnter:
		item, ok := s.SelectedItem()
		if ok && !item.Disabled && s.OnSelect != nil {
			s.OnSelect(item, s.selected)
		}
		return true
	}
	return false
}

func (s *Select) move(dir int) {
	if len(s.Items) == 0 {
		return
	}
	s.moveTo(s.selected+dir, dir)
}

func (s *Select) moveTo(start, dir int) {
	if len(s.Items) == 0 {
		return
	}
	i := start
	for i >= 0 && i < len(s.Items) {
		if !s.Items[i].Disabled {
			s.SetSelected(i)
			return
		}
		i += dir
	}
}

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	neg := v < 0
	if neg {
		v = -v
	}
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
