package snapshot

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/topcheer/go-opentui/core"
	"github.com/topcheer/go-opentui/opentui"
	"github.com/topcheer/go-opentui/widgets"
)

func TestSerializeStylesAndWideRunes(t *testing.T) {
	w, h := 6, 2
	cells := make([]tcell.SimCell, w*h)
	for i := range cells {
		cells[i] = tcell.SimCell{Runes: []rune{' '}}
	}
	cells[0] = tcell.SimCell{
		Runes: []rune{'中'},
		Style: tcell.StyleDefault.Foreground(tcell.NewRGBColor(0x89, 0xb4, 0xfa)).Bold(true),
	}
	cells[1] = tcell.SimCell{Runes: []rune{' '}, Style: cells[0].Style}
	cells[2] = tcell.SimCell{Runes: []rune{'a'}}
	cells[7] = tcell.SimCell{Runes: []rune{'b'}, Style: tcell.StyleDefault.Background(tcell.PaletteColor(236))}

	got := Serialize(cells, w, h)
	for _, want := range []string{
		"go-opentui snapshot 6x2",
		"00|中a   |",
		"00~ 0-2 fg=#89b4fa bg=default bold",
		"01| b    |",
		"01~ 1-2 fg=default bg=#303030",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in:\n%s", want, got)
		}
	}
}

func TestCaptureRendersTree(t *testing.T) {
	frame, err := Capture(24, 3, func(app *opentui.App) {
		app.Root().AddChild(widgets.NewText("hello", widgets.TextOptions{
			Text:  "hello snapshot",
			Style: core.Style{Fg: core.Palette(42)},
		}).Node)
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(frame, "hello snapshot") {
		t.Fatalf("frame missing text:\n%s", frame)
	}
	if !strings.Contains(frame, "fg=#00d787") {
		t.Fatalf("frame missing style:\n%s", frame)
	}
}

func TestDiffReportsChanges(t *testing.T) {
	got := Diff("a\nb\nc\n", "a\nB\nc\n")
	if !strings.Contains(got, "- b") || !strings.Contains(got, "+ B") {
		t.Fatalf("diff %q", got)
	}
}
