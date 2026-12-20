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

func TestCodeBlockJSONKeysAndLineNumberStart(t *testing.T) {
	kw := core.Style{Fg: core.Palette(203)}
	str := core.Style{Fg: core.Palette(71)}
	num := core.Style{Fg: core.Palette(214)}
	cb := NewCodeBlock("json", CodeBlockOptions{
		Language:        "json",
		HideLabel:       true,
		Code:            "{\n  \"name\": \"x\",\n  \"count\": 12,\n  \"ok\": true,\n  \"url\": \"https://example.test/a\",\n  \"list\": [\"a\", \"b\"]\n}",
		Style:           core.Style{Fg: core.Palette(252)},
		KeywordStyle:    kw,
		StringStyle:     str,
		NumberStyle:     num,
		LineNumbers:     true,
		LineNumberStart: 3320,
	})
	const width = 60
	lines := cb.lines(width)
	if len(lines) != 7 {
		t.Fatalf("lines %d, want 7 (no wrap at %d cols)", len(lines), width)
	}
	// Gutter starts at 3320 and is as wide as the last number.
	if got := codeLineText(lines[0]); got != "3320 {" {
		t.Fatalf("first code line %q", got)
	}
	if got := codeLineText(lines[1]); got != "3321   \"name\": \"x\"," {
		t.Fatalf("second code line %q", got)
	}
	if got := codeLineText(lines[5]); got != "3325   \"list\": [\"a\", \"b\"]" {
		t.Fatalf("list line %q", got)
	}
	if got := codeLineText(lines[6]); got != "3326 }" {
		t.Fatalf("last code line %q", got)
	}
	// glyphs: "3320 " (5) + two indent spaces, then the key.
	key := lines[1].Glyphs[7]
	if key.Text != "\"" || key.Style.Fg != kw.Fg {
		t.Fatalf("object key not keyword-styled: %+v", key)
	}
	// The value string after the colon is a plain string.
	value := lines[1].Glyphs[15]
	if value.Text != "\"" || value.Style.Fg != str.Fg {
		t.Fatalf("string value style %+v", value)
	}
	// true is a keyword, 12 a number, and a URL value stays a string (the
	// "//" inside it is not a comment).
	var sawTrue, sawNumber, sawURL bool
	for _, l := range lines {
		for _, g := range l.Glyphs {
			if g.Text == "t" && g.Style.Fg == kw.Fg && codeLineText(l) == "3323   \"ok\": true," {
				sawTrue = true
			}
			if g.Text == "1" && g.Style.Fg == num.Fg && codeLineText(l) == "3322   \"count\": 12," {
				sawNumber = true
			}
		}
		if codeLineText(l) == "3324   \"url\": \"https://example.test/a\"," {
			sawURL = true
		}
	}
	if !sawTrue || !sawNumber || !sawURL {
		t.Fatalf("json highlighting: true=%v number=%v url=%v", sawTrue, sawNumber, sawURL)
	}
	// Default start is still 1.
	def := NewCodeBlock("d", CodeBlockOptions{Language: "go", HideLabel: true, Code: "a\nb", LineNumbers: true})
	if got := codeLineText(def.lines(20)[1]); got != "2 b" {
		t.Fatalf("default start %q", got)
	}
}
