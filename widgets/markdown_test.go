package widgets

import (
	"strings"
	"testing"

	"github.com/topcheer/go-opentui/core"
	"github.com/topcheer/go-opentui/layout"
	"github.com/topcheer/go-opentui/textutil"
)

func renderNodeLines(n *core.Node, w, h int) (*core.Buffer, []string) {
	buf := core.NewBuffer(w, h)
	ctx := core.DrawContext{Buf: buf, Clip: core.Rect{X: 0, Y: 0, W: w, H: h}}
	layout.Place(n, core.Rect{X: 0, Y: 0, W: w, H: h})
	n.Draw(&ctx)
	return buf, buf.Lines()
}

func TestMarkdownBlockParser(t *testing.T) {
	src := "# Title\n\nHello world\nsecond line\n\n- one\n- two\n  continued\n\n1. first\n2. second\n\n> quoted text\n> more\n\n```go\nfmt.Println(\"hi\")\n```\n\n---\n"
	blocks := parseMarkdown(src)
	kinds := make([]mdBlockKind, len(blocks))
	for i, b := range blocks {
		kinds[i] = b.kind
	}
	want := []mdBlockKind{mdHeading, mdParagraph, mdList, mdList, mdQuote, mdCode, mdRule}
	if len(kinds) != len(want) {
		t.Fatalf("blocks %v", kinds)
	}
	for i := range want {
		if kinds[i] != want[i] {
			t.Fatalf("block %d kind %v want %v", i, kinds[i], want[i])
		}
	}
	if blocks[0].level != 1 || blocks[0].text != "Title" {
		t.Fatalf("heading %+v", blocks[0])
	}
	if blocks[1].text != "Hello world second line" {
		t.Fatalf("paragraph %q", blocks[1].text)
	}
	if len(blocks[2].items) != 2 || blocks[2].items[0].marker != "• " || !strings.Contains(blocks[2].items[1].text, "continued") {
		t.Fatalf("bullet list %+v", blocks[2].items)
	}
	if len(blocks[3].items) != 2 || blocks[3].items[1].marker != "2. " {
		t.Fatalf("ordered list %+v", blocks[3].items)
	}
	if blocks[4].text != "quoted text more" {
		t.Fatalf("quote %q", blocks[4].text)
	}
	if blocks[5].lang != "go" || blocks[5].code != "fmt.Println(\"hi\")" {
		t.Fatalf("code %+v", blocks[5])
	}
}

func TestMarkdownInlineSpans(t *testing.T) {
	opts := MarkdownOptions{}
	st := newMdStyles(opts)
	spans := parseInline("**bold** and *italic* and `code` and [docs](https://example.dev)", core.Style{}, &st, "")
	joined := ""
	var bold, italic, code, link bool
	for _, sp := range spans {
		joined += sp.text
		if sp.text == "bold" && sp.style.Bold {
			bold = true
		}
		if sp.text == "italic" && sp.style.Italic {
			italic = true
		}
		if sp.text == "code" && sp.style.Reverse {
			code = true
		}
		if sp.text == "docs" && sp.link == "https://example.dev" && sp.style.Underline {
			link = true
		}
	}
	if joined != "bold and italic and code and docs" {
		t.Fatalf("joined %q", joined)
	}
	if !bold || !italic || !code || !link {
		t.Fatalf("styles bold=%v italic=%v code=%v link=%v", bold, italic, code, link)
	}
}

func TestMarkdownAutolinkAndEscapes(t *testing.T) {
	st := newMdStyles(MarkdownOptions{})
	spans := parseInline("see <https://a.dev/x> and https://b.dev/y. \\*not italic\\*", core.Style{}, &st, "")
	var links []string
	joined := ""
	for _, sp := range spans {
		joined += sp.text
		if sp.link != "" {
			links = append(links, sp.link)
		}
	}
	if len(links) != 2 || links[0] != "https://a.dev/x" || links[1] != "https://b.dev/y" {
		t.Fatalf("links %v", links)
	}
	if !strings.Contains(joined, "*not italic*") {
		t.Fatalf("joined %q", joined)
	}
	if strings.Contains(joined, "**") {
		t.Fatalf("unexpected markers %q", joined)
	}
}

func TestMarkdownRenderAndHeightMatches(t *testing.T) {
	src := "# Heading\n\nA paragraph with **bold**, *italic*, `code` and a [link](https://example.dev).\n\n- first item that wraps onto a second line when narrow\n- second item\n\n1. one\n2. two\n\n> quoted line\n> quoted continuation\n\n```go\nfunc main() {\n\tprintln(\"hi\")\n}\n```\n\n---\n\nEnd with 中文换行测试文本 for CJK widths.\n"
	w := 28
	md := NewMarkdown("md", MarkdownOptions{Text: src, Wrap: textutil.WrapWord})
	h := md.HeightFor(w)
	if h < 10 {
		t.Fatalf("height %d", h)
	}
	if got := MarkdownHeight(src, w, MarkdownOptions{Wrap: textutil.WrapWord}); got != h {
		t.Fatalf("MarkdownHeight %d != HeightFor %d", got, h)
	}
	_, lines := renderNodeLines(md.Node, w, h)
	nonEmpty := 0
	for _, l := range lines {
		if strings.TrimSpace(l) != "" {
			nonEmpty++
		}
	}
	if nonEmpty == 0 {
		t.Fatal("expected rendered content")
	}
	for _, l := range md.layout(w) {
		if glyphsWidth(l.Glyphs) > w {
			t.Fatalf("layout line too wide at %d: %q", w, codeLineText(l))
		}
	}
	text := strings.Join(lines, "\n")
	collapsed := strings.ReplaceAll(text, " ", "")
	for _, want := range []string{"Heading", "bold", "italic", "code", "link", "firstitem", "one", "quoted", "func", "中文"} {
		if !strings.Contains(collapsed, want) {
			t.Fatalf("missing %q in output:\n%s", want, text)
		}
	}
	// Narrower widths need at least as much height.
	narrowH := md.HeightFor(12)
	if narrowH < h {
		t.Fatalf("narrow height %d < wide %d", narrowH, h)
	}
}

func TestMarkdownCJKWrapping(t *testing.T) {
	src := "这是一段用于测试中文宽度的长文本它在窄宽度下应该被正确换行"
	md := NewMarkdown("md", MarkdownOptions{Text: src, Wrap: textutil.WrapWord})
	w := 10
	h := md.HeightFor(w)
	if h < 2 {
		t.Fatalf("expected wrapped lines, height %d", h)
	}
	_, lines := renderNodeLines(md.Node, w, h)
	if len(lines) != h {
		t.Fatalf("rendered lines %d != height %d", len(lines), h)
	}
	var joined strings.Builder
	for _, l := range md.layout(w) {
		if glyphsWidth(l.Glyphs) > w {
			t.Fatalf("line exceeds width %d: %q", w, codeLineText(l))
		}
		for _, g := range l.Glyphs {
			joined.WriteString(g.Text)
		}
	}
	if joined.String() != src {
		t.Fatalf("joined %q", joined.String())
	}
}

func TestMarkdownMeasureInLayout(t *testing.T) {
	md := NewMarkdown("md", MarkdownOptions{Text: "# Title\n\n" + strings.Repeat("word ", 40), Wrap: textutil.WrapWord})
	width := 30
	h := md.HeightFor(width)
	root := core.NewNode("root")
	root.Style.Width = core.Px(width)
	root.AddChild(md.Node)
	layout.Compute(root, width, 100)
	if md.Node.Bounds.H != h {
		t.Fatalf("layout height %d want %d", md.Node.Bounds.H, h)
	}
	if md.Node.Bounds.W != width {
		t.Fatalf("layout width %d", md.Node.Bounds.W)
	}
}

func TestMarkdownLinkClickAndBufferLinks(t *testing.T) {
	clicked := ""
	md := NewMarkdown("md", MarkdownOptions{
		Text:   "Open [the docs](https://example.dev) now",
		Wrap:   textutil.WrapWord,
		OnLink: func(u string) { clicked = u },
	})
	w := 40
	h := md.HeightFor(w)
	buf, _ := renderNodeLines(md.Node, w, h)
	if link := buf.LinkAt(7, 0); link != "https://example.dev" {
		t.Fatalf("buffer link at 7,0 = %q", link)
	}
	if links := buf.Links(); len(links) != 1 || links[0] != "https://example.dev" {
		t.Fatalf("links %v", links)
	}
	ev := &core.Event{Type: core.EventMouse, Mouse: core.MouseEvent{Action: core.MouseClick, X: 7, Y: 0}}
	if !md.Node.EventFunc(md.Node, ev) {
		t.Fatal("link click not consumed")
	}
	if clicked != "https://example.dev" {
		t.Fatalf("clicked %q", clicked)
	}
	ev2 := &core.Event{Type: core.EventMouse, Mouse: core.MouseEvent{Action: core.MouseClick, X: 1, Y: 0}}
	if md.Node.EventFunc(md.Node, ev2) {
		t.Fatal("non-link click should bubble")
	}
}

func TestMarkdownWrapModes(t *testing.T) {
	text := "alpha beta gamma delta epsilon zeta"
	for _, tc := range []struct {
		name       string
		mode       textutil.Mode
		minHeight  int
		exactLines int
	}{
		{name: "no wrap", mode: textutil.NoWrap, exactLines: 1},
		{name: "char wrap", mode: textutil.WrapChar, minHeight: 2},
		{name: "word wrap", mode: textutil.WrapWord, minHeight: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			md := NewMarkdown("md", MarkdownOptions{Text: text, Wrap: tc.mode})
			lines := md.layout(10)
			if tc.exactLines > 0 && len(lines) != tc.exactLines {
				t.Fatalf("lines = %d, want %d", len(lines), tc.exactLines)
			}
			if tc.minHeight > 0 && len(lines) < tc.minHeight {
				t.Fatalf("lines = %d, want at least %d", len(lines), tc.minHeight)
			}
			for _, line := range lines {
				if tc.mode != textutil.NoWrap && glyphsWidth(line.Glyphs) > 10 {
					t.Fatalf("line width %d exceeds 10", glyphsWidth(line.Glyphs))
				}
			}
		})
	}
}

func TestMarkdownCodeBackgroundDoesNotLeak(t *testing.T) {
	md := NewMarkdown("md", MarkdownOptions{
		Text: "```go\nfunc main() {}\n```\n\nafter",
		Code: CodeBlockOptions{Background: core.Palette(235)},
		Wrap: textutil.WrapWord,
	})
	w := 24
	h := md.HeightFor(w)
	buf, lines := renderNodeLines(md.Node, w, h)
	found := false
	for y, line := range lines {
		if !strings.Contains(line, "after") {
			continue
		}
		found = true
		for x := 0; x < w; x++ {
			cell, ok := buf.CellAt(x, y)
			if !ok {
				t.Fatalf("missing cell at %d,%d", x, y)
			}
			if !cell.Style.Bg.IsDefault() {
				t.Fatalf("paragraph cell (%d,%d) inherited code background %+v", x, y, cell.Style.Bg)
			}
		}
	}
	if !found {
		t.Fatalf("paragraph after code block not rendered:\n%s", strings.Join(lines, "\n"))
	}
}

func TestMarkdownCodeFenceHighlightAndBackground(t *testing.T) {
	md := NewMarkdown("md", MarkdownOptions{
		Text: "```go\nfunc main() {\n\treturn\n}\n```",
		Code: CodeBlockOptions{Background: core.Palette(235)},
	})
	w := 24
	lines := md.layout(w)
	labelFound := false
	kwBold := false
	for _, l := range lines {
		text := ""
		for _, g := range l.Glyphs {
			text += g.Text
		}
		if strings.Contains(text, "go") {
			labelFound = true
		}
		if strings.Contains(text, "func") {
			for _, g := range l.Glyphs {
				if g.Text == "f" && g.Style.Bold {
					kwBold = true
				}
			}
		}
		if l.Bg != core.Palette(235) {
			t.Fatalf("code line background %+v", l.Bg)
		}
	}
	if !labelFound || !kwBold {
		t.Fatalf("label=%v keywordBold=%v", labelFound, kwBold)
	}
}

func TestMarkdownListHangingIndent(t *testing.T) {
	md := NewMarkdown("md", MarkdownOptions{Text: "- alpha beta gamma delta epsilon", Wrap: textutil.WrapWord})
	w := 12
	h := md.HeightFor(w)
	_, lines := renderNodeLines(md.Node, w, h)
	if h < 2 {
		t.Fatalf("expected wrapped list item, height %d", h)
	}
	if !strings.HasPrefix(lines[0], "• ") {
		t.Fatalf("first line %q", lines[0])
	}
	if !strings.HasPrefix(lines[1], "  ") || strings.HasPrefix(lines[1], "•") {
		t.Fatalf("continuation line %q", lines[1])
	}
}

func TestMarkdownSetTextInvalidates(t *testing.T) {
	md := NewMarkdown("md", MarkdownOptions{Text: "one"})
	if md.HeightFor(20) != 1 {
		t.Fatalf("height %d", md.HeightFor(20))
	}
	md.SetText("# two\n\nthree")
	if md.HeightFor(20) != 3 {
		t.Fatalf("height after set %d", md.HeightFor(20))
	}
}

func TestMarkdownEmpty(t *testing.T) {
	md := NewMarkdown("md", MarkdownOptions{})
	if md.HeightFor(20) != 0 {
		t.Fatalf("height %d", md.HeightFor(20))
	}
	if MarkdownHeight("   ", 20, MarkdownOptions{}) != 0 {
		t.Fatal("expected zero height for blank markdown")
	}
}

func TestMarkdownMeasureReusesLayoutCache(t *testing.T) {
	m := NewMarkdown("cached-measure", MarkdownOptions{
		Text: "# Heading\n\nSome **bold** text and a [link](https://example.com).\n\n```go\nfmt.Println(\"hi\")\n```\n",
		Wrap: textutil.WrapWord,
	})
	if _, h := m.measure(m.Node, 80); h == 0 {
		t.Fatal("measured zero height")
	}
	allocs := testing.AllocsPerRun(50, func() {
		if _, h := m.measure(m.Node, 80); h == 0 {
			t.Fatal("cached measure returned zero height")
		}
	})
	if allocs > 0 {
		t.Fatalf("cached Markdown.measure allocated %v times per call", allocs)
	}
}
