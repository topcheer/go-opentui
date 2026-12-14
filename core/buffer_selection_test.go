package core

import "testing"

func TestExtractSelectionBasicAndTrim(t *testing.T) {
	b := NewBuffer(10, 2)
	b.TextClip(Rect{X: 0, Y: 0, W: 10, H: 2}, 0, 0, "first line", Style{}, "")
	b.TextClip(Rect{X: 0, Y: 0, W: 10, H: 2}, 0, 1, "second", Style{}, "")
	if got := b.ExtractSelection(CellPos{X: 0, Y: 0}, CellPos{X: 9, Y: 0}); got != "first line" {
		t.Fatalf("trailing spaces not trimmed: %q", got)
	}
	if got := b.ExtractSelection(CellPos{X: 0, Y: 0}, CellPos{X: 5, Y: 1}); got != "first line\nsecond" {
		t.Fatalf("multiline %q", got)
	}
	// Reversed endpoints normalize.
	if got := b.ExtractSelection(CellPos{X: 5, Y: 1}, CellPos{X: 6, Y: 0}); got != "line\nsecond" {
		t.Fatalf("reverse range %q", got)
	}
}

func TestExtractSelectionWideRunes(t *testing.T) {
	b := NewBuffer(10, 2)
	b.TextClip(Rect{X: 0, Y: 0, W: 10, H: 2}, 0, 0, "a中b", Style{}, "")
	b.TextClip(Rect{X: 0, Y: 0, W: 10, H: 2}, 0, 1, "😀x", Style{}, "")
	if got := b.ExtractSelection(CellPos{X: 3, Y: 0}, CellPos{X: 0, Y: 0}); got != "a中b" {
		t.Fatalf("wide range %q", got)
	}
	// Selection starting on the continuation cell includes the whole rune.
	if got := b.ExtractSelection(CellPos{X: 2, Y: 0}, CellPos{X: 3, Y: 0}); got != "中b" {
		t.Fatalf("continuation start %q", got)
	}
	if got := b.ExtractSelection(CellPos{X: 0, Y: 1}, CellPos{X: 2, Y: 1}); got != "😀x" {
		t.Fatalf("emoji %q", got)
	}
}

func TestHighlightSelectionWideRune(t *testing.T) {
	b := NewBuffer(6, 1)
	b.TextClip(Rect{X: 0, Y: 0, W: 6, H: 1}, 0, 0, "a中b", Style{}, "")
	// Selecting only the continuation cell highlights the whole rune.
	b.HighlightSelection(CellPos{X: 2, Y: 0}, CellPos{X: 2, Y: 0}, Style{Reverse: true})
	lead := b.Cells[1]
	cont := b.Cells[2]
	if !lead.Style.Reverse || !cont.Style.Reverse {
		t.Fatalf("wide glyph not highlighted lead=%+v cont=%+v", lead.Style, cont.Style)
	}
	if b.Cells[0].Style.Reverse || b.Cells[3].Style.Reverse {
		t.Fatal("neighbour cells highlighted")
	}
	// Reverse toggles: highlighting the already-reversed lead restores it.
	b.HighlightSelection(CellPos{X: 1, Y: 0}, CellPos{X: 1, Y: 0}, Style{Reverse: true})
	if b.Cells[1].Style.Reverse {
		t.Fatal("expected reverse toggle")
	}
}
