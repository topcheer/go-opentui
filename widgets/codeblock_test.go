package widgets

import (
	"strings"
	"testing"

	"github.com/topcheer/go-opentui/core"
)

func codeLineText(l richLine) string {
	var b strings.Builder
	for _, g := range l.Glyphs {
		b.WriteString(g.Text)
	}
	return b.String()
}

func TestCodeBlockLabelLineNumbersAndWrapping(t *testing.T) {
	cb := NewCodeBlock("code", CodeBlockOptions{
		Language:    "python",
		Code:        "def long_name():\n    return \"a very long string that must wrap\"",
		LineNumbers: true,
	})
	w := 24
	lines := cb.lines(w)
	if cb.HeightFor(w) != len(lines) {
		t.Fatalf("height mismatch")
	}
	if !strings.Contains(codeLineText(lines[0]), "python") {
		t.Fatalf("label missing: %q", codeLineText(lines[0]))
	}
	foundDef := false
	for _, l := range lines[1:] {
		if strings.Contains(codeLineText(l), "def") {
			foundDef = true
		}
		if glyphsWidth(l.Glyphs) > w {
			t.Fatalf("line wider than %d: %q", w, codeLineText(l))
		}
	}
	if !foundDef {
		t.Fatal("expected code line")
	}
	if len(lines) < 5 {
		t.Fatalf("expected wrapping to add lines, got %d", len(lines))
	}
}

func TestCodeBlockHighlightTokens(t *testing.T) {
	cb := NewCodeBlock("code", CodeBlockOptions{
		Language: "go",
		Code:     "// comment\nfunc x() { return \"str\" + 42 }",
	})
	lines := cb.lines(60)
	commentStyleOK := false
	stringStyleOK := false
	numberStyleOK := false
	keywordBold := false
	for _, l := range lines {
		for _, g := range l.Glyphs {
			switch g.Text {
			case "c":
				if g.Style.Dim && g.Style.Italic {
					commentStyleOK = true
				}
			}
			if g.Text == "f" && g.Style.Bold {
				keywordBold = true
			}
			if g.Text == "\"" || g.Text == "s" {
				if g.Style.Italic {
					stringStyleOK = true
				}
			}
			if g.Text == "4" && g.Style.Italic == false {
				numberStyleOK = true
			}
		}
	}
	if !commentStyleOK || !keywordBold || !stringStyleOK || !numberStyleOK {
		t.Fatalf("comment=%v keyword=%v string=%v number=%v", commentStyleOK, keywordBold, stringStyleOK, numberStyleOK)
	}
}

func TestCodeBlockTruncate(t *testing.T) {
	cb := NewCodeBlock("code", CodeBlockOptions{
		Code:             "0123456789abcdefghij",
		Truncate:         true,
		Padding:          core.Symmetric(0, 0),
		HideLabel:        true,
		DisableHighlight: true,
	})
	lines := cb.lines(10)
	if len(lines) != 1 {
		t.Fatalf("lines %d", len(lines))
	}
	if got := codeLineText(lines[0]); got != "012345678…" {
		t.Fatalf("got %q", got)
	}
}

func TestCodeBlockBackgroundAndMeasure(t *testing.T) {
	cb := NewCodeBlock("code", CodeBlockOptions{
		Language:   "sh",
		Code:       "echo hi\nls",
		Background: core.Palette(235),
	})
	bg := core.Style{Bg: core.Palette(235)}
	cb.Node.DrawFunc = func(n *core.Node, ctx *core.DrawContext) {
		for _, l := range cb.lines(n.Bounds.W) {
			for range l.Glyphs {
			}
			if l.Bg != core.Palette(235) {
				t.Fatalf("line bg %+v", l.Bg)
			}
		}
		_ = bg
		cb.draw(n, ctx)
	}
	buf := core.NewBuffer(20, cb.HeightFor(20))
	ctx := core.DrawContext{Buf: buf, Clip: core.Rect{X: 0, Y: 0, W: 20, H: buf.H}}
	cb.Node.SetBounds(core.Rect{X: 0, Y: 0, W: 20, H: buf.H})
	cb.Node.Draw(&ctx)
	cell, ok := buf.CellAt(19, 0)
	if !ok || cell.Style.Bg != core.Palette(235) {
		t.Fatalf("background not filled: %+v", cell)
	}
	maxW, h := cb.Node.MeasureFunc(cb.Node, 20)
	if maxW > 20 || h != cb.HeightFor(20) {
		t.Fatalf("measure %d,%d", maxW, h)
	}
}

func TestCodeBlockSetCode(t *testing.T) {
	cb := NewCodeBlock("code", CodeBlockOptions{Code: "a"})
	if cb.HeightFor(20) != 1 {
		t.Fatalf("height %d", cb.HeightFor(20))
	}
	cb.SetCode("a\nb\nc", "")
	if cb.HeightFor(20) != 3 {
		t.Fatalf("height %d", cb.HeightFor(20))
	}
}
