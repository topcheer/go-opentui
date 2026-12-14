package widgets

import (
	"testing"

	"github.com/topcheer/go-opentui/core"
)

func TestButtonKeyboardActivationAndFocusability(t *testing.T) {
	clicks := 0
	b := NewButton("btn", ButtonOptions{Label: "Go", OnClick: func() { clicks++ }})
	if !b.Node.Focusable {
		t.Fatal("button should be focusable for keyboard/Tab navigation")
	}
	for _, ev := range []core.KeyEvent{
		{Key: core.KeyEnter},
		{Key: core.KeySpace},
		{Key: core.KeyRune, Rune: ' '},
	} {
		if !b.Node.HandleKey(&ev) {
			t.Fatalf("button did not handle %+v", ev)
		}
	}
	if clicks != 3 {
		t.Fatalf("clicks = %d, want 3", clicks)
	}
	// Unrelated keys fall through so dialog-level handlers can see them.
	if b.Node.HandleKey(&core.KeyEvent{Key: core.KeyEsc}) {
		t.Fatal("button should not consume Esc")
	}
}
