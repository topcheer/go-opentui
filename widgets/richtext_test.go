package widgets

import (
	"strings"
	"testing"

	"github.com/topcheer/go-opentui/core"
	"github.com/topcheer/go-opentui/textutil"
)

func TestRichTextSpansWrapAndHeightMatchesDraw(t *testing.T) {
	base := core.Style{Fg: core.Palette(252)}
	muted := core.Style{Fg: core.Palette(245)}
	accent := core.Style{Fg: core.Palette(214), Bold: true}
	rt := NewRichText("rich", RichTextOptions{
		Style: base,
		Spans: []Span{
			{Text: "Status ", Style: muted},
			{Text: "running", Style: accent},
			{Text: "\n第二行 with CJK 文字 and a long tail that must wrap somewhere"},
		},
		Wrap: textutil.WrapWord,
	})
	const width = 20
	h := rt.HeightFor(width)
	lines := rt.lines(width)
	if h != len(lines) {
		t.Fatalf("HeightFor %d != lines %d", h, len(lines))
	}
	for _, l := range lines {
		if glyphsWidth(l.Glyphs) > width {
			t.Fatalf("line exceeds width %d: %q", width, codeLineText(l))
		}
	}
	if got := codeLineText(lines[0]); got != "Status running" {
		t.Fatalf("first line %q", got)
	}
	if len(lines) < 3 {
		t.Fatalf("expected the CJK paragraph to wrap, lines %d", len(lines))
	}
	// Span styles survive layout: the label is muted, the value bold + accent,
	// the zero-styled span inherits the base style.
	if g := lines[0].Glyphs[0]; g.Style.Fg != muted.Fg || g.Style.Bold {
		t.Fatalf("label glyph style %+v", g.Style)
	}
	var valueGlyph *richGlyph
	for i := range lines[0].Glyphs {
		if lines[0].Glyphs[i].Text == "r" && lines[0].Glyphs[i].Style.Bold {
			valueGlyph = &lines[0].Glyphs[i]
			break
		}
	}
	if valueGlyph == nil || valueGlyph.Style.Fg != accent.Fg {
		t.Fatalf("value glyph not styled: %+v", valueGlyph)
	}
	if g := lines[1].Glyphs[0]; g.Text != "第" || g.W != 2 || g.Style.Fg != base.Fg {
		t.Fatalf("CJK glyph %+v", g)
	}
	buf, rendered := renderNodeLines(rt.Node, width, h+1)
	if len(rendered) < h {
		t.Fatalf("rendered lines %d < %d", len(rendered), h)
	}
	if !strings.HasPrefix(rendered[0], "Status running") {
		t.Fatalf("rendered %q", rendered[0])
	}
	if c := buf.Cells[0*20+0].Style; c.Fg != muted.Fg {
		t.Fatalf("drawn label style %+v", c)
	}
}

func TestRichTextNewlinesTruncateAndCache(t *testing.T) {
	rt := NewRichText("rich", RichTextOptions{Spans: []Span{{Text: "a\n\nb"}}, Wrap: textutil.NoWrap})
	if h := rt.HeightFor(10); h != 3 {
		t.Fatalf("height %d, want 3 (a, blank, b)", h)
	}
	if got := codeLineText(rt.lines(10)[1]); got != "" {
		t.Fatalf("blank line %q", got)
	}
	trunc := NewRichText("trunc", RichTextOptions{Spans: []Span{{Text: "abcdefghijklmnop"}}, Wrap: textutil.NoWrap, Truncate: true})
	if got := codeLineText(trunc.lines(6)[0]); got != "abcde\u2026" {
		t.Fatalf("truncated line %q", got)
	}
	// NoWrap without Truncate keeps the full line (the draw clips it).
	if got := codeLineText(rt.lines(10)[2]); got != "b" {
		t.Fatalf("line %q", got)
	}
	rt.SetSpans([]Span{{Text: "only"}})
	if h := rt.HeightFor(10); h != 1 {
		t.Fatalf("height after SetSpans %d", h)
	}
	rt.SetWrap(textutil.WrapWord)
	if rt.Wrap != textutil.WrapWord {
		t.Fatal("SetWrap")
	}
}

func TestRichTextLinkAt(t *testing.T) {
	rt := NewRichText("rich", RichTextOptions{
		Spans: []Span{{Text: "see "}, {Text: "docs", Link: "https://example.test"}, {Text: " here"}},
		Wrap:  textutil.NoWrap,
	})
	h := rt.HeightFor(20)
	renderNodeLines(rt.Node, 20, h)
	if got := rt.LinkAt(5, 0); got != "https://example.test" {
		t.Fatalf("LinkAt over link = %q", got)
	}
	if got := rt.LinkAt(1, 0); got != "" {
		t.Fatalf("LinkAt over plain text = %q", got)
	}
}
