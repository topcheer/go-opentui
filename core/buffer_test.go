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
