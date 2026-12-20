package widgets

import (
	"strings"

	"github.com/topcheer/go-opentui/core"
	"github.com/topcheer/go-opentui/textutil"
)

// TextTableOptions configures a simple aligned text table. Headers are optional
// and rendered with HeaderStyle (bold by default). Cells wrap at word
// boundaries (long words/CJK runs break at the cell boundary). Gap defaults to
// 2 when zero; negative values mean no gap.
type TextTableOptions struct {
	Headers     []string
	Rows        [][]string
	Style       core.Style
	HeaderStyle core.Style
	Align       []TextAlign
	Gap         int
	Padding     core.Insets
	// CellStyles optionally styles individual cells; row i, column j. A zero
	// style falls back to Style. Height is unaffected.
	CellStyles [][]core.Style
}

// TextTable renders rows of text in aligned, wrapping columns. HeightFor
// matches Draw exactly so tables can be used in VirtualList rows.
type TextTable struct {
	Node *core.Node

	Headers     []string
	Rows        [][]string
	Style       core.Style
	HeaderStyle core.Style
	Align       []TextAlign
	Gap         int
	Padding     core.Insets
	CellStyles  [][]core.Style

	cacheW  int
	cacheOK bool
	cache   []richLine
}

func NewTextTable(id string, opts TextTableOptions) *TextTable {
	t := &TextTable{
		Node:        core.NewNode(id),
		Headers:     opts.Headers,
		Rows:        opts.Rows,
		Style:       opts.Style,
		HeaderStyle: opts.HeaderStyle,
		Align:       opts.Align,
		Gap:         opts.Gap,
		Padding:     opts.Padding,
		CellStyles:  opts.CellStyles,
	}
	t.Node.MeasureFunc = t.measure
	t.Node.DrawFunc = t.draw
	return t
}

func (t *TextTable) SetHeaders(headers []string) {
	t.Headers = headers
	t.Invalidate()
}

func (t *TextTable) SetRows(rows [][]string) {
	t.Rows = rows
	t.Invalidate()
}

// SetCellStyles replaces the per-cell styles (row i, column j). Call it after
// SetRows so the two stay aligned.
func (t *TextTable) SetCellStyles(styles [][]core.Style) {
	t.CellStyles = styles
	t.Invalidate()
}

// Invalidate drops the cached layout after direct field changes. SetHeaders
// and SetRows call it automatically.
func (t *TextTable) Invalidate() {
	t.cacheOK = false
	t.cache = nil
	t.cacheW = -1
	t.Node.MarkDirty()
}

func (t *TextTable) effectiveGap() int {
	if t.Gap == 0 {
		return 2
	}
	if t.Gap < 0 {
		return 0
	}
	return t.Gap
}

func (t *TextTable) options() TextTableOptions {
	return TextTableOptions{
		Headers:     t.Headers,
		Rows:        t.Rows,
		Style:       t.Style,
		HeaderStyle: t.HeaderStyle,
		Align:       t.Align,
		Gap:         t.effectiveGap(),
		Padding:     t.Padding,
		CellStyles:  t.CellStyles,
	}
}

// HeightFor returns the number of visual lines rendered at width, including
// vertical padding.
func (t *TextTable) HeightFor(width int) int {
	inner := max(1, width-t.Padding.Horizontal())
	return len(t.lines(inner)) + t.Padding.Vertical()
}

func (t *TextTable) lines(width int) []richLine {
	if width < 1 {
		width = 1
	}
	if t.cacheOK && t.cacheW == width {
		return t.cache
	}
	lines := layoutTextTable(t.options(), width)
	t.cache = lines
	t.cacheW = width
	t.cacheOK = true
	return lines
}

func (t *TextTable) measure(n *core.Node, availW int) (int, int) {
	opts := t.options()
	cols := tableColumnCount(opts.Headers, opts.Rows)
	if cols == 0 {
		return 0, 0
	}
	natural := tableNaturalWidths(cols, opts.Headers, opts.Rows)
	tableW := 0
	for _, w := range natural {
		tableW += w
	}
	if cols > 1 {
		tableW += opts.Gap * (cols - 1)
	}
	totalW := tableW + opts.Padding.Horizontal()
	if availW <= 0 {
		return totalW, len(layoutTextTable(opts, max(1, tableW))) + opts.Padding.Vertical()
	}
	inner := max(1, availW-opts.Padding.Horizontal())
	return availW, len(layoutTextTable(opts, inner)) + opts.Padding.Vertical()
}

func (t *TextTable) draw(n *core.Node, ctx *core.DrawContext) {
	if n.Bounds.W <= 0 || n.Bounds.H <= 0 {
		return
	}
	if !t.Style.Bg.IsDefault() {
		ctx.Fill(n.Bounds, core.Style{Bg: t.Style.Bg})
	}
	pad := t.Padding
	inner := core.Rect{
		X: n.Bounds.X + pad.Left,
		Y: n.Bounds.Y + pad.Top,
		W: n.Bounds.W - pad.Horizontal(),
		H: n.Bounds.H - pad.Vertical(),
	}
	if inner.W <= 0 || inner.H <= 0 {
		return
	}
	drawRichLines(t.lines(inner.W), inner, ctx)
}

func tableColumnCount(headers []string, rows [][]string) int {
	cols := len(headers)
	for _, row := range rows {
		if len(row) > cols {
			cols = len(row)
		}
	}
	return cols
}

func tableNaturalWidths(cols int, headers []string, rows [][]string) []int {
	natural := make([]int, cols)
	widthOf := func(s string, col int) {
		for _, line := range strings.Split(s, "\n") {
			natural[col] = max(natural[col], textutil.Width(line))
		}
	}
	for c, h := range headers {
		widthOf(h, c)
	}
	for _, row := range rows {
		for c, cell := range row {
			if c < cols {
				widthOf(cell, c)
			}
		}
	}
	for c := range natural {
		if natural[c] < 1 {
			natural[c] = 1
		}
	}
	return natural
}

func allocateTableWidths(natural []int, gap, innerW int) []int {
	n := len(natural)
	widths := make([]int, n)
	if n == 0 {
		return widths
	}
	gapTotal := 0
	if n > 1 {
		gapTotal = gap * (n - 1)
	}
	avail := innerW - gapTotal
	if avail < 1 {
		avail = 1
	}
	copy(widths, natural)
	total := 0
	for _, w := range widths {
		total += w
	}
	minW := make([]int, n)
	for i := range natural {
		minW[i] = min(natural[i], 2)
	}
	// Shrink the widest column first so short columns keep their natural
	// width and only long wrapping columns lose cells.
	for total > avail {
		best := -1
		for i := range widths {
			if widths[i] <= minW[i] {
				continue
			}
			if best < 0 || widths[i] > widths[best] {
				best = i
			}
		}
		if best < 0 {
			break
		}
		widths[best]--
		total--
	}
	for total > avail {
		best := -1
		for i := range widths {
			if widths[i] <= 1 {
				continue
			}
			if best < 0 || widths[i] > widths[best] {
				best = i
			}
		}
		if best < 0 {
			break
		}
		widths[best]--
		total--
	}
	return widths
}

func layoutTextTable(opts TextTableOptions, width int) []richLine {
	if width < 1 {
		width = 1
	}
	cols := tableColumnCount(opts.Headers, opts.Rows)
	if cols == 0 {
		return nil
	}
	base := opts.Style
	headerStyle := opts.HeaderStyle
	if !styleSet(headerStyle) {
		headerStyle = base
		headerStyle.Bold = true
	} else {
		headerStyle = applyStyle(base, headerStyle)
	}
	gap := opts.Gap
	if gap < 0 {
		gap = 0
	}

	natural := tableNaturalWidths(cols, opts.Headers, opts.Rows)
	widths := allocateTableWidths(natural, gap, width)

	var out []richLine
	addRow := func(cells []string, style core.Style, cellStyles []core.Style) {
		wrapped := make([][]string, cols)
		height := 1
		cellStyle := make([]core.Style, cols)
		for c := 0; c < cols; c++ {
			text := ""
			if c < len(cells) {
				text = cells[c]
			}
			cellStyle[c] = style
			if c < len(cellStyles) && styleSet(cellStyles[c]) {
				cellStyle[c] = applyStyle(style, cellStyles[c])
			}
			w := max(1, widths[c])
			wrapped[c] = textutil.Wrap(text, w, textutil.WrapWord)
			if len(wrapped[c]) > height {
				height = len(wrapped[c])
			}
		}
		for lineIdx := 0; lineIdx < height; lineIdx++ {
			var gl []richGlyph
			for c := 0; c < cols; c++ {
				part := ""
				if lineIdx < len(wrapped[c]) {
					part = wrapped[c][lineIdx]
				}
				colW := max(1, widths[c])
				if textutil.Width(part) > colW {
					part = textutil.Truncate(part, colW, "\u2026")
				}
				pad := max(0, colW-textutil.Width(part))
				align := AlignLeft
				if c < len(opts.Align) {
					align = opts.Align[c]
				}
				left, right := 0, pad
				switch align {
				case AlignRight:
					left, right = pad, 0
				case AlignCenter:
					left = pad / 2
					right = pad - left
				}
				st := cellStyle[c]
				if left > 0 {
					gl = append(gl, glyphsFromText(strings.Repeat(" ", left), st, "")...)
				}
				gl = append(gl, glyphsFromText(part, st, "")...)
				if right > 0 {
					gl = append(gl, glyphsFromText(strings.Repeat(" ", right), st, "")...)
				}
				if c < cols-1 && gap > 0 {
					gl = append(gl, glyphsFromText(strings.Repeat(" ", gap), style, "")...)
				}
			}
			line := richLine{Glyphs: gl}
			if !style.Bg.IsDefault() {
				line.Bg = style.Bg
			}
			out = append(out, line)
		}
	}
	if len(opts.Headers) > 0 {
		addRow(opts.Headers, headerStyle, nil)
	}
	for i, row := range opts.Rows {
		var cs []core.Style
		if i < len(opts.CellStyles) {
			cs = opts.CellStyles[i]
		}
		addRow(row, base, cs)
	}
	return out
}
