package widgets

import (
	"strings"
	"testing"

	"github.com/topcheer/go-opentui/core"
)

func TestDiffUnifiedColoringAndWrap(t *testing.T) {
	text := "diff --git a/a.txt b/a.txt\n" +
		"index 1111111..2222222 100644\n" +
		"--- a/a.txt\n" +
		"+++ b/a.txt\n" +
		"@@ -1,3 +1,3 @@\n" +
		" context\n" +
		"-old line\n" +
		"+new line\n" +
		"+added line with a much longer tail that needs wrapping at width\n"
	d := NewDiff("diff", DiffOptions{Text: text})
	lines := d.lines(80)
	if len(lines) != 9 {
		t.Fatalf("lines %d", len(lines))
	}
	texts := make([]string, len(lines))
	for i, l := range lines {
		texts[i] = codeLineText(l)
	}
	want := []string{
		"diff --git a/a.txt b/a.txt",
		"index 1111111..2222222 100644",
		"--- a/a.txt",
		"+++ b/a.txt",
		"@@ -1,3 +1,3 @@",
		" context",
		"-old line",
		"+new line",
		"+added line with a much longer tail that needs wrapping at width",
	}
	for i, w := range want {
		if texts[i] != w {
			t.Fatalf("line %d = %q want %q", i, texts[i], w)
		}
	}
	styles := []core.Style{
		diffLineStyle(d.options(), diffMeta),
		diffLineStyle(d.options(), diffMeta),
		diffLineStyle(d.options(), diffFile),
		diffLineStyle(d.options(), diffFile),
		diffLineStyle(d.options(), diffHunk),
		d.Style,
		diffLineStyle(d.options(), diffDel),
		diffLineStyle(d.options(), diffAdd),
		diffLineStyle(d.options(), diffAdd),
	}
	for i, l := range lines {
		if len(l.Glyphs) == 0 {
			continue
		}
		if l.Glyphs[0].Style != styles[i] {
			t.Fatalf("line %d style %+v want %+v", i, l.Glyphs[0].Style, styles[i])
		}
	}
	if !lines[4].Glyphs[0].Style.Bold || lines[4].Glyphs[0].Style.Fg != core.Palette(39) {
		t.Fatalf("hunk style %+v", lines[4].Glyphs[0].Style)
	}
	if lines[7].Glyphs[0].Style.Fg != core.Palette(42) {
		t.Fatalf("add style %+v", lines[7].Glyphs[0].Style)
	}

	if d.HeightFor(80) != 9 {
		t.Fatalf("height at 80 = %d", d.HeightFor(80))
	}
	if d.HeightFor(20) != 9 {
		t.Fatalf("non-wrapping height should stay 9, got %d", d.HeightFor(20))
	}
	// Wrapping adds visual lines for the long tail.
	d.Wrap = true
	d.Invalidate()
	wrapLines := d.lines(20)
	if len(wrapLines) <= 9 {
		t.Fatalf("expected wrapping to add lines, got %d", len(wrapLines))
	}
	if d.HeightFor(20) != len(wrapLines) {
		t.Fatalf("wrapped HeightFor %d want %d", d.HeightFor(20), len(wrapLines))
	}
	for _, l := range wrapLines {
		if glyphsWidth(l.Glyphs) > 20 {
			t.Fatalf("wrapped line exceeds width: %q", codeLineText(l))
		}
	}
	// Rendering uses the same layout.
	_, rendered := renderNodeLines(d.Node, 20, len(wrapLines))
	joined := strings.Join(rendered, "\n")
	if !strings.Contains(joined, "new line") {
		t.Fatalf("rendered diff missing addition:\n%s", joined)
	}
}

func TestDiffSetTextAndTruncate(t *testing.T) {
	d := NewDiff("diff", DiffOptions{Text: "-one\n+two\n"})
	if d.HeightFor(20) != 2 {
		t.Fatalf("initial height %d", d.HeightFor(20))
	}
	d.SetText("+only long line that is truncated\n")
	if d.Text == "" || d.HeightFor(12) != 1 {
		t.Fatalf("height after SetText %d", d.HeightFor(12))
	}
	lines := d.lines(12)
	if got := codeLineText(lines[0]); got != "+only long \u2026" {
		t.Fatalf("truncated line %q", got)
	}
	if d.HeightFor(12) != 1 {
		t.Fatalf("height %d", d.HeightFor(12))
	}
}

func TestDiffLineNumbersTrackHunks(t *testing.T) {
	text := "@@ -10,3 +20,3 @@\n context\n-old\n+new\n"
	d := NewDiff("diff", DiffOptions{Text: text, LineNumbers: true, LineNumberStyle: core.Style{Fg: core.Palette(245)}})
	lines := d.lines(80)
	if len(lines) != 4 {
		t.Fatalf("lines %d", len(lines))
	}
	want := []string{
		"          @@ -10,3 +20,3 @@",
		"  10   20  context",
		"  11      -old",
		"       21 +new",
	}
	for i, w := range want {
		if got := codeLineText(lines[i]); got != w {
			t.Fatalf("line %d = %q want %q", i, got, w)
		}
	}
	// Wrapped continuation lines keep the gutter aligned.
	d.Wrap = true
	d.Invalidate()
	wrapped := d.lines(20)
	if len(wrapped) < 4 {
		t.Fatalf("expected wrapping, got %d", len(wrapped))
	}
	for _, l := range wrapped[1:] {
		if got := codeLineText(l); got != "" && got[0] != ' ' {
			t.Fatalf("wrapped line lost gutter: %q", got)
		}
	}
}
