package layout

import "github.com/topcheer/go-opentui/core"

func Compute(root *core.Node, width, height int) {
	if root == nil {
		return
	}
	place(root, core.Rect{X: 0, Y: 0, W: max(0, width), H: max(0, height)})
}

func Place(n *core.Node, rect core.Rect) {
	if n == nil {
		return
	}
	place(n, rect)
}

func place(n *core.Node, rect core.Rect) {
	n.SetBounds(rect)
	inner := rect.Inset(n.Style.Padding)
	if inner.W < 0 {
		inner.W = 0
	}
	if inner.H < 0 {
		inner.H = 0
	}
	flow := flowChildren(n)
	if n.Style.Direction == core.Row {
		placeRow(n, inner, flow)
	} else {
		placeColumn(n, inner, flow)
	}
	placeAbsolute(n, inner)
	n.OnLayout()
}

func flowChildren(n *core.Node) []*core.Node {
	out := make([]*core.Node, 0, len(n.ChildNodes))
	for _, c := range n.ChildNodes {
		if c == nil || !c.Visible || c.SkipLayout || c.Style.Position == core.PositionAbsolute {
			continue
		}
		out = append(out, c)
	}
	return out
}

func resolve(d core.Dimension, base int, fallback int) int {
	switch d.Unit {
	case core.UnitPoints:
		return int(d.Value)
	case core.UnitPercent:
		return int(float64(base) * d.Value / 100)
	default:
		return fallback
	}
}

func clampSize(v int, minD, maxD core.Dimension, base int) int {
	if minD.Unit != core.UnitAuto {
		v = max(v, resolve(minD, base, 0))
	}
	if maxD.Unit != core.UnitAuto {
		v = min(v, resolve(maxD, base, 0))
	}
	return max(0, v)
}

func measure(n *core.Node, availW, availH int) (int, int) {
	st := &n.Style
	pw := st.Padding.Horizontal()
	ph := st.Padding.Vertical()

	outerW := -1
	if st.Width.Unit != core.UnitAuto {
		outerW = resolve(st.Width, availW, 0)
	}
	outerH := -1
	if st.Height.Unit != core.UnitAuto {
		outerH = resolve(st.Height, availH, 0)
	}
	innerW := availW - pw
	if outerW >= 0 {
		innerW = outerW - pw
	}
	innerH := availH - ph
	if outerH >= 0 {
		innerH = outerH - ph
	}
	innerW = max(0, innerW)
	innerH = max(0, innerH)

	contentW, contentH := 0, 0
	flow := flowChildren(n)
	if len(n.ChildNodes) == 0 && n.MeasureFunc != nil {
		contentW, contentH = n.MeasureFunc(n, innerW)
	} else if len(flow) > 0 {
		if st.Direction == core.Row {
			totalW, maxH := 0, 0
			for i, c := range flow {
				m := c.Style.Margin
				cw, ch := measure(c, max(0, innerW-m.Horizontal()), max(0, innerH-m.Vertical()))
				totalW += cw + m.Horizontal()
				if i > 0 {
					totalW += st.Gap
				}
				maxH = max(maxH, ch+m.Vertical())
			}
			contentW, contentH = totalW, maxH
		} else {
			totalH, maxW := 0, 0
			for i, c := range flow {
				m := c.Style.Margin
				cw, ch := measure(c, max(0, innerW-m.Horizontal()), max(0, innerH-m.Vertical()))
				totalH += ch + m.Vertical()
				if i > 0 {
					totalH += st.Gap
				}
				maxW = max(maxW, cw+m.Horizontal())
			}
			contentW, contentH = maxW, totalH
		}
	}

	w := contentW + pw
	h := contentH + ph
	if outerW >= 0 {
		w = outerW
	}
	if outerH >= 0 {
		h = outerH
	}
	w = clampSize(w, st.MinWidth, st.MaxWidth, availW)
	h = clampSize(h, st.MinHeight, st.MaxHeight, availH)
	return w, h
}

type item struct {
	node   *core.Node
	main   int
	cross  int
	grow   float64
	shrink float64
	margin core.Insets
}

func placeColumn(parent *core.Node, inner core.Rect, flow []*core.Node) {
	items := make([]item, 0, len(flow))
	growSum := 0.0
	shrinkSum := 0.0
	total := 0
	for i, c := range flow {
		m := c.Style.Margin
		availW := max(0, inner.W-m.Horizontal())
		align := c.Style.AlignSelf
		if align == core.AlignAuto {
			align = parent.Style.AlignItems
		}
		w := 0
		if c.Style.Width.Unit != core.UnitAuto {
			w = resolve(c.Style.Width, inner.W, 0)
		} else if align == core.AlignStretch {
			w = availW
		} else {
			w, _ = measure(c, availW, inner.H)
			w = min(w, availW)
		}
		w = clampSize(w, c.Style.MinWidth, c.Style.MaxWidth, inner.W)
		h := 0
		if c.Style.Height.Unit != core.UnitAuto {
			h = resolve(c.Style.Height, inner.H, 0)
		} else {
			_, h = measure(c, w, max(0, inner.H-m.Vertical()))
		}
		h = clampSize(h, c.Style.MinHeight, c.Style.MaxHeight, inner.H)
		main := h
		if c.Style.FlexBasis.Unit != core.UnitAuto {
			main = resolve(c.Style.FlexBasis, inner.H, h)
		}
		items = append(items, item{node: c, main: main, cross: w, grow: c.Style.FlexGrow, shrink: c.Style.FlexShrink, margin: m})
		growSum += max(0, c.Style.FlexGrow)
		shrinkSum += max(0, c.Style.FlexShrink*float64(main))
		if i > 0 {
			total += parent.Style.Gap
		}
		total += main + m.Vertical()
	}

	free := inner.H - total
	if free > 0 && growSum > 0 {
		for i := range items {
			extra := int(float64(free) * items[i].grow / growSum)
			items[i].main += extra
		}
	} else if free < 0 && shrinkSum > 0 {
		deficit := -free
		for i := range items {
			if items[i].shrink <= 0 {
				continue
			}
			delta := int(float64(deficit) * (items[i].shrink * float64(items[i].main)) / shrinkSum)
			items[i].main = max(0, items[i].main-delta)
		}
	}

	used := 0
	for i := range items {
		if i > 0 {
			used += parent.Style.Gap
		}
		used += items[i].main + items[i].margin.Vertical()
	}
	leftover := max(0, inner.H-used)
	start, extraGap := justifySpacing(parent.Style.Justify, leftover, len(items))

	cursor := inner.Y + start
	for i := range items {
		it := &items[i]
		align := it.node.Style.AlignSelf
		if align == core.AlignAuto {
			align = parent.Style.AlignItems
		}
		availW := max(0, inner.W-it.margin.Horizontal())
		offset := 0
		switch align {
		case core.AlignCenter:
			offset = (availW - it.cross) / 2
		case core.AlignEnd:
			offset = availW - it.cross
		}
		r := core.Rect{
			X: inner.X + it.margin.Left + offset,
			Y: cursor + it.margin.Top,
			W: it.cross,
			H: it.main,
		}
		place(it.node, r)
		cursor += it.margin.Top + it.main + it.margin.Bottom + parent.Style.Gap + extraGap
	}
}

func placeRow(parent *core.Node, inner core.Rect, flow []*core.Node) {
	items := make([]item, 0, len(flow))
	growSum := 0.0
	shrinkSum := 0.0
	total := 0
	for i, c := range flow {
		m := c.Style.Margin
		availH := max(0, inner.H-m.Vertical())
		align := c.Style.AlignSelf
		if align == core.AlignAuto {
			align = parent.Style.AlignItems
		}
		h := 0
		if c.Style.Height.Unit != core.UnitAuto {
			h = resolve(c.Style.Height, inner.H, 0)
		} else if align == core.AlignStretch {
			h = availH
		} else {
			_, h = measure(c, inner.W, availH)
			h = min(h, availH)
		}
		h = clampSize(h, c.Style.MinHeight, c.Style.MaxHeight, inner.H)
		w := 0
		if c.Style.Width.Unit != core.UnitAuto {
			w = resolve(c.Style.Width, inner.W, 0)
		} else {
			w, _ = measure(c, max(0, inner.W-m.Horizontal()), h)
		}
		w = clampSize(w, c.Style.MinWidth, c.Style.MaxWidth, inner.W)
		main := w
		if c.Style.FlexBasis.Unit != core.UnitAuto {
			main = resolve(c.Style.FlexBasis, inner.W, w)
		}
		items = append(items, item{node: c, main: main, cross: h, grow: c.Style.FlexGrow, shrink: c.Style.FlexShrink, margin: m})
		growSum += max(0, c.Style.FlexGrow)
		shrinkSum += max(0, c.Style.FlexShrink*float64(main))
		if i > 0 {
			total += parent.Style.Gap
		}
		total += main + m.Horizontal()
	}

	free := inner.W - total
	if free > 0 && growSum > 0 {
		for i := range items {
			extra := int(float64(free) * items[i].grow / growSum)
			items[i].main += extra
		}
	} else if free < 0 && shrinkSum > 0 {
		deficit := -free
		for i := range items {
			if items[i].shrink <= 0 {
				continue
			}
			delta := int(float64(deficit) * (items[i].shrink * float64(items[i].main)) / shrinkSum)
			items[i].main = max(0, items[i].main-delta)
		}
	}

	used := 0
	for i := range items {
		if i > 0 {
			used += parent.Style.Gap
		}
		used += items[i].main + items[i].margin.Horizontal()
	}
	leftover := max(0, inner.W-used)
	start, extraGap := justifySpacing(parent.Style.Justify, leftover, len(items))

	cursor := inner.X + start
	for i := range items {
		it := &items[i]
		align := it.node.Style.AlignSelf
		if align == core.AlignAuto {
			align = parent.Style.AlignItems
		}
		availH := max(0, inner.H-it.margin.Vertical())
		offset := 0
		switch align {
		case core.AlignCenter:
			offset = (availH - it.cross) / 2
		case core.AlignEnd:
			offset = availH - it.cross
		}
		r := core.Rect{
			X: cursor + it.margin.Left,
			Y: inner.Y + it.margin.Top + offset,
			W: it.main,
			H: it.cross,
		}
		place(it.node, r)
		cursor += it.margin.Left + it.main + it.margin.Right + parent.Style.Gap + extraGap
	}
}

func justifySpacing(j core.Justify, leftover, count int) (int, int) {
	if count <= 0 {
		return 0, 0
	}
	switch j {
	case core.JustifyEnd:
		return leftover, 0
	case core.JustifyCenter:
		return leftover / 2, 0
	case core.JustifySpaceBetween:
		if count > 1 {
			return 0, leftover / (count - 1)
		}
		return 0, 0
	case core.JustifySpaceAround:
		gap := leftover / count
		return gap / 2, gap
	case core.JustifySpaceEvenly:
		gap := leftover / (count + 1)
		return gap, gap
	default:
		return 0, 0
	}
}

func placeAbsolute(parent *core.Node, inner core.Rect) {
	for _, c := range parent.ChildNodes {
		if c == nil || !c.Visible || c.SkipLayout || c.Style.Position != core.PositionAbsolute {
			continue
		}
		m := c.Style.Margin
		leftSet := c.Style.Left.Unit != core.UnitAuto
		rightSet := c.Style.Right.Unit != core.UnitAuto
		topSet := c.Style.Top.Unit != core.UnitAuto
		bottomSet := c.Style.Bottom.Unit != core.UnitAuto
		left := resolve(c.Style.Left, inner.W, 0)
		right := resolve(c.Style.Right, inner.W, 0)
		top := resolve(c.Style.Top, inner.H, 0)
		bottom := resolve(c.Style.Bottom, inner.H, 0)

		w := 0
		if c.Style.Width.Unit != core.UnitAuto {
			w = resolve(c.Style.Width, inner.W, 0)
		} else if leftSet && rightSet {
			w = inner.W - left - right - m.Horizontal()
		} else {
			w, _ = measure(c, max(0, inner.W-m.Horizontal()), inner.H)
		}
		h := 0
		if c.Style.Height.Unit != core.UnitAuto {
			h = resolve(c.Style.Height, inner.H, 0)
		} else if topSet && bottomSet {
			h = inner.H - top - bottom - m.Vertical()
		} else {
			_, h = measure(c, max(0, inner.W-m.Horizontal()), max(0, inner.H-m.Vertical()))
		}
		w = clampSize(w, c.Style.MinWidth, c.Style.MaxWidth, inner.W)
		h = clampSize(h, c.Style.MinHeight, c.Style.MaxHeight, inner.H)

		x := inner.X + m.Left
		if leftSet {
			x = inner.X + left + m.Left
		} else if rightSet {
			x = inner.X + inner.W - right - w - m.Right
		}
		y := inner.Y + m.Top
		if topSet {
			y = inner.Y + top + m.Top
		} else if bottomSet {
			y = inner.Y + inner.H - bottom - h - m.Bottom
		}
		place(c, core.Rect{X: x, Y: y, W: w, H: h})
	}
}
