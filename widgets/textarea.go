package widgets

import (
	"strings"

	"github.com/topcheer/go-opentui/core"
	"github.com/topcheer/go-opentui/textutil"
)

type TextareaOptions struct {
	Style        core.Style
	FocusStyle   core.Style
	CursorStyle  core.Style
	Placeholder  string
	Value        string
	MinLines     int
	MaxLines     int
	EnterSubmits bool
	// NoWrap disables soft wrapping; long lines scroll horizontally instead.
	NoWrap   bool
	OnChange func(string)
	OnSubmit func(string)
	OnCancel func()
}

type Textarea struct {
	Node         *core.Node
	Style        core.Style
	Focus        core.Style
	Cursor       core.Style
	Placeholder  string
	MinLines     int
	MaxLines     int
	EnterSubmits bool
	NoWrap       bool
	OnChange     func(string)
	OnSubmit     func(string)
	OnCancel     func()

	value      []rune
	cursor     int
	scrollX    int
	scrollY    int
	desiredCol int
	lastWidth  int
}

// wrapSegment is a visual line slice of one logical line (rune columns).
type wrapSegment struct {
	line  int
	start int
	end   int
}

func NewTextarea(id string, opts TextareaOptions) *Textarea {
	t := &Textarea{
		Node:         core.NewNode(id),
		Style:        opts.Style,
		Focus:        opts.FocusStyle,
		Cursor:       opts.CursorStyle,
		Placeholder:  opts.Placeholder,
		MinLines:     opts.MinLines,
		MaxLines:     opts.MaxLines,
		EnterSubmits: opts.EnterSubmits,
		NoWrap:       opts.NoWrap,
		OnChange:     opts.OnChange,
		OnSubmit:     opts.OnSubmit,
		OnCancel:     opts.OnCancel,
		desiredCol:   -1,
	}
	if t.MinLines <= 0 {
		t.MinLines = 1
	}
	if t.MaxLines <= 0 {
		t.MaxLines = 5
	}
	if t.MaxLines < t.MinLines {
		t.MaxLines = t.MinLines
	}
	t.value = []rune(opts.Value)
	t.cursor = len(t.value)
	t.Node.Focusable = true
	t.Node.ClipChildren = true
	t.Node.Style.Direction = core.Column
	t.Node.MeasureFunc = t.measure
	t.Node.DrawFunc = t.draw
	t.Node.EventFunc = t.event
	t.Node.AllowSelection = true
	t.Node.KeyFunc = t.key
	t.Node.CursorFunc = t.cursorPos
	t.syncHeight()
	return t
}

func (t *Textarea) Value() string {
	return string(t.value)
}

func (t *Textarea) SetValue(s string) {
	t.value = []rune(s)
	t.cursor = len(t.value)
	t.scrollX = 0
	t.scrollY = 0
	t.desiredCol = -1
	t.syncHeight()
	t.Node.MarkDirty()
}

func (t *Textarea) Clear() {
	t.SetValue("")
}

func (t *Textarea) lines() []string {
	lines := strings.Split(string(t.value), "\n")
	if len(lines) == 0 {
		lines = []string{""}
	}
	return lines
}

func (t *Textarea) lineCol() (int, int) {
	line, col := 0, 0
	for i := 0; i < t.cursor && i < len(t.value); i++ {
		if t.value[i] == '\n' {
			line++
			col = 0
		} else {
			col++
		}
	}
	return line, col
}

func (t *Textarea) lineRunes(line int) []rune {
	lines := t.lines()
	if line < 0 || line >= len(lines) {
		return nil
	}
	return []rune(lines[line])
}

func (t *Textarea) indexAt(line, col int) int {
	lines := t.lines()
	if line < 0 {
		line = 0
		col = 0
	}
	if line >= len(lines) {
		return len(t.value)
	}
	if col < 0 {
		col = 0
	}
	if col > len([]rune(lines[line])) {
		col = len([]rune(lines[line]))
	}
	index := 0
	for i := 0; i < line; i++ {
		index += len([]rune(lines[i])) + 1
	}
	return index + col
}

// visualLines splits logical lines into wrapped visual segments at width.
// Wrapping prefers the last space on the line and never loses runes.
func (t *Textarea) visualLines(width int) []wrapSegment {
	if width < 1 {
		width = 1
	}
	lines := t.lines()
	var out []wrapSegment
	for li, line := range lines {
		runes := []rune(line)
		if t.NoWrap {
			out = append(out, wrapSegment{line: li, start: 0, end: len(runes)})
			continue
		}
		if len(runes) == 0 {
			out = append(out, wrapSegment{line: li, start: 0, end: 0})
			continue
		}
		start := 0
		for start < len(runes) {
			w := 0
			i := start
			lastSpace := -1
			for i < len(runes) {
				rw := textutil.RuneWidth(runes[i])
				if rw < 0 {
					rw = 0
				}
				if w+rw > width && i > start {
					break
				}
				if runes[i] == ' ' {
					lastSpace = i
				}
				w += rw
				i++
			}
			if i < len(runes) && lastSpace >= start {
				i = lastSpace + 1
			}
			out = append(out, wrapSegment{line: li, start: start, end: i})
			start = i
		}
	}
	if len(out) == 0 {
		out = append(out, wrapSegment{line: 0, start: 0, end: 0})
	}
	return out
}

// locateVisual returns the visual segments and the cursor's visual line index
// and cell offset within that visual line at width.
func (t *Textarea) locateVisual(width int) ([]wrapSegment, int, int) {
	segs := t.visualLines(width)
	line, col := t.lineCol()
	lastForLine := -1
	for i, s := range segs {
		if s.line != line {
			continue
		}
		lastForLine = i
		if col >= s.start && col <= s.end {
			runes := t.lineRunes(line)
			end := min(col, len(runes))
			end = min(end, s.end)
			if end < s.start {
				end = s.start
			}
			return segs, i, textutil.Width(string(runes[s.start:end]))
		}
	}
	if lastForLine < 0 {
		return segs, 0, 0
	}
	s := segs[lastForLine]
	runes := t.lineRunes(line)
	end := min(min(col, len(runes)), s.end)
	if end < s.start {
		end = s.start
	}
	return segs, lastForLine, textutil.Width(string(runes[s.start:end]))
}

func colAtVisualX(runes []rune, seg wrapSegment, targetX int) int {
	if targetX < 0 {
		targetX = 0
	}
	w := 0
	col := seg.start
	for col < seg.end {
		rw := textutil.RuneWidth(runes[col])
		if rw < 0 {
			rw = 0
		}
		if w+rw > targetX {
			break
		}
		w += rw
		col++
	}
	return col
}

func (t *Textarea) wrapWidth() int {
	if w := t.Node.Bounds.W - t.Node.Style.Padding.Horizontal(); w > 0 {
		return w
	}
	return t.lastWidth
}

func (t *Textarea) measure(n *core.Node, availW int) (int, int) {
	w := 1
	for _, line := range t.lines() {
		w = max(w, textutil.Width(line)+1)
	}
	if availW > 0 && w > availW {
		w = availW
	}
	h := len(t.lines())
	if !t.NoWrap && availW > 0 {
		h = len(t.visualLines(availW))
	}
	h = clamp(h, t.MinLines, t.MaxLines)
	return w, h
}

func (t *Textarea) syncHeight() {
	visible := len(t.lines())
	if !t.NoWrap && t.lastWidth > 0 {
		visible = len(t.visualLines(t.lastWidth))
	}
	visible = clamp(visible, t.MinLines, t.MaxLines)
	h := visible + t.Node.Style.Padding.Vertical()
	if t.Node.Style.Height.Unit != core.UnitPoints || int(t.Node.Style.Height.Value) != h {
		t.Node.Style.Height = core.Px(h)
	}
}

func (t *Textarea) draw(n *core.Node, ctx *core.DrawContext) {
	inner := n.Bounds.Inset(n.Style.Padding)
	if inner.W <= 0 || inner.H <= 0 {
		return
	}
	if t.lastWidth != inner.W {
		t.lastWidth = inner.W
		old := t.Node.Style.Height
		t.syncHeight()
		if t.Node.Style.Height != old {
			t.Node.MarkDirty()
		}
	}
	st := t.Style
	if n.Focused && styleSet(t.Focus) {
		st = t.Focus
	}
	if !st.Bg.IsDefault() {
		ctx.Fill(inner, core.Style{Bg: st.Bg})
	}
	empty := len(t.value) == 0
	if empty && t.Placeholder != "" {
		dim := st
		dim.Dim = true
		ctx.Text(inner.X, inner.Y, textutil.Truncate(t.Placeholder, inner.W, "…"), dim, "")
		if !n.Focused {
			return
		}
	}
	t.ensureScroll(inner.W, inner.H)
	clip := ctx.WithClip(inner)
	if t.NoWrap {
		lines := t.lines()
		for i := 0; i < inner.H; i++ {
			index := t.scrollY + i
			if index >= len(lines) {
				break
			}
			clip.Text(inner.X-t.scrollX, inner.Y+i, lines[index], st, "")
		}
		if !n.Focused || empty {
			return
		}
		line, col := t.lineCol()
		if line < t.scrollY || line >= t.scrollY+inner.H {
			return
		}
		runes := t.lineRunes(line)
		prefix := string(runes[:min(col, len(runes))])
		x := inner.X + textutil.Width(prefix) - t.scrollX
		t.drawCursor(clip, x, inner.Y+line-t.scrollY, runes, col)
		return
	}
	segs := t.visualLines(inner.W)
	for i := 0; i < inner.H; i++ {
		idx := t.scrollY + i
		if idx >= len(segs) {
			break
		}
		seg := segs[idx]
		runes := t.lineRunes(seg.line)
		clip.Text(inner.X, inner.Y+i, string(runes[seg.start:seg.end]), st, "")
	}
	if !n.Focused || empty {
		return
	}
	_, vIdx, vx := t.locateVisual(inner.W)
	if vIdx < t.scrollY || vIdx >= t.scrollY+inner.H {
		return
	}
	line, col := t.lineCol()
	runes := t.lineRunes(line)
	t.drawCursor(clip, inner.X+vx, inner.Y+vIdx-t.scrollY, runes, col)
}

func (t *Textarea) drawCursor(clip core.DrawContext, x, y int, runes []rune, col int) {
	curSt := t.Cursor
	if !styleSet(curSt) {
		curSt = core.Style{Reverse: true}
	}
	if col < len(runes) {
		clip.Text(x, y, string(runes[col]), curSt, "")
	} else {
		clip.Text(x, y, " ", curSt, "")
	}
}

func (t *Textarea) ensureScroll(width, height int) {
	if width <= 0 || height <= 0 {
		return
	}
	if t.NoWrap {
		lines := t.lines()
		line, col := t.lineCol()
		if line < t.scrollY {
			t.scrollY = line
		}
		if line >= t.scrollY+height {
			t.scrollY = line - height + 1
		}
		t.scrollY = clamp(t.scrollY, 0, max(0, len(lines)-height))
		runes := t.lineRunes(line)
		prefixW := textutil.Width(string(runes[:min(col, len(runes))]))
		if prefixW < t.scrollX {
			t.scrollX = prefixW
		}
		if prefixW-t.scrollX >= width {
			t.scrollX = prefixW - width + 1
		}
		if t.scrollX < 0 {
			t.scrollX = 0
		}
		return
	}
	segs, idx, _ := t.locateVisual(width)
	if idx < t.scrollY {
		t.scrollY = idx
	}
	if idx >= t.scrollY+height {
		t.scrollY = idx - height + 1
	}
	t.scrollY = clamp(t.scrollY, 0, max(0, len(segs)-height))
	t.scrollX = 0
}

func (t *Textarea) cursorPos(n *core.Node) (int, int, bool) {
	inner := n.Bounds.Inset(n.Style.Padding)
	if inner.W <= 0 || inner.H <= 0 {
		return 0, 0, false
	}
	if t.lastWidth != inner.W {
		t.lastWidth = inner.W
		t.syncHeight()
	}
	t.ensureScroll(inner.W, inner.H)
	if t.NoWrap {
		line, col := t.lineCol()
		runes := t.lineRunes(line)
		x := inner.X + textutil.Width(string(runes[:min(col, len(runes))])) - t.scrollX
		x = clamp(x, inner.X, inner.Right()-1)
		y := inner.Y + line - t.scrollY
		if y < inner.Y || y >= inner.Bottom() {
			return 0, 0, false
		}
		return x, y, true
	}
	_, vIdx, vx := t.locateVisual(inner.W)
	x := clamp(inner.X+vx, inner.X, inner.Right()-1)
	y := inner.Y + vIdx - t.scrollY
	if y < inner.Y || y >= inner.Bottom() {
		return 0, 0, false
	}
	return x, y, true
}

func (t *Textarea) event(n *core.Node, ev *core.Event) bool {
	if ev.Type != core.EventMouse {
		return false
	}
	switch ev.Mouse.Action {
	case core.MouseDown, core.MouseClick:
		inner := n.Bounds.Inset(n.Style.Padding)
		if inner.W <= 0 || inner.H <= 0 {
			return false
		}
		if t.NoWrap {
			lines := t.lines()
			line := t.scrollY + ev.Mouse.Y - inner.Y
			line = clamp(line, 0, max(0, len(lines)-1))
			target := ev.Mouse.X - inner.X + t.scrollX
			if target < 0 {
				target = 0
			}
			col := 0
			runes := t.lineRunes(line)
			width := 0
			for col < len(runes) {
				w := textutil.RuneWidth(runes[col])
				if w <= 0 {
					col++
					continue
				}
				if width+w > target {
					break
				}
				width += w
				col++
			}
			t.cursor = t.indexAt(line, col)
			t.desiredCol = -1
			n.MarkDirty()
			return true
		}
		if t.lastWidth != inner.W {
			t.lastWidth = inner.W
			t.syncHeight()
		}
		t.ensureScroll(inner.W, inner.H)
		segs := t.visualLines(inner.W)
		vidx := clamp(t.scrollY+ev.Mouse.Y-inner.Y, 0, max(0, len(segs)-1))
		seg := segs[vidx]
		runes := t.lineRunes(seg.line)
		col := colAtVisualX(runes, seg, ev.Mouse.X-inner.X)
		t.cursor = t.indexAt(seg.line, col)
		t.desiredCol = -1
		n.MarkDirty()
		return true
	}
	return false
}

func (t *Textarea) key(n *core.Node, ev *core.KeyEvent) bool {
	if ev.Paste {
		// Bracketed paste is literal text: a pasted newline must not submit,
		// and a stray pasted Esc must not cancel the surrounding operation.
		switch ev.Key {
		case core.KeyRune:
			if ev.Rune > 0 {
				t.insertText(string(ev.Rune))
			}
			return true
		case core.KeyEnter:
			t.insertText("\n")
			return true
		default:
			return true
		}
	}
	switch ev.Key {
	case core.KeyRune:
		if ev.Mods&(core.ModCtrl|core.ModAlt) != 0 {
			return t.control(ev.Rune)
		}
		if ev.Rune == 0 {
			return false
		}
		t.insertText(string(ev.Rune))
		return true
	case core.KeySpace:
		if ev.Mods&(core.ModCtrl|core.ModAlt) != 0 {
			return false
		}
		t.insertText(" ")
		return true
	case core.KeyBackspace:
		if ev.Mods&(core.ModCtrl|core.ModAlt) != 0 {
			start := t.prevWord(t.cursor)
			if start < t.cursor {
				t.value = append(t.value[:start], t.value[t.cursor:]...)
				t.cursor = start
				t.desiredCol = -1
				t.changed()
			}
			return true
		}
		if t.cursor > 0 {
			t.value = append(t.value[:t.cursor-1], t.value[t.cursor:]...)
			t.cursor--
			t.changed()
		}
		return true
	case core.KeyDelete:
		if ev.Mods&(core.ModCtrl|core.ModAlt) != 0 {
			end := t.nextWord(t.cursor)
			if end > t.cursor {
				t.value = append(t.value[:t.cursor], t.value[end:]...)
				t.desiredCol = -1
				t.changed()
			}
			return true
		}
		if t.cursor < len(t.value) {
			t.value = append(t.value[:t.cursor], t.value[t.cursor+1:]...)
			t.changed()
		}
		return true
	case core.KeyLeft:
		if ev.Mods&core.ModCtrl != 0 {
			t.cursor = t.prevWord(t.cursor)
		} else if t.cursor > 0 {
			t.cursor--
		}
		t.desiredCol = -1
		n.MarkDirty()
		return true
	case core.KeyRight:
		if ev.Mods&core.ModCtrl != 0 {
			t.cursor = t.nextWord(t.cursor)
		} else if t.cursor < len(t.value) {
			t.cursor++
		}
		t.desiredCol = -1
		n.MarkDirty()
		return true
	case core.KeyUp:
		t.moveVertical(-1)
		return true
	case core.KeyDown:
		t.moveVertical(1)
		return true
	case core.KeyHome:
		line, _ := t.lineCol()
		t.cursor = t.indexAt(line, 0)
		t.desiredCol = -1
		n.MarkDirty()
		return true
	case core.KeyEnd:
		line, _ := t.lineCol()
		runes := t.lineRunes(line)
		t.cursor = t.indexAt(line, len(runes))
		t.desiredCol = -1
		n.MarkDirty()
		return true
	case core.KeyEnter:
		submitMod := ev.Mods&(core.ModCtrl|core.ModAlt) != 0
		if t.EnterSubmits {
			if ev.Mods&(core.ModShift|core.ModAlt|core.ModCtrl) != 0 {
				t.insertText("\n")
				return true
			}
			t.submit()
			return true
		}
		if submitMod {
			t.submit()
			return true
		}
		t.insertText("\n")
		return true
	case core.KeyEsc:
		if t.OnCancel != nil {
			t.OnCancel()
			return true
		}
		return false
	}
	return false
}

func (t *Textarea) submit() {
	if t.OnSubmit != nil {
		t.OnSubmit(t.Value())
	}
}

func (t *Textarea) moveVertical(dir int) {
	width := t.wrapWidth()
	if t.NoWrap || width <= 0 {
		line, col := t.lineCol()
		if t.desiredCol < 0 {
			t.desiredCol = col
		}
		target := line + dir
		lines := t.lines()
		if target < 0 || target >= len(lines) {
			return
		}
		runes := t.lineRunes(target)
		t.cursor = t.indexAt(target, min(t.desiredCol, len(runes)))
		t.Node.MarkDirty()
		return
	}
	segs, idx, vx := t.locateVisual(width)
	if t.desiredCol < 0 {
		t.desiredCol = vx
	}
	target := idx + dir
	if target < 0 || target >= len(segs) {
		return
	}
	seg := segs[target]
	runes := t.lineRunes(seg.line)
	col := colAtVisualX(runes, seg, t.desiredCol)
	t.cursor = t.indexAt(seg.line, col)
	t.Node.MarkDirty()
}

func (t *Textarea) control(r rune) bool {
	switch r {
	case 'a', 'A':
		line, _ := t.lineCol()
		t.cursor = t.indexAt(line, 0)
	case 'e', 'E':
		line, _ := t.lineCol()
		t.cursor = t.indexAt(line, len(t.lineRunes(line)))
	case 'u', 'U':
		line, _ := t.lineCol()
		start := t.indexAt(line, 0)
		if t.cursor > start {
			t.value = append(t.value[:start], t.value[t.cursor:]...)
			t.cursor = start
			t.changed()
		}
	case 'k', 'K':
		line, _ := t.lineCol()
		end := t.indexAt(line, len(t.lineRunes(line)))
		if t.cursor < end {
			t.value = append(t.value[:t.cursor], t.value[end:]...)
			t.changed()
		}
	case 'w', 'W':
		start := t.prevWord(t.cursor)
		if start < t.cursor {
			t.value = append(t.value[:start], t.value[t.cursor:]...)
			t.cursor = start
			t.changed()
		}
	case 'j', 'J':
		t.insertText("\n")
		return true
	default:
		return false
	}
	t.desiredCol = -1
	t.Node.MarkDirty()
	return true
}

func (t *Textarea) prevWord(pos int) int {
	for pos > 0 && isSpace(t.value[pos-1]) {
		pos--
	}
	for pos > 0 && !isSpace(t.value[pos-1]) {
		pos--
	}
	return pos
}

func (t *Textarea) nextWord(pos int) int {
	for pos < len(t.value) && !isSpace(t.value[pos]) {
		pos++
	}
	for pos < len(t.value) && isSpace(t.value[pos]) {
		pos++
	}
	return pos
}

func (t *Textarea) insertText(s string) {
	runes := []rune(s)
	next := make([]rune, 0, len(t.value)+len(runes))
	next = append(next, t.value[:t.cursor]...)
	next = append(next, runes...)
	next = append(next, t.value[t.cursor:]...)
	t.value = next
	t.cursor += len(runes)
	t.desiredCol = -1
	t.changed()
}

func (t *Textarea) changed() {
	t.syncHeight()
	t.Node.MarkDirty()
	if t.OnChange != nil {
		t.OnChange(t.Value())
	}
}
