package widgets

import (
	"fmt"
	"sort"

	"github.com/topcheer/go-opentui/core"
	"github.com/topcheer/go-opentui/layout"
)

type VirtualListOptions struct {
	Background      core.Style
	Scrollbar       core.Style
	StickyBottom    bool
	ShowScrollbar   bool
	Step            int
	FixedItemHeight int
	HeightFor       func(index, width int) int
	Build           func(index int) *core.Node
}

type heightCache struct {
	heights []int
	prefix  []int
}

type VirtualList struct {
	Node *core.Node

	HeightFor func(index, width int) int
	Build     func(index int) *core.Node

	StickyBottom    bool
	ShowScrollbar   bool
	Step            int
	FixedItemHeight int
	Background      core.Style
	Scrollbar       core.Style

	count      int
	heights    []int
	prefix     []int
	measuredW  int
	otherCache map[int]*heightCache
	offset     int
	maxOffset  int
	viewportH  int
	contentH   int
	rows       map[int]*core.Node
	dragging   bool
	autoFollow bool
	pending    int
}

func NewVirtualList(id string, opts VirtualListOptions) *VirtualList {
	l := &VirtualList{
		Node:            core.NewNode(id),
		HeightFor:       opts.HeightFor,
		Build:           opts.Build,
		StickyBottom:    opts.StickyBottom,
		ShowScrollbar:   opts.ShowScrollbar,
		Step:            opts.Step,
		FixedItemHeight: opts.FixedItemHeight,
		Background:      opts.Background,
		Scrollbar:       opts.Scrollbar,
		rows:            make(map[int]*core.Node),
		otherCache:      make(map[int]*heightCache),
		measuredW:       -1,
		autoFollow:      opts.StickyBottom,
		pending:         -1,
	}
	if l.Step <= 0 {
		l.Step = 1
	}
	if l.FixedItemHeight <= 0 {
		l.FixedItemHeight = 1
	}
	if l.HeightFor == nil {
		height := l.FixedItemHeight
		l.HeightFor = func(index, width int) int { return height }
	}
	if !styleSet(l.Scrollbar) {
		l.Scrollbar = core.Style{Fg: core.Palette(240), Dim: true}
	}
	l.Node.Style.Direction = core.Column
	l.Node.ClipChildren = true
	if l.ShowScrollbar {
		l.Node.Style.Padding.Right++
	}
	l.Node.DrawFunc = l.draw
	l.Node.EventFunc = l.event
	l.Node.BlockSelection = true
	l.Node.OnLayoutFunc = l.layout
	return l
}

func (l *VirtualList) Count() int {
	return l.count
}

func (l *VirtualList) Offset() int {
	return l.offset
}

func (l *VirtualList) MaxOffset() int {
	return l.maxOffset
}

// SetCount changes the number of items. Growing keeps all cached heights so
// only the appended rows are measured at layout time; shrinking truncates
// caches and removes rows outside the new range.
func (l *VirtualList) SetCount(n int) {
	if n < 0 {
		n = 0
	}
	if n < l.count {
		for index, row := range l.rows {
			if index >= n {
				l.Node.RemoveChild(row)
				delete(l.rows, index)
			}
		}
	}
	l.count = n
	if len(l.heights) > n {
		l.heights = l.heights[:n]
		l.prefix = l.prefix[:min(len(l.prefix), n+1)]
	}
	for _, c := range l.otherCache {
		if len(c.heights) > n {
			c.heights = c.heights[:n]
			c.prefix = c.prefix[:min(len(c.prefix), n+1)]
		}
	}
	l.Node.MarkDirty()
}

func (l *VirtualList) Reload(n int) {
	for _, row := range l.rows {
		l.Node.RemoveChild(row)
	}
	l.rows = make(map[int]*core.Node)
	l.count = max(0, n)
	l.heights = nil
	l.prefix = nil
	l.measuredW = -1
	l.otherCache = make(map[int]*heightCache)
	l.offset = 0
	l.maxOffset = 0
	l.autoFollow = l.StickyBottom
	l.pending = -1
	l.Node.MarkDirty()
}

// Invalidate drops all cached heights (every row is re-measured on the next
// layout). Use this when many rows changed at once.
func (l *VirtualList) Invalidate() {
	l.heights = nil
	l.prefix = nil
	l.measuredW = -1
	l.otherCache = make(map[int]*heightCache)
	l.Node.MarkDirty()
}

// ItemChanged re-measures a single row (at the last measured width) and
// updates the prefix sums without touching other rows. Cached layouts for
// other widths are dropped lazily.
func (l *VirtualList) ItemChanged(index int) {
	if index < 0 || index >= l.count {
		return
	}
	l.otherCache = make(map[int]*heightCache)
	if l.measuredW < 0 || len(l.heights) <= index || len(l.prefix) <= index+1 {
		l.Node.MarkDirty()
		return
	}
	h := l.HeightFor(index, l.measuredW)
	if h < 0 {
		h = 0
	}
	l.heights[index] = h
	l.prefix[index+1] = l.prefix[index] + h
	for i := index + 1; i < len(l.heights); i++ {
		l.prefix[i+1] = l.prefix[i] + l.heights[i]
	}
	l.Node.MarkDirty()
}

// Refresh drops the cached row node for index, re-measures that row, and
// rebuilds it on the next layout without resetting the scroll offset or
// touching other rows. Use it when a visible row's content or structure changes
// (for example a streaming assistant block or an expanded tool result).
func (l *VirtualList) Refresh(index int) {
	if index < 0 || index >= l.count {
		return
	}
	if row, ok := l.rows[index]; ok {
		l.Node.RemoveChild(row)
		delete(l.rows, index)
	}
	l.ItemChanged(index)
}

// ScrollBy moves the viewport by delta pixels (positive scrolls toward the
// newest/bottom rows), clamped to the content bounds. It disables auto-follow
// unless the list lands back at a sticky bottom.
func (l *VirtualList) ScrollBy(delta int) {
	if delta == 0 {
		return
	}
	if l.measuredW < 0 || len(l.prefix) < l.count+1 {
		return
	}
	l.autoFollow = false
	l.offset = clamp(l.offset+delta, 0, l.maxOffset)
	if l.StickyBottom && l.offset >= l.maxOffset {
		l.autoFollow = true
	}
	l.pending = -1
	l.Node.MarkDirty()
}

func (l *VirtualList) ScrollToBottom() {
	l.autoFollow = true
	l.offset = l.maxOffset
	l.pending = -1
	l.Node.MarkDirty()
}

func (l *VirtualList) ScrollToTop() {
	l.autoFollow = false
	l.offset = 0
	l.pending = -1
	l.Node.MarkDirty()
}

func (l *VirtualList) ScrollToIndex(index int) {
	if index < 0 {
		index = 0
	}
	if index >= l.count {
		index = max(0, l.count-1)
	}
	l.autoFollow = false
	if l.measuredW < 0 || len(l.heights) <= index || len(l.prefix) <= index {
		l.pending = index
		l.Node.MarkDirty()
		return
	}
	l.offset = clamp(l.prefix[index], 0, l.maxOffset)
	l.pending = -1
	l.Node.MarkDirty()
}

func (l *VirtualList) VisibleIndices() []int {
	out := make([]int, 0, len(l.rows))
	for index := range l.rows {
		out = append(out, index)
	}
	sort.Ints(out)
	return out
}

func (l *VirtualList) layout(n *core.Node) {
	inner := n.Bounds.Inset(n.Style.Padding)
	if inner.W < 0 {
		inner.W = 0
	}
	l.ensureHeights(inner.W)
	l.viewportH = max(0, inner.H)
	l.contentH = l.prefix[l.count]
	oldMax := l.maxOffset
	l.maxOffset = max(0, l.contentH-l.viewportH)
	wasAtBottom := oldMax > 0 && l.offset >= oldMax
	if l.StickyBottom && (l.autoFollow || wasAtBottom) {
		l.offset = l.maxOffset
		l.autoFollow = true
	}
	l.offset = clamp(l.offset, 0, l.maxOffset)
	if l.pending >= 0 && l.pending < l.count {
		l.offset = clamp(l.prefix[l.pending], 0, l.maxOffset)
		l.pending = -1
	}
	l.syncRows(inner)
}

// ensureHeights makes sure heights/prefix describe l.count rows at width.
// It is incremental: matching-width layouts only measure appended rows, and
// previous widths are restored from a small cache when present.
func (l *VirtualList) ensureHeights(width int) {
	if l.measuredW != width {
		var restored *heightCache
		if l.otherCache != nil {
			restored = l.otherCache[width]
			delete(l.otherCache, width)
		}
		if l.measuredW >= 0 && l.heights != nil {
			if l.otherCache == nil {
				l.otherCache = make(map[int]*heightCache)
			}
			l.otherCache[l.measuredW] = &heightCache{heights: l.heights, prefix: l.prefix}
			l.evictCaches()
		}
		if restored != nil {
			l.heights = restored.heights
			l.prefix = restored.prefix
		} else {
			l.heights = make([]int, 0, l.count)
			l.prefix = make([]int, 1, l.count+1)
		}
		l.measuredW = width
	}
	if l.heights == nil {
		l.heights = make([]int, 0, l.count)
	}
	if l.prefix == nil {
		l.prefix = make([]int, 1, l.count+1)
	}
	if len(l.heights) > l.count {
		l.heights = l.heights[:l.count]
		l.prefix = l.prefix[:l.count+1]
	}
	if len(l.prefix) > len(l.heights)+1 {
		l.prefix = l.prefix[:len(l.heights)+1]
	}
	for i := len(l.heights); i < l.count; i++ {
		h := l.HeightFor(i, width)
		if h < 0 {
			h = 0
		}
		l.heights = append(l.heights, h)
		if len(l.prefix) == i {
			l.prefix = append(l.prefix, 0)
		}
		if len(l.prefix) == i+1 {
			l.prefix = append(l.prefix, l.prefix[i]+h)
		} else {
			l.prefix[i+1] = l.prefix[i] + h
		}
	}
	if len(l.prefix) < l.count+1 {
		for len(l.prefix) <= l.count {
			prev := l.prefix[len(l.prefix)-1]
			i := len(l.prefix) - 1
			if i < len(l.heights) {
				prev += l.heights[i]
			}
			l.prefix = append(l.prefix, prev)
		}
	}
}

func (l *VirtualList) evictCaches() {
	for len(l.otherCache) > 3 {
		for k := range l.otherCache {
			delete(l.otherCache, k)
			break
		}
	}
}

func (l *VirtualList) syncRows(inner core.Rect) {
	if l.count == 0 || l.viewportH <= 0 {
		for index, row := range l.rows {
			l.Node.RemoveChild(row)
			delete(l.rows, index)
		}
		return
	}
	top := l.offset
	bottom := l.offset + l.viewportH
	start := sort.Search(l.count, func(i int) bool {
		return l.prefix[i+1] > top
	})
	end := sort.Search(l.count, func(i int) bool {
		return l.prefix[i] >= bottom
	})
	if start >= l.count {
		start = l.count - 1
	}
	if end <= start {
		end = start + 1
	}
	for index, row := range l.rows {
		if index < start || index >= end {
			l.Node.RemoveChild(row)
			delete(l.rows, index)
		}
	}
	for i := start; i < end && i < l.count; i++ {
		row := l.rows[i]
		if row == nil {
			row = l.buildRow(i)
			l.rows[i] = row
			l.Node.AddChild(row)
		}
		rowH := l.heights[i]
		rect := core.Rect{
			X: inner.X,
			Y: inner.Y + l.prefix[i] - l.offset,
			W: inner.W,
			H: rowH,
		}
		row.SetBounds(rect)
		layout.Place(row, rect)
	}
}

func (l *VirtualList) buildRow(index int) *core.Node {
	var row *core.Node
	if l.Build != nil {
		row = l.Build(index)
	}
	if row == nil {
		row = core.NewNode(fmt.Sprintf("%s.row.%d", l.Node.ID, index))
	}
	row.SkipLayout = true
	return row
}

func (l *VirtualList) event(n *core.Node, ev *core.Event) bool {
	if ev.Type != core.EventMouse {
		return false
	}
	m := &ev.Mouse
	switch m.Action {
	case core.MouseScroll:
		l.autoFollow = false
		l.offset = clamp(l.offset+m.Scroll*l.Step*3, 0, l.maxOffset)
		if l.offset >= l.maxOffset && l.StickyBottom {
			l.autoFollow = true
		}
		n.MarkDirty()
		return true
	case core.MouseDown:
		if l.ShowScrollbar && l.contentH > l.viewportH && m.X == n.Bounds.Right()-1 {
			l.dragging = true
			l.setFromY(m.Y)
			return true
		}
	case core.MouseMove:
		if l.dragging {
			l.setFromY(m.Y)
			return true
		}
	case core.MouseUp:
		if l.dragging {
			l.dragging = false
			return true
		}
	}
	return false
}

func (l *VirtualList) setFromY(y int) {
	if l.maxOffset <= 0 || l.viewportH <= 0 || l.contentH <= 0 {
		return
	}
	inner := l.Node.Bounds.Inset(l.Node.Style.Padding)
	thumbH := max(1, l.viewportH*l.viewportH/l.contentH)
	rangeH := l.viewportH - thumbH
	if rangeH <= 0 {
		return
	}
	rel := clamp(y-inner.Y, 0, rangeH)
	l.offset = rel * l.maxOffset / rangeH
	l.autoFollow = l.offset >= l.maxOffset
	l.Node.MarkDirty()
}

func (l *VirtualList) draw(n *core.Node, ctx *core.DrawContext) {
	if !l.Background.Bg.IsDefault() {
		ctx.Fill(n.Bounds, core.Style{Bg: l.Background.Bg})
	}
	if !l.ShowScrollbar || l.contentH <= l.viewportH || l.viewportH <= 0 {
		return
	}
	inner := n.Bounds.Inset(n.Style.Padding)
	x := n.Bounds.Right() - 1
	thumbH := max(1, l.viewportH*l.viewportH/l.contentH)
	rangeH := l.viewportH - thumbH
	thumbTop := inner.Y
	if rangeH > 0 {
		thumbTop = inner.Y + l.offset*rangeH/max(1, l.maxOffset)
	}
	for y := inner.Y; y < inner.Y+l.viewportH; y++ {
		glyph := "│"
		st := l.Scrollbar
		if y >= thumbTop && y < thumbTop+thumbH {
			glyph = "█"
			st = core.Style{Fg: l.Scrollbar.Fg}
		}
		ctx.Text(x, y, glyph, st, "")
	}
}
