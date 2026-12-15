package widgets

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/topcheer/go-opentui/core"
)

// DiffOptions configures a unified-diff viewer. Zero-valued style fields fall
// back to sensible derivations of Style: additions green, deletions red, hunk
// headers accent bold, file headers bold, metadata dim.
type DiffOptions struct {
	Text            string
	Style           core.Style
	AddStyle        core.Style
	DelStyle        core.Style
	HunkStyle       core.Style
	FileStyle       core.Style
	MetaStyle       core.Style
	LineNumberStyle core.Style
	Wrap            bool
	// LineNumbers prepends an aligned old/new line-number gutter. Unified
	// diff hunks carry both numbers; file metadata rows get a blank gutter.
	LineNumbers bool
	Padding     core.Insets
}

// Diff renders unified diff text with per-line coloring and hunk headers. It
// exposes HeightFor so it can be used inside VirtualList rows.
type Diff struct {
	Node *core.Node

	Text            string
	Style           core.Style
	AddStyle        core.Style
	DelStyle        core.Style
	HunkStyle       core.Style
	FileStyle       core.Style
	MetaStyle       core.Style
	Wrap            bool
	Padding         core.Insets
	LineNumberStyle core.Style
	LineNumbers     bool

	cacheW    int
	cacheText string
	cacheOK   bool
	cache     []richLine
}

func NewDiff(id string, opts DiffOptions) *Diff {
	d := &Diff{
		Node:            core.NewNode(id),
		Text:            opts.Text,
		Style:           opts.Style,
		AddStyle:        opts.AddStyle,
		DelStyle:        opts.DelStyle,
		HunkStyle:       opts.HunkStyle,
		FileStyle:       opts.FileStyle,
		MetaStyle:       opts.MetaStyle,
		Wrap:            opts.Wrap,
		Padding:         opts.Padding,
		LineNumberStyle: opts.LineNumberStyle,
		LineNumbers:     opts.LineNumbers,
	}
	d.Node.MeasureFunc = d.measure
	d.Node.DrawFunc = d.draw
	return d
}

func (d *Diff) SetText(text string) {
	if d.Text == text {
		return
	}
	d.Text = text
	d.Invalidate()
}

// Invalidate drops the cached layout after direct field changes (styles, Wrap,
// Padding). SetText calls it automatically.
func (d *Diff) Invalidate() {
	d.cacheOK = false
	d.cache = nil
	d.cacheW = -1
	d.cacheText = ""
	d.Node.MarkDirty()
}

func (d *Diff) options() DiffOptions {
	return DiffOptions{
		Text:            d.Text,
		Style:           d.Style,
		AddStyle:        d.AddStyle,
		DelStyle:        d.DelStyle,
		HunkStyle:       d.HunkStyle,
		FileStyle:       d.FileStyle,
		MetaStyle:       d.MetaStyle,
		Wrap:            d.Wrap,
		Padding:         d.Padding,
		LineNumberStyle: d.LineNumberStyle,
		LineNumbers:     d.LineNumbers,
	}
}

// HeightFor returns the number of visual lines rendered at width, including
// vertical padding.
func (d *Diff) HeightFor(width int) int {
	inner := max(1, width-d.Padding.Horizontal())
	return len(d.lines(inner)) + d.Padding.Vertical()
}

func (d *Diff) lines(width int) []richLine {
	if width < 1 {
		width = 1
	}
	if d.cacheOK && d.cacheW == width && d.cacheText == d.Text {
		return d.cache
	}
	lines := layoutDiff(d.options(), width)
	d.cache = lines
	d.cacheW = width
	d.cacheText = d.Text
	d.cacheOK = true
	return lines
}

func (d *Diff) measure(n *core.Node, availW int) (int, int) {
	innerW := availW - d.Padding.Horizontal()
	if availW <= 0 || innerW <= 0 {
		lines := layoutDiff(d.options(), 4096)
		maxW := 0
		for _, l := range lines {
			maxW = max(maxW, glyphsWidth(l.Glyphs))
		}
		return maxW + d.Padding.Horizontal(), len(lines) + d.Padding.Vertical()
	}
	lines := layoutDiff(d.options(), innerW)
	return availW, len(lines) + d.Padding.Vertical()
}

func (d *Diff) draw(n *core.Node, ctx *core.DrawContext) {
	if n.Bounds.W <= 0 || n.Bounds.H <= 0 {
		return
	}
	base := d.Style
	if !base.Bg.IsDefault() {
		ctx.Fill(n.Bounds, core.Style{Bg: base.Bg})
	}
	pad := d.Padding
	inner := core.Rect{
		X: n.Bounds.X + pad.Left,
		Y: n.Bounds.Y + pad.Top,
		W: n.Bounds.W - pad.Horizontal(),
		H: n.Bounds.H - pad.Vertical(),
	}
	if inner.W <= 0 || inner.H <= 0 {
		return
	}
	drawRichLines(d.lines(inner.W), inner, ctx)
}

type diffLineKind uint8

const (
	diffContext diffLineKind = iota
	diffAdd
	diffDel
	diffHunk
	diffFile
	diffMeta
)

func diffLineStyle(opts DiffOptions, kind diffLineKind) core.Style {
	base := opts.Style
	switch kind {
	case diffAdd:
		if styleSet(opts.AddStyle) {
			return applyStyle(base, opts.AddStyle)
		}
		st := base
		st.Fg = core.Palette(42)
		return st
	case diffDel:
		if styleSet(opts.DelStyle) {
			return applyStyle(base, opts.DelStyle)
		}
		st := base
		st.Fg = core.Palette(203)
		return st
	case diffHunk:
		if styleSet(opts.HunkStyle) {
			return applyStyle(base, opts.HunkStyle)
		}
		st := base
		st.Fg = core.Palette(39)
		st.Bold = true
		return st
	case diffFile:
		if styleSet(opts.FileStyle) {
			return applyStyle(base, opts.FileStyle)
		}
		st := base
		st.Bold = true
		return st
	case diffMeta:
		if styleSet(opts.MetaStyle) {
			return applyStyle(base, opts.MetaStyle)
		}
		st := base
		st.Dim = true
		return st
	default:
		return base
	}
}

// layoutDiff turns unified diff text into styled visual lines.
func layoutDiff(opts DiffOptions, width int) []richLine {
	if width < 1 {
		width = 1
	}
	text := strings.ReplaceAll(opts.Text, "\r\n", "\n")
	if text == "" {
		return nil
	}
	text = strings.TrimSuffix(text, "\n")
	rawLines := strings.Split(text, "\n")

	inHunk := false
	oldNo, newNo := 0, 0
	var out []richLine
	for _, raw := range rawLines {
		kind := diffContext
		switch {
		case strings.HasPrefix(raw, "diff "):
			inHunk = false
			kind = diffMeta
		case strings.HasPrefix(raw, "@@"):
			inHunk = true
			kind = diffHunk
			if o, n, ok := parseHunkLine(raw); ok {
				oldNo, newNo = o, n
			}
		case !inHunk && (strings.HasPrefix(raw, "+++ ") || strings.HasPrefix(raw, "--- ")):
			kind = diffFile
		case !inHunk && isDiffMetaLine(raw):
			kind = diffMeta
		case strings.HasPrefix(raw, "+"):
			kind = diffAdd
		case strings.HasPrefix(raw, "-"):
			kind = diffDel
		default:
			kind = diffContext
		}
		st := diffLineStyle(opts, kind)
		var glyphs []richGlyph
		if opts.LineNumbers {
			gutter := strings.Repeat(" ", diffGutterWidth)
			if kind == diffContext || kind == diffAdd || kind == diffDel {
				o, n := "", ""
				if kind == diffContext || kind == diffDel {
					o = strconv.Itoa(oldNo)
				}
				if kind == diffContext || kind == diffAdd {
					n = strconv.Itoa(newNo)
				}
				gutter = fmt.Sprintf("%4s %4s ", o, n)
			}
			glyphs = append(glyphs, glyphsFromText(gutter, diffLineNumberStyle(opts), "")...)
		}
		glyphs = append(glyphs, glyphsFromText(raw, st, "")...)
		var chunks [][]richGlyph
		if opts.Wrap {
			chunks = wrapGlyphsChar(glyphs, width)
		} else {
			chunks = [][]richGlyph{truncateGlyphs(glyphs, width, st)}
		}
		for i, chunk := range chunks {
			line := richLine{Glyphs: chunk}
			if opts.LineNumbers && i > 0 {
				indent := glyphsFromText(strings.Repeat(" ", diffGutterWidth), diffLineNumberStyle(opts), "")
				line.Glyphs = append(indent, line.Glyphs...)
			}
			if !st.Bg.IsDefault() {
				line.Bg = st.Bg
			}
			out = append(out, line)
		}
		switch kind {
		case diffContext:
			oldNo++
			newNo++
		case diffAdd:
			newNo++
		case diffDel:
			oldNo++
		}
	}
	if len(out) == 0 {
		out = []richLine{{}}
	}
	return out
}

func isDiffMetaLine(s string) bool {
	for _, prefix := range []string{
		"index ", "new file mode ", "deleted file mode ", "old mode ", "new mode ",
		"similarity index ", "dissimilarity index ", "rename from ", "rename to ",
		"copy from ", "copy to ", "Binary files ", "GIT binary patch",
	} {
		if strings.HasPrefix(s, prefix) {
			return true
		}
	}
	return false
}

const diffGutterWidth = 10

func diffLineNumberStyle(opts DiffOptions) core.Style {
	if styleSet(opts.LineNumberStyle) {
		return opts.LineNumberStyle
	}
	st := opts.Style
	st.Dim = true
	return st
}

// parseHunkLine extracts the first old/new line numbers from a unified diff
// hunk header such as "@@ -12,3 +12,4 @@ func example() {".
func parseHunkLine(s string) (old, new int, ok bool) {
	if !strings.HasPrefix(s, "@@") {
		return 0, 0, false
	}
	fields := strings.Fields(s)
	if len(fields) < 3 {
		return 0, 0, false
	}
	parse := func(part string) (int, bool) {
		part = strings.TrimPrefix(strings.TrimPrefix(part, "-"), "+")
		if i := strings.IndexByte(part, ','); i >= 0 {
			part = part[:i]
		}
		n, err := strconv.Atoi(part)
		return n, err == nil
	}
	o, ok1 := parse(fields[1])
	n, ok2 := parse(fields[2])
	return o, n, ok1 && ok2
}
