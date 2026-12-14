package widgets

import (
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
