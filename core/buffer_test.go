package core

import "testing"

func TestTextClipAndWideRunes(t *testing.T) {
	b := NewBuffer(6, 1)
	b.TextClip(Rect{X: 0, Y: 0, W: 6, H: 1}, 0, 0, "你好", Style{}, "")
	if got := b.Line(0); got != "你 好   " {
		t.Fatalf("got %q", got)
	}
	if c, _ := b.CellAt(1, 0); !c.Cont {
		t.Fatal("expected continuation cell")
	}
}

func TestTextClipTruncatesWideRune(t *testing.T) {
	b := NewBuffer(3, 1)
	b.TextClip(Rect{X: 0, Y: 0, W: 3, H: 1}, 0, 0, "你好", Style{}, "")
	if got := b.Line(0); got != "你  " {
		t.Fatalf("got %q", got)
	}
}

func TestLinkAt(t *testing.T) {
	b := NewBuffer(10, 1)
	b.TextClip(Rect{X: 0, Y: 0, W: 10, H: 1}, 0, 0, "hello", Style{}, "https://example.com")
	if got := b.LinkAt(2, 0); got != "https://example.com" {
		t.Fatalf("got %q", got)
	}
	if got := b.LinkAt(9, 0); got != "" {
		t.Fatalf("got %q", got)
	}
}

func TestResizePreservesContent(t *testing.T) {
	b := NewBuffer(4, 2)
	b.TextClip(Rect{X: 0, Y: 0, W: 4, H: 2}, 0, 0, "ab", Style{}, "")
	b.Resize(6, 3)
	if got := b.Line(0); got != "ab    " {
		t.Fatalf("got %q", got)
	}
}

func TestTextClipGlyphMatchesTextClip(t *testing.T) {
	b := NewBuffer(6, 1)
	b.TextClipGlyph(Rect{X: 0, Y: 0, W: 6, H: 1}, 0, 0, "你", 2, Style{}, "link")
	if got := b.Line(0); got != "你     " {
		t.Fatalf("wide glyph line = %q", got)
	}
	if c, _ := b.CellAt(1, 0); !c.Cont {
		t.Fatal("expected continuation cell")
	}
	if got := b.LinkAt(0, 0); got != "link" {
		t.Fatalf("link = %q", got)
	}
}

func TestTextClipGlyphTruncatesAtClip(t *testing.T) {
	b := NewBuffer(3, 1)
	b.TextClipGlyph(Rect{X: 0, Y: 0, W: 3, H: 1}, 0, 0, "你", 2, Style{}, "")
	b.TextClipGlyph(Rect{X: 0, Y: 0, W: 3, H: 1}, 2, 0, "好", 2, Style{}, "")
	if got := b.Line(0); got != "你  " {
		t.Fatalf("truncated wide glyph line = %q", got)
	}
}

func TestTextClipGlyphAdvancesWhenLeftClipped(t *testing.T) {
	b := NewBuffer(8, 1)
	// The clip starts at x=2; both glyphs begin before it and must advance the
	// pen instead of stalling at x=0.
	end := b.TextClipGlyph(Rect{X: 2, Y: 0, W: 6, H: 1}, 0, 0, "a", 1, Style{}, "")
	end = b.TextClipGlyph(Rect{X: 2, Y: 0, W: 6, H: 1}, end, 0, "b", 1, Style{}, "")
	end = b.TextClipGlyph(Rect{X: 2, Y: 0, W: 6, H: 1}, end, 0, "c", 1, Style{}, "")
	if end != 3 {
		t.Fatalf("pen = %d, want 3", end)
	}
	if got := b.Line(0); got != "  c     " {
		t.Fatalf("line = %q", got)
	}
}
