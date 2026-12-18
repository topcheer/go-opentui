package widgets

import (
	"strings"

	"github.com/topcheer/go-opentui/core"
	"github.com/topcheer/go-opentui/textutil"
)

type InputOptions struct {
	Style       core.Style
	FocusStyle  core.Style
	CursorStyle core.Style
	Placeholder string
	Value       string
	OnChange    func(string)
	OnSubmit    func(string)
	OnCancel    func()
	// Mask replaces every visible rune with this character (for secrets).
	Mask rune
}

type Input struct {
	Node        *core.Node
	Style       core.Style
	Focus       core.Style
	Cursor      core.Style
	Placeholder string
	OnChange    func(string)
	OnSubmit    func(string)
	OnCancel    func()
	Mask        rune

	value  []rune
	cursor int
	scroll int
}

func NewInput(id string, opts InputOptions) *Input {
	in := &Input{
		Node:        core.NewNode(id),
		Style:       opts.Style,
		Focus:       opts.FocusStyle,
		Cursor:      opts.CursorStyle,
		Placeholder: opts.Placeholder,
		OnChange:    opts.OnChange,
		OnSubmit:    opts.OnSubmit,
		OnCancel:    opts.OnCancel,
		Mask:        opts.Mask,
	}
	in.Node.Style.Height = core.Px(1)
	in.Node.Focusable = true
	in.value = []rune(opts.Value)
	in.cursor = len(in.value)
	in.Node.MeasureFunc = in.measure
	in.Node.DrawFunc = in.draw
	in.Node.EventFunc = in.event
	in.Node.AllowSelection = true
	in.Node.KeyFunc = in.key
	in.Node.CursorFunc = in.cursorPos
	return in
}

func (in *Input) Value() string {
	return string(in.value)
}

// displayText applies the optional secret mask while preserving rune widths.
func (in *Input) displayText(s string) string {
	if in.Mask == 0 {
		return s
	}
	return strings.Map(func(r rune) rune {
		if textutil.RuneWidth(r) <= 0 {
			return r
		}
		return in.Mask
	}, s)
}

func (in *Input) SetValue(s string) {
	in.value = []rune(s)
	in.cursor = len(in.value)
	in.scroll = 0
	in.Node.MarkDirty()
}

func (in *Input) SetCursor(index int) {
	in.cursor = clamp(index, 0, len(in.value))
	in.Node.MarkDirty()
}

func (in *Input) measure(n *core.Node, availW int) (int, int) {
	w := textutil.Width(in.displayText(string(in.value))) + 1
	if in.Placeholder != "" {
		w = max(w, textutil.Width(in.Placeholder)+1)
	}
	if availW > 0 && w > availW {
		w = availW
	}
	return max(1, w), 1
}

func (in *Input) draw(n *core.Node, ctx *core.DrawContext) {
	inner := n.Bounds.Inset(n.Style.Padding)
	if inner.W <= 0 || inner.H <= 0 {
		return
	}
	st := in.Style
	if n.Focused && styleSet(in.Focus) {
		st = in.Focus
	}
	if !st.Bg.IsDefault() {
		ctx.Fill(inner, core.Style{Bg: st.Bg})
	}
	if len(in.value) == 0 && in.Placeholder != "" {
		dim := st
		dim.Dim = true
		ctx.Text(inner.X, inner.Y, textutil.Truncate(in.Placeholder, inner.W, "…"), dim, "")
		if !n.Focused {
			return
		}
	}
	in.ensureScroll(inner.W)
	clip := ctx.WithClip(inner)
	prefix := in.displayText(string(in.value[:in.cursor]))
	prefixW := textutil.Width(prefix)
	x := inner.X - in.scroll
	clip.Text(x, inner.Y, prefix, st, "")
	curSt := in.Cursor
	if !styleSet(curSt) {
		curSt = core.Style{Reverse: true}
	}
	if in.cursor < len(in.value) {
		clip.Text(x+prefixW, inner.Y, in.displayText(string(in.value[in.cursor])), curSt, "")
		suffix := in.displayText(string(in.value[in.cursor+1:]))
		if suffix != "" {
			clip.Text(x+prefixW+textutil.RuneWidth(in.value[in.cursor]), inner.Y, suffix, st, "")
		}
	} else if n.Focused && len(in.value) > 0 {
		clip.Text(x+prefixW, inner.Y, " ", curSt, "")
	}
}

func (in *Input) ensureScroll(width int) {
	if width <= 0 {
		return
	}
	prefixW := textutil.Width(in.displayText(string(in.value[:in.cursor])))
	if prefixW-in.scroll >= width {
		in.scroll = prefixW - width + 1
	}
	if prefixW < in.scroll {
		in.scroll = prefixW
	}
	if in.scroll < 0 {
		in.scroll = 0
	}
}

func (in *Input) cursorPos(n *core.Node) (int, int, bool) {
	inner := n.Bounds.Inset(n.Style.Padding)
	if inner.W <= 0 || inner.H <= 0 {
		return 0, 0, false
	}
	in.ensureScroll(inner.W)
	x := inner.X - in.scroll + textutil.Width(in.displayText(string(in.value[:in.cursor])))
	x = clamp(x, inner.X, inner.Right()-1)
	return x, inner.Y, true
}

func (in *Input) event(n *core.Node, ev *core.Event) bool {
	if ev.Type != core.EventMouse {
		return false
	}
	switch ev.Mouse.Action {
	case core.MouseDown, core.MouseClick:
		in.SetCursor(in.indexAt(ev.Mouse.X))
		return true
	}
	return false
}

func (in *Input) indexAt(x int) int {
	inner := in.Node.Bounds.Inset(in.Node.Style.Padding)
	target := x - inner.X + in.scroll
	if target <= 0 {
		return 0
	}
	col := 0
	for i, r := range in.value {
		w := textutil.RuneWidth(r)
		if w <= 0 {
			continue
		}
		if col+w > target {
			return i
		}
		col += w
	}
	return len(in.value)
}

func (in *Input) key(n *core.Node, ev *core.KeyEvent) bool {
	if ev.Paste {
		// Bracketed paste is literal text. A single-line Input turns pasted
		// newlines into spaces; a pasted Esc must not cancel the operation.
		switch ev.Key {
		case core.KeyRune:
			if ev.Rune == '\n' || ev.Rune == '\r' {
				in.insertText(" ")
			} else if ev.Rune > 0 {
				in.insertText(string(ev.Rune))
			}
			return true
		case core.KeyEnter:
			in.insertText(" ")
			return true
		default:
			return true
		}
	}
	switch ev.Key {
	case core.KeyRune:
		if ev.Mods&(core.ModCtrl|core.ModAlt) != 0 {
			return in.control(ev.Rune)
		}
		if ev.Rune == 0 {
			return false
		}
		in.insertText(string(ev.Rune))
		return true
	case core.KeySpace:
		if ev.Mods&(core.ModCtrl|core.ModAlt) != 0 {
			return false
		}
		in.insertText(" ")
		return true
	case core.KeyBackspace:
		if ev.Mods&(core.ModCtrl|core.ModAlt) != 0 {
			start := in.prevWord(in.cursor)
			if start < in.cursor {
				in.value = append(in.value[:start], in.value[in.cursor:]...)
				in.cursor = start
				in.changed()
			}
			return true
		}
		if in.cursor > 0 {
			in.value = append(in.value[:in.cursor-1], in.value[in.cursor:]...)
			in.cursor--
			in.changed()
		}
		return true
	case core.KeyDelete:
		if ev.Mods&(core.ModCtrl|core.ModAlt) != 0 {
			end := in.nextWord(in.cursor)
			if end > in.cursor {
				in.value = append(in.value[:in.cursor], in.value[end:]...)
				in.changed()
			}
			return true
		}
		if in.cursor < len(in.value) {
			in.value = append(in.value[:in.cursor], in.value[in.cursor+1:]...)
			in.changed()
		}
		return true
	case core.KeyLeft:
		if ev.Mods&core.ModCtrl != 0 {
			in.cursor = in.prevWord(in.cursor)
		} else if in.cursor > 0 {
			in.cursor--
		}
		n.MarkDirty()
		return true
	case core.KeyRight:
		if ev.Mods&core.ModCtrl != 0 {
			in.cursor = in.nextWord(in.cursor)
		} else if in.cursor < len(in.value) {
			in.cursor++
		}
		n.MarkDirty()
		return true
	case core.KeyHome:
		in.cursor = 0
		n.MarkDirty()
		return true
	case core.KeyEnd:
		in.cursor = len(in.value)
		n.MarkDirty()
		return true
	case core.KeyEnter:
		if in.OnSubmit != nil {
			in.OnSubmit(in.Value())
		}
		return true
	case core.KeyEsc:
		if in.OnCancel != nil {
			in.OnCancel()
			return true
		}
		return false
	}
	return false
}

func (in *Input) control(r rune) bool {
	switch r {
	case 'a', 'A':
		in.cursor = 0
	case 'e', 'E':
		in.cursor = len(in.value)
	case 'u', 'U':
		if in.cursor > 0 {
			in.value = append([]rune{}, in.value[in.cursor:]...)
			in.cursor = 0
			in.changed()
		}
	case 'k', 'K':
		if in.cursor < len(in.value) {
			in.value = append([]rune{}, in.value[:in.cursor]...)
			in.changed()
		}
	case 'w', 'W':
		start := in.prevWord(in.cursor)
		if start < in.cursor {
			in.value = append(in.value[:start], in.value[in.cursor:]...)
			in.cursor = start
			in.changed()
		}
	default:
		return false
	}
	in.Node.MarkDirty()
	return true
}

func (in *Input) prevWord(pos int) int {
	for pos > 0 && isSpace(in.value[pos-1]) {
		pos--
	}
	for pos > 0 && !isSpace(in.value[pos-1]) {
		pos--
	}
	return pos
}

func (in *Input) nextWord(pos int) int {
	for pos < len(in.value) && !isSpace(in.value[pos]) {
		pos++
	}
	for pos < len(in.value) && isSpace(in.value[pos]) {
		pos++
	}
	return pos
}

func isSpace(r rune) bool {
	return r == ' ' || r == '\t' || r == '\n' || r == '\r'
}

func (in *Input) insertText(s string) {
	runes := []rune(s)
	next := make([]rune, 0, len(in.value)+len(runes))
	next = append(next, in.value[:in.cursor]...)
	next = append(next, runes...)
	next = append(next, in.value[in.cursor:]...)
	in.value = next
	in.cursor += len(runes)
	in.changed()
}

func (in *Input) changed() {
	in.Node.MarkDirty()
	if in.OnChange != nil {
		in.OnChange(in.Value())
	}
}
