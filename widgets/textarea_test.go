package widgets

import (
	"strings"
	"testing"

	"github.com/topcheer/go-opentui/core"
)

func textareaKey(t *Textarea, ev core.KeyEvent) {
	t.Node.KeyFunc(t.Node, &ev)
}

func TestTextareaEnterSubmits(t *testing.T) {
	submitted := ""
	ta := NewTextarea("ta", TextareaOptions{
		EnterSubmits: true,
		OnSubmit:     func(s string) { submitted = s },
	})
	ta.Node.SetBounds(core.Rect{X: 0, Y: 0, W: 20, H: 3})
	textareaKey(ta, core.KeyEvent{Key: core.KeyRune, Rune: 'h'})
	textareaKey(ta, core.KeyEvent{Key: core.KeyRune, Rune: 'i'})
	textareaKey(ta, core.KeyEvent{Key: core.KeyEnter})
	if submitted != "hi" {
		t.Fatalf("submitted %q", submitted)
	}
	textareaKey(ta, core.KeyEvent{Key: core.KeyEnter, Mods: core.ModShift})
	if ta.Value() != "hi\n" {
		t.Fatalf("value %q", ta.Value())
	}
}

func TestTextareaPasteEnterInsertsNewline(t *testing.T) {
	submitted := 0
	ta := NewTextarea("ta", TextareaOptions{
		EnterSubmits: true,
		OnSubmit:     func(string) { submitted++ },
	})
	ta.Node.SetBounds(core.Rect{X: 0, Y: 0, W: 20, H: 3})
	textareaKey(ta, core.KeyEvent{Key: core.KeyRune, Rune: 'a', Paste: true})
	textareaKey(ta, core.KeyEvent{Key: core.KeyEnter, Paste: true})
	textareaKey(ta, core.KeyEvent{Key: core.KeyRune, Rune: 'b', Paste: true})
	if got := ta.Value(); got != "a\nb" {
		t.Fatalf("value %q, want %q", got, "a\nb")
	}
	if submitted != 0 {
		t.Fatalf("pasted Enter submitted %d times", submitted)
	}
}

func TestTextareaPasteEscDoesNotCancel(t *testing.T) {
	cancelled := 0
	ta := NewTextarea("ta", TextareaOptions{OnCancel: func() { cancelled++ }})
	ta.Node.SetBounds(core.Rect{X: 0, Y: 0, W: 20, H: 3})
	textareaKey(ta, core.KeyEvent{Key: core.KeyEsc, Paste: true})
	if cancelled != 0 {
		t.Fatalf("pasted Esc cancelled %d times", cancelled)
	}
}

func TestTextareaDefaultEnterNewline(t *testing.T) {
	submitted := ""
	ta := NewTextarea("ta", TextareaOptions{
		OnSubmit: func(s string) { submitted = s },
	})
	ta.Node.SetBounds(core.Rect{X: 0, Y: 0, W: 20, H: 3})
	textareaKey(ta, core.KeyEvent{Key: core.KeyRune, Rune: 'a'})
	textareaKey(ta, core.KeyEvent{Key: core.KeyEnter})
	textareaKey(ta, core.KeyEvent{Key: core.KeyRune, Rune: 'b'})
	if ta.Value() != "a\nb" {
		t.Fatalf("value %q", ta.Value())
	}
	textareaKey(ta, core.KeyEvent{Key: core.KeyEnter, Mods: core.ModCtrl})
	if submitted != "a\nb" {
		t.Fatalf("submitted %q", submitted)
	}
}

func TestTextareaVerticalMovement(t *testing.T) {
	ta := NewTextarea("ta", TextareaOptions{Value: "abc\ndef"})
	ta.Node.SetBounds(core.Rect{X: 0, Y: 0, W: 20, H: 3})
	textareaKey(ta, core.KeyEvent{Key: core.KeyUp})
	if ta.cursor != 3 {
		t.Fatalf("cursor %d", ta.cursor)
	}
	textareaKey(ta, core.KeyEvent{Key: core.KeyDown})
	if ta.cursor != 7 {
		t.Fatalf("cursor %d", ta.cursor)
	}
	textareaKey(ta, core.KeyEvent{Key: core.KeyUp})
	textareaKey(ta, core.KeyEvent{Key: core.KeyRune, Rune: 'X'})
	if ta.Value() != "abcX\ndef" {
		t.Fatalf("value %q", ta.Value())
	}
}

func TestTextareaBackspaceMergesLines(t *testing.T) {
	ta := NewTextarea("ta", TextareaOptions{Value: "a\nb"})
	ta.Node.SetBounds(core.Rect{X: 0, Y: 0, W: 20, H: 3})
	ta.cursor = 2
	textareaKey(ta, core.KeyEvent{Key: core.KeyBackspace})
	if ta.Value() != "ab" || ta.cursor != 1 {
		t.Fatalf("value %q cursor %d", ta.Value(), ta.cursor)
	}
}

func TestTextareaHeightClamp(t *testing.T) {
	ta := NewTextarea("ta", TextareaOptions{MinLines: 1, MaxLines: 3})
	ta.SetValue("a\nb\nc\nd")
	if ta.Node.Style.Height != core.Px(3) {
		t.Fatalf("height %+v", ta.Node.Style.Height)
	}
	ta.SetValue("a")
	if ta.Node.Style.Height != core.Px(1) {
		t.Fatalf("height %+v", ta.Node.Style.Height)
	}
}

func TestTextareaPasteNewline(t *testing.T) {
	ta := NewTextarea("ta", TextareaOptions{})
	ta.Node.SetBounds(core.Rect{X: 0, Y: 0, W: 20, H: 3})
	textareaKey(ta, core.KeyEvent{Key: core.KeyRune, Rune: '\n', Paste: true})
	if ta.Value() != "\n" {
		t.Fatalf("value %q", ta.Value())
	}
}

func drawTextarea(ta *Textarea, w, h int) []string {
	ta.Node.SetBounds(core.Rect{X: 0, Y: 0, W: w, H: h})
	buf := core.NewBuffer(w, h)
	ctx := core.DrawContext{Buf: buf, Clip: core.Rect{X: 0, Y: 0, W: w, H: h}}
	ta.Node.Draw(&ctx)
	return buf.Lines()
}

func TestTextareaSoftWrapCJK(t *testing.T) {
	ta := NewTextarea("ta", TextareaOptions{Value: "一二三四五六七八九十", MinLines: 1, MaxLines: 5})
	segs := ta.visualLines(4)
	if len(segs) != 5 {
		t.Fatalf("segments %d: %+v", len(segs), segs)
	}
	drawTextarea(ta, 4, 5)
	if ta.Node.Style.Height != core.Px(5) {
		t.Fatalf("height %+v", ta.Node.Style.Height)
	}
	x, y, ok := ta.cursorPos(ta.Node)
	if !ok || x < 0 || x >= 4 || y != 4 {
		t.Fatalf("cursor %d,%d ok=%v", x, y, ok)
	}
	// Up moves to the previous visual line, preserving the cell column.
	textareaKey(ta, core.KeyEvent{Key: core.KeyUp})
	if ta.cursor != 8 {
		t.Fatalf("cursor after up %d", ta.cursor)
	}
	textareaKey(ta, core.KeyEvent{Key: core.KeyDown})
	if ta.cursor != 10 {
		t.Fatalf("cursor after down %d", ta.cursor)
	}
}

func TestTextareaSoftWrapTypingGrowsHeight(t *testing.T) {
	ta := NewTextarea("ta", TextareaOptions{MinLines: 1, MaxLines: 5})
	drawTextarea(ta, 4, 1)
	for _, r := range "一二三四五" {
		textareaKey(ta, core.KeyEvent{Key: core.KeyRune, Rune: r})
	}
	if ta.Value() != "一二三四五" {
		t.Fatalf("value %q", ta.Value())
	}
	if ta.Node.Style.Height != core.Px(3) {
		t.Fatalf("height %+v", ta.Node.Style.Height)
	}
}

func TestTextareaSoftWrapScrollKeepsCursorVisible(t *testing.T) {
	ta := NewTextarea("ta", TextareaOptions{
		Value:    "一二三四五六七八九十",
		MinLines: 1,
		MaxLines: 2,
	})
	lines := drawTextarea(ta, 4, 2)
	if ta.Node.Style.Height != core.Px(2) {
		t.Fatalf("height %+v", ta.Node.Style.Height)
	}
	x, y, ok := ta.cursorPos(ta.Node)
	if !ok || x < 0 || x >= 4 || y < 0 || y >= 2 {
		t.Fatalf("cursor %d,%d ok=%v", x, y, ok)
	}
	// The last two visual lines (七八 / 九十) are rendered after scrolling.
	joined := strings.Join(lines, "")
	if !strings.Contains(strings.ReplaceAll(joined, " ", ""), "七八九十") {
		t.Fatalf("rendered lines %q", lines)
	}
}

func TestTextareaWordWrapAndClick(t *testing.T) {
	ta := NewTextarea("ta", TextareaOptions{Value: "hello world foo"})
	segs := ta.visualLines(7)
	if len(segs) != 3 {
		t.Fatalf("segments %+v", segs)
	}
	runes := []rune("hello world foo")
	got := []string{
		string(runes[segs[0].start:segs[0].end]),
		string(runes[segs[1].start:segs[1].end]),
		string(runes[segs[2].start:segs[2].end]),
	}
	want := []string{"hello ", "world ", "foo"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("segment %d %q want %q", i, got[i], want[i])
		}
	}
	drawTextarea(ta, 7, 3)
	ev := &core.Event{Type: core.EventMouse, Mouse: core.MouseEvent{Action: core.MouseClick, X: 1, Y: 1}}
	if !ta.Node.EventFunc(ta.Node, ev) {
		t.Fatal("click not handled")
	}
	if ta.cursor != 7 {
		t.Fatalf("cursor after click %d", ta.cursor)
	}
}

func TestTextareaNoWrapHorizontalScroll(t *testing.T) {
	ta := NewTextarea("ta", TextareaOptions{Value: "abcdefghij", NoWrap: true, MaxLines: 1})
	lines := drawTextarea(ta, 4, 1)
	if ta.Node.Style.Height != core.Px(1) {
		t.Fatalf("height %+v", ta.Node.Style.Height)
	}
	if len(ta.visualLines(4)) != 1 {
		t.Fatal("NoWrap should not split logical lines")
	}
	if !strings.Contains(lines[0], "hij") {
		t.Fatalf("expected tail of line, got %q", lines[0])
	}
	x, y, ok := ta.cursorPos(ta.Node)
	if !ok || x != 3 || y != 0 {
		t.Fatalf("cursor %d,%d ok=%v", x, y, ok)
	}
}

func TestTextareaWordDeleteShortcuts(t *testing.T) {
	ta := NewTextarea("ta", TextareaOptions{Value: "one two three"})
	ta.Node.HandleKey(&core.KeyEvent{Key: core.KeyBackspace, Mods: core.ModCtrl})
	if ta.Value() != "one two " {
		t.Fatalf("Ctrl+Backspace = %q want %q", ta.Value(), "one two ")
	}
	ta.Node.HandleKey(&core.KeyEvent{Key: core.KeyHome})
	ta.Node.HandleKey(&core.KeyEvent{Key: core.KeyDelete, Mods: core.ModCtrl})
	if ta.Value() != "two " {
		t.Fatalf("Ctrl+Delete = %q want %q", ta.Value(), "two ")
	}
}
