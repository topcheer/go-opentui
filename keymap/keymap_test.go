package keymap

import (
	"testing"

	"github.com/topcheer/go-opentui/core"
)

func TestBindDispatchAndHandleKey(t *testing.T) {
	km := New()
	hit := false
	km.Bind("ctrl+p", "palette.open")
	km.On("palette.open", func() { hit = true })
	if !km.HandleKey(core.KeyEvent{Key: core.KeyRune, Rune: 'p', Mods: core.ModCtrl}) {
		t.Fatal("expected handled")
	}
	if !hit {
		t.Fatal("expected command")
	}
	if km.KeyFor("palette.open") != "ctrl+p" {
		t.Fatalf("got %q", km.KeyFor("palette.open"))
	}
	if km.HandleKey(core.KeyEvent{Key: core.KeyRune, Rune: 'z'}) {
		t.Fatal("expected unhandled")
	}
}

func TestKeyEventString(t *testing.T) {
	cases := []struct {
		ev   core.KeyEvent
		want string
	}{
		{core.KeyEvent{Key: core.KeyRune, Rune: 'p', Mods: core.ModCtrl}, "ctrl+p"},
		{core.KeyEvent{Key: core.KeyRune, Rune: 'P', Mods: core.ModShift}, "shift+p"},
		{core.KeyEvent{Key: core.KeyTab}, "tab"},
		{core.KeyEvent{Key: core.KeyBacktab}, "shift+tab"},
		{core.KeyEvent{Key: core.KeySpace}, "space"},
	}
	for _, c := range cases {
		if got := c.ev.String(); got != c.want {
			t.Fatalf("got %q want %q", got, c.want)
		}
	}
}
