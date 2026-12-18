package widgets

import (
	"testing"

	"github.com/topcheer/go-opentui/core"
)

func sendKey(in *Input, ev core.KeyEvent) {
	in.Node.KeyFunc(in.Node, &ev)
}

func TestInputEditing(t *testing.T) {
	var changed []string
	in := NewInput("in", InputOptions{
		OnChange: func(s string) { changed = append(changed, s) },
	})
	in.Node.SetBounds(core.Rect{X: 0, Y: 0, W: 20, H: 1})

	for _, r := range "hello" {
		sendKey(in, core.KeyEvent{Key: core.KeyRune, Rune: r})
	}
	if in.Value() != "hello" {
		t.Fatalf("got %q", in.Value())
	}
	sendKey(in, core.KeyEvent{Key: core.KeySpace})
	sendKey(in, core.KeyEvent{Key: core.KeyRune, Rune: 'x'})
	if in.Value() != "hello x" {
		t.Fatalf("got %q", in.Value())
	}
	sendKey(in, core.KeyEvent{Key: core.KeyBackspace})
	if in.Value() != "hello " {
		t.Fatalf("got %q", in.Value())
	}
	sendKey(in, core.KeyEvent{Key: core.KeyHome})
	sendKey(in, core.KeyEvent{Key: core.KeyDelete})
	if in.Value() != "ello " {
		t.Fatalf("got %q", in.Value())
	}
	if len(changed) == 0 {
		t.Fatal("expected change callbacks")
	}
}

func TestInputPasteNewline(t *testing.T) {
	in := NewInput("in", InputOptions{})
	in.Node.SetBounds(core.Rect{X: 0, Y: 0, W: 20, H: 1})
	sendKey(in, core.KeyEvent{Key: core.KeyRune, Rune: '\n', Paste: true})
	if in.Value() != " " {
		t.Fatalf("got %q", in.Value())
	}
}

func TestInputPasteEnterInsertsSpace(t *testing.T) {
	in := NewInput("in", InputOptions{})
	in.Node.SetBounds(core.Rect{X: 0, Y: 0, W: 20, H: 1})
	sendKey(in, core.KeyEvent{Key: core.KeyRune, Rune: 'a', Paste: true})
	sendKey(in, core.KeyEvent{Key: core.KeyEnter, Paste: true})
	sendKey(in, core.KeyEvent{Key: core.KeyRune, Rune: 'b', Paste: true})
	if got := in.Value(); got != "a b" {
		t.Fatalf("got %q", got)
	}
}

func TestInputSubmitAndControl(t *testing.T) {
	submitted := ""
	in := NewInput("in", InputOptions{
		Value:    "hello world",
		OnSubmit: func(s string) { submitted = s },
	})
	in.Node.SetBounds(core.Rect{X: 0, Y: 0, W: 20, H: 1})
	sendKey(in, core.KeyEvent{Key: core.KeyRune, Rune: 'w', Mods: core.ModCtrl})
	if in.Value() != "hello " {
		t.Fatalf("got %q", in.Value())
	}
	sendKey(in, core.KeyEvent{Key: core.KeyRune, Rune: 't'})
	sendKey(in, core.KeyEvent{Key: core.KeyRune, Rune: 'h'})
	sendKey(in, core.KeyEvent{Key: core.KeyRune, Rune: 'e'})
	sendKey(in, core.KeyEvent{Key: core.KeyRune, Rune: 'r'})
	sendKey(in, core.KeyEvent{Key: core.KeyRune, Rune: 'e'})
	sendKey(in, core.KeyEvent{Key: core.KeyEnter})
	if submitted != "hello there" {
		t.Fatalf("got %q", submitted)
	}
	sendKey(in, core.KeyEvent{Key: core.KeyRune, Rune: 'a', Mods: core.ModCtrl})
	if in.cursor != 0 {
		t.Fatalf("cursor %d", in.cursor)
	}
}

func TestInputIndexAt(t *testing.T) {
	in := NewInput("in", InputOptions{Value: "你好"})
	in.Node.SetBounds(core.Rect{X: 2, Y: 0, W: 10, H: 1})
	if got := in.indexAt(2); got != 0 {
		t.Fatalf("got %d", got)
	}
	if got := in.indexAt(4); got != 1 {
		t.Fatalf("got %d", got)
	}
	if got := in.indexAt(9); got != 2 {
		t.Fatalf("got %d", got)
	}
}

func TestInputWordDeleteShortcuts(t *testing.T) {
	in := NewInput("in", InputOptions{Value: "hello world"})
	in.Node.HandleKey(&core.KeyEvent{Key: core.KeyBackspace, Mods: core.ModCtrl})
	if in.Value() != "hello " {
		t.Fatalf("Ctrl+Backspace = %q want %q", in.Value(), "hello ")
	}
	in.Node.HandleKey(&core.KeyEvent{Key: core.KeyHome})
	in.Node.HandleKey(&core.KeyEvent{Key: core.KeyDelete, Mods: core.ModCtrl})
	if in.Value() != "" {
		t.Fatalf("Ctrl+Delete = %q want empty", in.Value())
	}
}

func TestInputSecretMaskPreservesValue(t *testing.T) {
	in := NewInput("secret", InputOptions{Value: "xoxb-secret", Mask: '•'})
	if in.Value() != "xoxb-secret" {
		t.Fatalf("value changed: %q", in.Value())
	}
	if got := in.displayText(in.Value()); got != "•••••••••••" {
		t.Fatalf("masked display = %q", got)
	}
	if got := in.displayText(""); got != "" {
		t.Fatalf("empty mask = %q", got)
	}
}
