package core

import (
	"strings"

	"github.com/rivo/uniseg"
)

type Cell struct {
	Text  string
	Width int
	Style Style
	Link  string
	Cont  bool
}

// CellPos is a cell coordinate inside a Buffer.
type CellPos struct {
	X int
	Y int
}

type Buffer struct {
	W     int
	H     int
	Cells []Cell
}

func NewBuffer(w, h int) *Buffer {
	b := &Buffer{}
	b.Resize(w, h)
	return b
}

func (b *Buffer) Resize(w, h int) {
	if w < 0 {
		w = 0
	}
	if h < 0 {
		h = 0
	}
	cells := make([]Cell, w*h)
	for i := range cells {
		cells[i] = Cell{Text: " ", Width: 1}
	}
	if b.W > 0 && b.H > 0 {
		copyW := min(w, b.W)
		copyH := min(h, b.H)
		for y := 0; y < copyH; y++ {
			copy(cells[y*w:y*w+copyW], b.Cells[y*b.W:y*b.W+copyW])
		}
	}
	b.W = w
	b.H = h
	b.Cells = cells
}

func (b *Buffer) Clear() {
	for i := range b.Cells {
		b.Cells[i] = Cell{Text: " ", Width: 1}
	}
}

func (b *Buffer) CellAt(x, y int) (Cell, bool) {
	if x < 0 || y < 0 || x >= b.W || y >= b.H {
		return Cell{}, false
	}
	return b.Cells[y*b.W+x], true
}

func (b *Buffer) SetClip(clip Rect, x, y int, text string, width int, st Style, link string) {
	if width <= 0 || y < clip.Y || y >= clip.Bottom() {
		return
	}
	if x < clip.X || x >= clip.Right() {
		return
	}
	if x+width > clip.Right() {
		if x < clip.Right() {
			b.setCell(x, y, " ", 1, st, link)
		}
		return
	}
	b.setCell(x, y, text, width, st, link)
	if width == 2 && x+1 < clip.Right() {
		idx := y*b.W + x + 1
		b.Cells[idx] = Cell{Text: "", Width: 0, Style: st, Link: link, Cont: true}
	}
}

func (b *Buffer) setCell(x, y int, text string, width int, st Style, link string) {
	if x < 0 || y < 0 || x >= b.W || y >= b.H {
		return
	}
	b.Cells[y*b.W+x] = Cell{Text: text, Width: width, Style: st, Link: link}
}

func (b *Buffer) FillClip(clip Rect, st Style) {
	r := clip.Intersect(Rect{X: 0, Y: 0, W: b.W, H: b.H})
	for y := r.Y; y < r.Bottom(); y++ {
		for x := r.X; x < r.Right(); x++ {
			b.setCell(x, y, " ", 1, st, "")
		}
	}
}

// TextClipGlyph writes a single pre-measured grapheme cluster. It keeps the
// clipping semantics of TextClip without allocating a grapheme iterator.
func (b *Buffer) TextClipGlyph(clip Rect, x, y int, s string, width int, st Style, link string) int {
	if y < clip.Y || y >= clip.Bottom() {
		return x
	}
	if width <= 0 {
		return x
	}
	if x < clip.X {
		// Match TextClip: a glyph that starts left of the clip is skipped but
		// still advances the pen, otherwise a clipped rich line would stall.
		return x + width
	}
	if x+width > clip.Right() {
		if x < clip.Right() {
			b.setCell(x, y, " ", 1, st, link)
		}
		return clip.Right()
	}
	b.setCell(x, y, s, width, st, link)
	if width == 2 && x+1 < clip.Right() {
		b.Cells[y*b.W+x+1] = Cell{Text: "", Width: 0, Style: st, Link: link, Cont: true}
	}
	return x + width
}

func (b *Buffer) TextClip(clip Rect, x, y int, s string, st Style, link string) int {
	if y < clip.Y || y >= clip.Bottom() {
		return x
	}
	g := uniseg.NewGraphemes(s)
	for g.Next() {
		w := g.Width()
		if w <= 0 {
			continue
		}
		if x+w > clip.Right() {
			if x < clip.Right() {
				b.setCell(x, y, " ", 1, st, link)
			}
			return clip.Right()
		}
		if x >= clip.X {
			b.setCell(x, y, g.Str(), w, st, link)
			if w == 2 && x+1 < clip.Right() {
				b.Cells[y*b.W+x+1] = Cell{Text: "", Width: 0, Style: st, Link: link, Cont: true}
			}
		}
		x += w
	}
	return x
}

func (b *Buffer) Links() []string {
	seen := make(map[string]struct{})
	var out []string
	for _, c := range b.Cells {
		if c.Link == "" {
			continue
		}
		if _, ok := seen[c.Link]; ok {
			continue
		}
		seen[c.Link] = struct{}{}
		out = append(out, c.Link)
	}
	return out
}

func (b *Buffer) LinkAt(x, y int) string {
	if c, ok := b.CellAt(x, y); ok {
		return c.Link
	}
	return ""
}

func (b *Buffer) Line(y int) string {
	if y < 0 || y >= b.H {
		return ""
	}
	out := make([]rune, 0, b.W)
	for x := 0; x < b.W; x++ {
		c := b.Cells[y*b.W+x]
		if c.Cont {
			continue
		}
		if c.Width <= 0 {
			continue
		}
		for _, r := range c.Text {
			out = append(out, r)
		}
		for i := 1; i < c.Width; i++ {
			out = append(out, ' ')
		}
	}
	for len(out) < b.W {
		out = append(out, ' ')
	}
	if len(out) > b.W {
		out = out[:b.W]
	}
	return string(out)
}

func (b *Buffer) Lines() []string {
	out := make([]string, b.H)
	for y := 0; y < b.H; y++ {
		out[y] = b.Line(y)
	}
	return out
}

// SelectionRange clamps and orders two cell positions into a visible range,
// expanding a start that lands on the continuation cell of a wide rune so the
// whole glyph is included.
func (b *Buffer) SelectionRange(a, c CellPos) (CellPos, CellPos) {
	if b == nil || b.W <= 0 || b.H <= 0 {
		return CellPos{}, CellPos{}
	}
	a = b.clampCellPos(a)
	c = b.clampCellPos(c)
	if c.Y < a.Y || (c.Y == a.Y && c.X < a.X) {
		a, c = c, a
	}
	if a.X > 0 && b.Cells[a.Y*b.W+a.X].Cont {
		a.X--
	}
	return a, c
}

func (b *Buffer) clampCellPos(p CellPos) CellPos {
	if p.X < 0 {
		p.X = 0
	}
	if p.X >= b.W {
		p.X = b.W - 1
	}
	if p.Y < 0 {
		p.Y = 0
	}
	if p.Y >= b.H {
		p.Y = b.H - 1
	}
	return p
}

// ExtractSelection returns the text covered by the inclusive cell range
// between a and c. Lines are joined with "\n" and trailing spaces per line are
// trimmed. Wide runes (CJK/emoji) are emitted once as their grapheme text.
func (b *Buffer) ExtractSelection(a, c CellPos) string {
	if b == nil || b.W <= 0 || b.H <= 0 {
		return ""
	}
	a, c = b.SelectionRange(a, c)
	lines := make([]string, 0, c.Y-a.Y+1)
	for y := a.Y; y <= c.Y; y++ {
		x0, x1 := 0, b.W-1
		if y == a.Y {
			x0 = a.X
		}
		if y == c.Y {
			x1 = c.X
		}
		var sb strings.Builder
		for x := x0; x <= x1; x++ {
			cell := b.Cells[y*b.W+x]
			if cell.Cont || cell.Width <= 0 || cell.Text == "" {
				continue
			}
			sb.WriteString(cell.Text)
		}
		lines = append(lines, strings.TrimRight(sb.String(), " "))
	}
	return strings.Join(lines, "\n")
}

// HighlightSelection applies a selection style over the inclusive cell range.
// A Reverse selection toggles the cell's Reverse flag so already-reversed cells
// stay visibly distinct from their neighbours.
func (b *Buffer) HighlightSelection(a, c CellPos, sel Style) {
	if b == nil || b.W <= 0 || b.H <= 0 {
		return
	}
	a, c = b.SelectionRange(a, c)
	for y := a.Y; y <= c.Y; y++ {
		x0, x1 := 0, b.W-1
		if y == a.Y {
			x0 = a.X
		}
		if y == c.Y {
			x1 = c.X
		}
		for x := x0; x <= x1; x++ {
			cell := &b.Cells[y*b.W+x]
			cell.Style = applySelectionStyle(cell.Style, sel)
			if cell.Cont && x > 0 {
				lead := &b.Cells[y*b.W+x-1]
				lead.Style = cell.Style
			}
		}
	}
}

func applySelectionStyle(base, sel Style) Style {
	out := base
	if !sel.Fg.IsDefault() {
		out.Fg = sel.Fg
	}
	if !sel.Bg.IsDefault() {
		out.Bg = sel.Bg
	}
	if sel.Bold {
		out.Bold = true
	}
	if sel.Dim {
		out.Dim = true
	}
	if sel.Italic {
		out.Italic = true
	}
	if sel.Underline {
		out.Underline = true
	}
	if sel.Reverse {
		out.Reverse = !out.Reverse
	}
	return out
}
