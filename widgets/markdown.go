package widgets

import (
	"strings"

	"github.com/topcheer/go-opentui/core"
	"github.com/topcheer/go-opentui/textutil"
)

// MarkdownOptions configures a Markdown widget. Style is the base text style;
// the other style fields override derived defaults (headings bold, links
// underlined, inline code reversed).
type MarkdownOptions struct {
	Text            string
	Style           core.Style
	HeadingStyle    core.Style
	InlineCodeStyle core.Style
	LinkStyle       core.Style
	QuoteStyle      core.Style
	RuleStyle       core.Style
	BulletStyle     core.Style
	Code            CodeBlockOptions
	Wrap            textutil.Mode
	OnLink          func(url string)
}

type Markdown struct {
	Node *core.Node

	Text            string
	Style           core.Style
	HeadingStyle    core.Style
	InlineCodeStyle core.Style
	LinkStyle       core.Style
	QuoteStyle      core.Style
	RuleStyle       core.Style
	BulletStyle     core.Style
	Code            CodeBlockOptions
	Wrap            textutil.Mode
	OnLink          func(string)

	blocks    []mdBlock
	parsed    bool
	cache     []richLine
	cacheW    int
	cacheText string
	cacheOK   bool
}

func NewMarkdown(id string, opts MarkdownOptions) *Markdown {
	m := &Markdown{
		Node:            core.NewNode(id),
		Text:            opts.Text,
		Style:           opts.Style,
		HeadingStyle:    opts.HeadingStyle,
		InlineCodeStyle: opts.InlineCodeStyle,
		LinkStyle:       opts.LinkStyle,
		QuoteStyle:      opts.QuoteStyle,
		RuleStyle:       opts.RuleStyle,
		BulletStyle:     opts.BulletStyle,
		Code:            opts.Code,
		Wrap:            opts.Wrap,
		OnLink:          opts.OnLink,
	}
	m.Node.MeasureFunc = m.measure
	m.Node.DrawFunc = m.draw
	m.Node.EventFunc = m.event
	return m
}

func (m *Markdown) SetText(s string) {
	if m.Text == s {
		return
	}
	m.Text = s
	m.blocks = nil
	m.parsed = false
	m.Invalidate()
}

// Invalidate drops cached layout after direct field changes (styles, Code
// options, Wrap). SetText calls it automatically.
func (m *Markdown) Invalidate() {
	m.cache = nil
	m.cacheOK = false
	m.Node.MarkDirty()
}

func (m *Markdown) options() MarkdownOptions {
	return MarkdownOptions{
		Text:            m.Text,
		Style:           m.Style,
		HeadingStyle:    m.HeadingStyle,
		InlineCodeStyle: m.InlineCodeStyle,
		LinkStyle:       m.LinkStyle,
		QuoteStyle:      m.QuoteStyle,
		RuleStyle:       m.RuleStyle,
		BulletStyle:     m.BulletStyle,
		Code:            m.Code,
		Wrap:            m.Wrap,
		OnLink:          m.OnLink,
	}
}

func (m *Markdown) parsedBlocks() []mdBlock {
	if !m.parsed {
		m.blocks = parseMarkdown(m.Text)
		m.parsed = true
	}
	return m.blocks
}

// HeightFor returns the number of visual lines rendered at width. It shares
// the exact layout used by Measure and Draw, so it can be used from
// VirtualList.HeightFor without building nodes.
func (m *Markdown) HeightFor(width int) int {
	return len(m.layout(width))
}

// MarkdownHeight returns the rendered height of text at width for the given
// options. It is a pure measurement helper for VirtualList.HeightFor.
func MarkdownHeight(text string, width int, opts MarkdownOptions) int {
	if strings.TrimSpace(text) == "" {
		return 0
	}
	opts.Text = text
	return len(layoutMarkdown(opts, parseMarkdown(text), max(1, width)))
}

func (m *Markdown) layout(width int) []richLine {
	if width < 1 {
		width = 1
	}
	if m.cacheOK && m.cacheW == width && m.cacheText == m.Text {
		return m.cache
	}
	lines := layoutMarkdown(m.options(), m.parsedBlocks(), width)
	m.cache = lines
	m.cacheW = width
	m.cacheText = m.Text
	m.cacheOK = true
	return lines
}

func (m *Markdown) measure(n *core.Node, availW int) (int, int) {
	// Use the cached layout. Calling layoutMarkdown directly here forced a full
	// parse + glyph allocation on every layout pass (including every scroll
	// frame), even though draw() would reuse the cached lines.
	width := availW
	if width <= 0 {
		width = 4096
	}
	lines := m.layout(width)
	maxW := 0
	for _, l := range lines {
		maxW = max(maxW, glyphsWidth(l.Glyphs))
	}
	if availW > 0 && maxW > availW {
		maxW = availW
	}
	return maxW, len(lines)
}

func (m *Markdown) draw(n *core.Node, ctx *core.DrawContext) {
	if n.Bounds.W <= 0 || n.Bounds.H <= 0 {
		return
	}
	drawRichLines(m.layout(n.Bounds.W), n.Bounds, ctx)
}

func (m *Markdown) event(n *core.Node, ev *core.Event) bool {
	if ev.Type != core.EventMouse || ev.Mouse.Action != core.MouseClick {
		return false
	}
	link := m.LinkAt(ev.Mouse.X, ev.Mouse.Y)
	if link == "" {
		return false
	}
	if m.OnLink != nil {
		m.OnLink(link)
	}
	return true
}

// LinkAt returns the link URL stored on the cell at (x, y), or "".
func (m *Markdown) LinkAt(x, y int) string {
	if m.Node == nil {
		return ""
	}
	return richLinkAt(m.layout(max(1, m.Node.Bounds.W)), m.Node.Bounds, x, y)
}

// --- layout ---

type mdStyles struct {
	base       core.Style
	heading    core.Style
	quote      core.Style
	rule       core.Style
	bullet     core.Style
	customCode bool
	ovCode     core.Style
	customLink bool
	ovLink     core.Style
	code       CodeBlockOptions
	wrapMode   textutil.Mode
}

func newMdStyles(opts MarkdownOptions) mdStyles {
	s := mdStyles{
		base:       opts.Style,
		customCode: styleSet(opts.InlineCodeStyle),
		ovCode:     opts.InlineCodeStyle,
		customLink: styleSet(opts.LinkStyle),
		ovLink:     opts.LinkStyle,
		code:       opts.Code,
		wrapMode:   opts.Wrap,
	}
	if styleSet(opts.HeadingStyle) {
		s.heading = applyStyle(s.base, opts.HeadingStyle)
	} else {
		s.heading = s.base
	}
	s.heading.Bold = true
	if styleSet(opts.QuoteStyle) {
		s.quote = applyStyle(s.base, opts.QuoteStyle)
	} else {
		s.quote = s.base
		s.quote.Italic = true
	}
	if styleSet(opts.RuleStyle) {
		s.rule = applyStyle(s.base, opts.RuleStyle)
	} else {
		s.rule = s.base
		s.rule.Dim = true
	}
	if styleSet(opts.BulletStyle) {
		s.bullet = applyStyle(s.base, opts.BulletStyle)
	} else {
		s.bullet = s.base
		s.bullet.Bold = true
	}
	return s
}

func (s mdStyles) bold(base core.Style) core.Style {
	out := base
	out.Bold = true
	return out
}

func (s mdStyles) italic(base core.Style) core.Style {
	out := base
	out.Italic = true
	return out
}

func (s mdStyles) boldItalic(base core.Style) core.Style {
	out := base
	out.Bold = true
	out.Italic = true
	return out
}

func (s mdStyles) codeSpan(base core.Style) core.Style {
	out := base
	if s.customCode {
		out = applyStyle(base, s.ovCode)
	} else {
		out.Reverse = true
	}
	return out
}

func (s mdStyles) link(base core.Style) core.Style {
	out := base
	if s.customLink {
		out = applyStyle(base, s.ovLink)
	}
	out.Underline = true
	return out
}

func layoutMarkdown(opts MarkdownOptions, blocks []mdBlock, width int) []richLine {
	if len(blocks) == 0 {
		return nil
	}
	if width < 1 {
		width = 1
	}
	st := newMdStyles(opts)
	var lines []richLine
	for bi, b := range blocks {
		if bi > 0 && len(lines) > 0 {
			lines = append(lines, richLine{})
		}
		switch b.kind {
		case mdParagraph:
			lines = append(lines, wrapInlineLines(b.text, st.base, st, width)...)
		case mdHeading:
			lines = append(lines, wrapInlineLines(b.text, st.heading, st, width)...)
		case mdList:
			for _, it := range b.items {
				indent := leadingSpaces(max(0, it.level) * 2)
				marker := glyphsFromText(it.marker, st.bullet, "")
				first := make([]richGlyph, 0, len(indent)+len(marker))
				first = append(first, indent...)
				first = append(first, marker...)
				rest := make([]richGlyph, 0, len(indent)+glyphsWidth(marker))
				rest = append(rest, indent...)
				rest = append(rest, leadingSpaces(glyphsWidth(marker))...)
				content := inlineGlyphs(it.text, st.base, st)
				lines = append(lines, wrapGlyphsWithPrefix(first, rest, content, width, st.wrapMode)...)
			}
		case mdQuote:
			var prefix []richGlyph
			for lv := 0; lv < max(1, b.level); lv++ {
				prefix = append(prefix, glyphsFromText("│ ", st.quote, "")...)
			}
			first := true
			for _, para := range strings.Split(b.text, "\n") {
				if strings.TrimSpace(para) == "" {
					continue
				}
				if !first && len(lines) > 0 {
					lines = append(lines, richLine{})
				}
				first = false
				content := inlineGlyphs(para, st.quote, st)
				lines = append(lines, wrapGlyphsWithPrefix(prefix, prefix, content, width, st.wrapMode)...)
			}
			if first {
				lines = append(lines, richLine{Glyphs: append([]richGlyph{}, prefix...)})
			}
		case mdCode:
			codeOpts := st.code
			if !styleSet(codeOpts.Style) {
				codeOpts.Style = st.base
			}
			if codeOpts.Padding == (core.Insets{}) {
				codeOpts.Padding = core.Symmetric(0, 1)
			}
			codeOpts.Code = b.code
			codeOpts.Language = b.lang
			lines = append(lines, layoutCodeBlock(codeOpts, width)...)
		case mdRule:
			rule := glyphsFromText(strings.Repeat("─", max(1, width)), st.rule, "")
			lines = append(lines, richLine{Glyphs: rule})
		}
	}
	return lines
}

func wrapInlineLines(text string, base core.Style, st mdStyles, width int) []richLine {
	gs := inlineGlyphs(text, base, st)
	chunks := wrapRichGlyphs(gs, width, st.wrapMode)
	lines := make([]richLine, len(chunks))
	for i, c := range chunks {
		lines[i] = richLine{Glyphs: c}
	}
	return lines
}

func inlineGlyphs(text string, base core.Style, st mdStyles) []richGlyph {
	text = strings.ReplaceAll(text, "\t", "    ")
	text = strings.ReplaceAll(text, "\n", " ")
	spans := parseInline(text, base, &st, "")
	var out []richGlyph
	for _, sp := range spans {
		out = append(out, glyphsFromText(sp.text, sp.style, sp.link)...)
	}
	return out
}
