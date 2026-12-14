package core

import "github.com/rivo/uniseg"

type Cell struct {
	Text  string
	Width int
	Style Style
	Link  string
	Cont  bool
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
