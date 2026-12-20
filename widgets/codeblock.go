package widgets

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"github.com/topcheer/go-opentui/core"
)

// CodeBlockOptions configures a CodeBlock widget or a fenced code block
// embedded inside Markdown. Zero-valued style fields fall back to sensible
// derivations of Style.
type CodeBlockOptions struct {
	Code            string
	Language        string
	Style           core.Style
	Background      core.Color
	LabelStyle      core.Style
	LineNumberStyle core.Style
	KeywordStyle    core.Style
	StringStyle     core.Style
	CommentStyle    core.Style
	NumberStyle     core.Style
	HideLabel       bool
	LineNumbers     bool
	// LineNumberStart is the number shown for the first line when LineNumbers is
	// on (default 1).
	LineNumberStart  int
	Truncate         bool
	DisableHighlight bool
	Padding          core.Insets
}

type CodeBlock struct {
	Node *core.Node

	Code             string
	Language         string
	Style            core.Style
	Background       core.Color
	LabelStyle       core.Style
	LineNumberStyle  core.Style
	KeywordStyle     core.Style
	StringStyle      core.Style
	CommentStyle     core.Style
	NumberStyle      core.Style
	HideLabel        bool
	LineNumbers      bool
	LineNumberStart  int
	Truncate         bool
	DisableHighlight bool
	Padding          core.Insets

	cacheW    int
	cacheCode string
	cacheLang string
	cache     []richLine
}

func NewCodeBlock(id string, opts CodeBlockOptions) *CodeBlock {
	c := &CodeBlock{
		Node:             core.NewNode(id),
		Code:             opts.Code,
		Language:         opts.Language,
		Style:            opts.Style,
		Background:       opts.Background,
		LabelStyle:       opts.LabelStyle,
		LineNumberStyle:  opts.LineNumberStyle,
		KeywordStyle:     opts.KeywordStyle,
		StringStyle:      opts.StringStyle,
		CommentStyle:     opts.CommentStyle,
		NumberStyle:      opts.NumberStyle,
		HideLabel:        opts.HideLabel,
		LineNumbers:      opts.LineNumbers,
		LineNumberStart:  opts.LineNumberStart,
		Truncate:         opts.Truncate,
		DisableHighlight: opts.DisableHighlight,
		Padding:          opts.Padding,
	}
	c.Node.MeasureFunc = c.measure
	c.Node.DrawFunc = c.draw
	return c
}

func (c *CodeBlock) SetCode(code, lang string) {
	c.Code = code
	c.Language = lang
	c.invalidate()
}

func (c *CodeBlock) SetLanguage(lang string) {
	c.Language = lang
	c.invalidate()
}

// Invalidate drops the cached layout after direct field changes.
func (c *CodeBlock) Invalidate() {
	c.invalidate()
}

func (c *CodeBlock) invalidate() {
	c.cacheCode = ""
	c.cacheLang = ""
	c.cacheW = -1
	c.cache = nil
	c.Node.MarkDirty()
}

func (c *CodeBlock) options() CodeBlockOptions {
	return CodeBlockOptions{
		Code:             c.Code,
		Language:         c.Language,
		Style:            c.Style,
		Background:       c.Background,
		LabelStyle:       c.LabelStyle,
		LineNumberStyle:  c.LineNumberStyle,
		KeywordStyle:     c.KeywordStyle,
		StringStyle:      c.StringStyle,
		CommentStyle:     c.CommentStyle,
		NumberStyle:      c.NumberStyle,
		HideLabel:        c.HideLabel,
		LineNumbers:      c.LineNumbers,
		LineNumberStart:  c.LineNumberStart,
		Truncate:         c.Truncate,
		DisableHighlight: c.DisableHighlight,
		Padding:          c.Padding,
	}
}

// HeightFor returns the number of visual lines rendered at width.
func (c *CodeBlock) HeightFor(width int) int {
	return len(c.lines(width))
}

func (c *CodeBlock) lines(width int) []richLine {
	if width < 1 {
		width = 1
	}
	if c.cache != nil && c.cacheW == width && c.cacheCode == c.Code && c.cacheLang == c.Language {
		return c.cache
	}
	lines := layoutCodeBlock(c.options(), width)
	c.cache = lines
	c.cacheW = width
	c.cacheCode = c.Code
	c.cacheLang = c.Language
	return lines
}

func (c *CodeBlock) measure(n *core.Node, availW int) (int, int) {
	if availW <= 0 {
		lines := layoutCodeBlock(c.options(), 4096)
		maxW := 0
		for _, l := range lines {
			maxW = max(maxW, glyphsWidth(l.Glyphs))
		}
		return maxW, len(lines)
	}
	lines := layoutCodeBlock(c.options(), availW)
	return availW, len(lines)
}

func (c *CodeBlock) draw(n *core.Node, ctx *core.DrawContext) {
	if n.Bounds.W <= 0 || n.Bounds.H <= 0 {
		return
	}
	lines := c.lines(n.Bounds.W)
	drawRichLines(lines, n.Bounds, ctx)
}

func codeBlockBackground(o CodeBlockOptions) core.Color {
	if !o.Background.IsDefault() {
		return o.Background
	}
	if !o.Style.Bg.IsDefault() {
		return o.Style.Bg
	}
	return core.Palette(236)
}

func layoutCodeBlock(opts CodeBlockOptions, width int) []richLine {
	if width < 1 {
		width = 1
	}
	base := opts.Style
	base.Bg = core.ColorDefault
	bg := codeBlockBackground(opts)
	pad := opts.Padding
	innerW := max(1, width-pad.Horizontal())

	code := strings.ReplaceAll(opts.Code, "\r\n", "\n")
	rawLines := strings.Split(code, "\n")

	labelSt := opts.LabelStyle
	if !styleSet(labelSt) {
		labelSt = base
		labelSt.Dim = true
	}
	numSt := opts.LineNumberStyle
	if !styleSet(numSt) {
		numSt = base
		numSt.Dim = true
	}
	kwSt := opts.KeywordStyle
	if !styleSet(kwSt) {
		kwSt = base
		kwSt.Bold = true
	}
	strSt := opts.StringStyle
	if !styleSet(strSt) {
		strSt = base
		strSt.Italic = true
	}
	comSt := opts.CommentStyle
	if !styleSet(comSt) {
		comSt = base
		comSt.Dim = true
		comSt.Italic = true
	}
	numStyle := opts.NumberStyle
	if !styleSet(numStyle) {
		numStyle = base
	}

	lineNoW := 0
	lineStart := opts.LineNumberStart
	if lineStart <= 0 {
		lineStart = 1
	}
	if opts.LineNumbers {
		lineNoW = len(strconv.Itoa(max(1, lineStart+len(rawLines)-1)))
	}
	gutterW := 0
	if opts.LineNumbers {
		gutterW = lineNoW + 1
	}
	codeW := max(1, innerW-gutterW)

	tok := codeTokenStyles{
		base:      base,
		keyword:   kwSt,
		str:       strSt,
		comment:   comSt,
		number:    numStyle,
		lang:      strings.ToLower(strings.TrimSpace(opts.Language)),
		highlight: !opts.DisableHighlight,
	}

	var lines []richLine
	if opts.Language != "" && !opts.HideLabel {
		gl := leadingSpaces(pad.Left)
		gl = append(gl, glyphsFromText(strings.ToLower(opts.Language), labelSt, "")...)
		lines = append(lines, richLine{Glyphs: gl, Bg: bg})
	}
	for i, raw := range rawLines {
		src := expandTabs(raw, 4)
		var glyphs []richGlyph
		if tok.highlight {
			glyphs = highlightCodeLine(src, tok)
		} else {
			glyphs = glyphsFromText(src, base, "")
		}
		var chunks [][]richGlyph
		if opts.Truncate {
			chunks = [][]richGlyph{truncateGlyphs(glyphs, codeW, base)}
		} else {
			chunks = wrapGlyphsChar(glyphs, codeW)
		}
		if len(chunks) == 0 {
			chunks = [][]richGlyph{nil}
		}
		for ci, chunk := range chunks {
			gl := leadingSpaces(pad.Left)
			if opts.LineNumbers {
				if ci == 0 {
					gl = append(gl, glyphsFromText(fmt.Sprintf("%*d ", lineNoW, lineStart+i), numSt, "")...)
				} else {
					gl = append(gl, leadingSpaces(gutterW)...)
				}
			}
			gl = append(gl, chunk...)
			lines = append(lines, richLine{Glyphs: gl, Bg: bg})
		}
	}
	if len(lines) == 0 {
		lines = []richLine{{Bg: bg}}
	}
	return lines
}

func expandTabs(s string, tab int) string {
	if !strings.ContainsRune(s, '\t') {
		return s
	}
	var b strings.Builder
	col := 0
	for _, r := range s {
		if r == '\t' {
			n := tab - (col % tab)
			b.WriteString(strings.Repeat(" ", n))
			col += n
			continue
		}
		b.WriteRune(r)
		col++
	}
	return b.String()
}

type codeTokenStyles struct {
	base      core.Style
	keyword   core.Style
	str       core.Style
	comment   core.Style
	number    core.Style
	lang      string
	highlight bool
}

func langFamily(lang string) string {
	switch lang {
	case "go", "golang":
		return "go"
	case "py", "python", "python3":
		return "python"
	case "js", "javascript", "ts", "typescript", "jsx", "tsx", "mjs", "cjs":
		return "js"
	case "rs", "rust":
		return "rust"
	case "c", "h", "cc", "cpp", "c++", "hpp", "hh", "java", "kt", "kotlin", "swift", "scala", "cs", "csharp", "dart", "objc", "zig":
		return "clike"
	case "sh", "bash", "zsh", "shell", "console", "fish":
		return "shell"
	case "sql", "postgres", "postgresql", "mysql", "sqlite":
		return "sql"
	case "rb", "ruby":
		return "ruby"
	case "yaml", "yml", "toml", "ini", "dockerfile", "makefile", "make":
		return "config"
	case "html", "xml", "svg", "css", "scss", "less":
		return "markup"
	case "lua":
		return "lua"
	case "json":
		return "json"
	default:
		return lang
	}
}

func commentPrefixFor(lang string) []string {
	switch langFamily(lang) {
	case "python", "shell", "ruby", "config":
		return []string{"#"}
	case "sql", "lua":
		return []string{"--"}
	case "markup":
		return []string{"<!--"}
	case "go", "js", "rust", "clike":
		return []string{"//"}
	default:
		return []string{"//"}
	}
}

var codeKeywords = map[string]map[string]bool{
	"go": {
		"break": true, "case": true, "chan": true, "const": true, "continue": true,
		"default": true, "defer": true, "else": true, "fallthrough": true, "for": true,
		"func": true, "go": true, "goto": true, "if": true, "import": true, "interface": true,
		"map": true, "package": true, "range": true, "return": true, "select": true,
		"struct": true, "switch": true, "type": true, "var": true,
		"nil": true, "true": true, "false": true, "iota": true,
		"string": true, "int": true, "int64": true, "uint": true, "byte": true, "rune": true,
		"bool": true, "error": true, "float64": true, "any": true,
	},
	"python": {
		"and": true, "as": true, "assert": true, "async": true, "await": true, "break": true,
		"class": true, "continue": true, "def": true, "del": true, "elif": true, "else": true,
		"except": true, "finally": true, "for": true, "from": true, "global": true, "if": true,
		"import": true, "in": true, "is": true, "lambda": true, "nonlocal": true, "not": true,
		"or": true, "pass": true, "raise": true, "return": true, "try": true, "while": true,
		"with": true, "yield": true, "match": true, "case": true,
		"True": true, "False": true, "None": true, "self": true,
	},
	"js": {
		"async": true, "await": true, "break": true, "case": true, "catch": true, "class": true,
		"const": true, "continue": true, "debugger": true, "default": true, "delete": true,
		"do": true, "else": true, "export": true, "extends": true, "finally": true, "for": true,
		"function": true, "if": true, "import": true, "in": true, "instanceof": true, "let": true,
		"new": true, "of": true, "return": true, "static": true, "super": true, "switch": true,
		"this": true, "throw": true, "try": true, "typeof": true, "var": true, "void": true,
		"while": true, "yield": true, "interface": true, "type": true, "enum": true,
		"null": true, "undefined": true, "true": true, "false": true,
	},
	"rust": {
		"as": true, "async": true, "await": true, "break": true, "const": true, "continue": true,
		"crate": true, "dyn": true, "else": true, "enum": true, "extern": true, "fn": true,
		"for": true, "if": true, "impl": true, "in": true, "let": true, "loop": true,
		"match": true, "mod": true, "move": true, "mut": true, "pub": true, "ref": true,
		"return": true, "self": true, "Self": true, "static": true, "struct": true, "super": true,
		"trait": true, "type": true, "unsafe": true, "use": true, "where": true, "while": true,
		"Some": true, "None": true, "Ok": true, "Err": true, "true": true, "false": true,
	},
	"clike": {
		"auto": true, "break": true, "case": true, "catch": true, "char": true, "class": true,
		"const": true, "continue": true, "default": true, "do": true, "double": true, "else": true,
		"enum": true, "extern": true, "final": true, "float": true, "for": true, "func": true,
		"if": true, "import": true, "int": true, "interface": true, "let": true, "long": true,
		"namespace": true, "new": true, "package": true, "private": true, "protected": true,
		"public": true, "return": true, "short": true, "signed": true, "sizeof": true,
		"static": true, "struct": true, "switch": true, "this": true, "throw": true,
		"try": true, "typedef": true, "union": true, "unsigned": true, "using": true,
		"var": true, "virtual": true, "void": true, "while": true,
		"true": true, "false": true, "null": true, "nullptr": true, "nil": true,
	},
	"shell": {
		"if": true, "then": true, "else": true, "elif": true, "fi": true, "for": true,
		"in": true, "do": true, "done": true, "while": true, "until": true, "case": true,
		"esac": true, "function": true, "return": true, "export": true, "local": true,
		"echo": true, "exit": true, "set": true, "unset": true, "source": true,
	},
	"sql": {
		"select": true, "from": true, "where": true, "insert": true, "into": true,
		"values": true, "update": true, "set": true, "delete": true, "create": true,
		"table": true, "drop": true, "alter": true, "join": true, "left": true, "right": true,
		"inner": true, "outer": true, "on": true, "as": true, "and": true, "or": true,
		"not": true, "null": true, "is": true, "in": true, "order": true, "by": true,
		"group": true, "having": true, "limit": true, "offset": true, "distinct": true,
		"union": true, "all": true, "count": true, "sum": true, "avg": true, "min": true,
		"max": true, "case": true, "when": true, "then": true, "else": true, "end": true,
		"primary": true, "key": true, "foreign": true, "references": true, "index": true,
	},
	"ruby": {
		"alias": true, "and": true, "begin": true, "break": true, "case": true, "class": true,
		"def": true, "do": true, "else": true, "elsif": true, "end": true, "ensure": true,
		"false": true, "for": true, "if": true, "in": true, "module": true, "next": true,
		"nil": true, "not": true, "or": true, "redo": true, "rescue": true, "retry": true,
		"return": true, "self": true, "super": true, "then": true, "true": true, "undef": true,
		"unless": true, "until": true, "when": true, "while": true, "yield": true,
	},
	"lua": {
		"and": true, "break": true, "do": true, "else": true, "elseif": true, "end": true,
		"false": true, "for": true, "function": true, "goto": true, "if": true, "in": true,
		"local": true, "nil": true, "not": true, "or": true, "repeat": true, "return": true,
		"then": true, "true": true, "until": true, "while": true,
	},
	"json": {
		"true": true, "false": true, "null": true,
	},
}

func keywordsFor(lang string) map[string]bool {
	fam := langFamily(lang)
	if kws, ok := codeKeywords[fam]; ok {
		return kws
	}
	return nil
}

func highlightCodeLine(line string, tok codeTokenStyles) []richGlyph {
	rs := []rune(line)
	if len(rs) == 0 {
		return nil
	}
	fam := langFamily(tok.lang)
	commentPrefixes := commentPrefixFor(tok.lang)
	kw := keywordsFor(tok.lang)
	caseInsensitive := fam == "sql"
	var out []richGlyph
	i := 0
	for i < len(rs) {
		r := rs[i]
		if r == ' ' {
			j := i
			for j < len(rs) && rs[j] == ' ' {
				j++
			}
			out = append(out, glyphsFromText(string(rs[i:j]), tok.base, "")...)
			i = j
			continue
		}
		if r == '/' && i+1 < len(rs) && rs[i+1] == '*' {
			j := i + 2
			for j+1 < len(rs) && !(rs[j] == '*' && rs[j+1] == '/') {
				j++
			}
			if j+1 < len(rs) {
				j += 2
			} else {
				j = len(rs)
			}
			out = append(out, glyphsFromText(string(rs[i:j]), tok.comment, "")...)
			i = j
			continue
		}
		if p := matchCommentPrefix(rs, i, commentPrefixes); p > 0 {
			out = append(out, glyphsFromText(string(rs[i:]), tok.comment, "")...)
			break
		}
		if r == '"' || r == '\'' || r == '`' {
			j := i + 1
			for j < len(rs) {
				if rs[j] == '\\' && j+1 < len(rs) {
					j += 2
					continue
				}
				if rs[j] == r {
					j++
					break
				}
				j++
			}
			// JSON object keys are strings followed by a colon: colour them like
			// keywords so a document's structure reads at a glance.
			st := tok.str
			if fam == "json" && isJSONKeyFollow(rs, j) {
				st = tok.keyword
			}
			out = append(out, glyphsFromText(string(rs[i:j]), st, "")...)
			i = j
			continue
		}
		if unicode.IsDigit(r) {
			j := i + 1
			for j < len(rs) && (unicode.IsLetter(rs[j]) || unicode.IsDigit(rs[j]) || rs[j] == '_' || rs[j] == '.') {
				j++
			}
			out = append(out, glyphsFromText(string(rs[i:j]), tok.number, "")...)
			i = j
			continue
		}
		if isCodeIdentStart(r) {
			j := i + 1
			for j < len(rs) && isCodeIdentPart(rs[j]) {
				j++
			}
			word := string(rs[i:j])
			st := tok.base
			key := word
			if caseInsensitive {
				key = strings.ToLower(word)
			}
			if kw != nil && kw[key] {
				st = tok.keyword
			}
			out = append(out, glyphsFromText(word, st, "")...)
			i = j
			continue
		}
		out = append(out, glyphsFromText(string(r), tok.base, "")...)
		i++
	}
	return out
}

func matchCommentPrefix(rs []rune, i int, prefixes []string) int {
	for _, p := range prefixes {
		pr := []rune(p)
		if i+len(pr) > len(rs) {
			continue
		}
		match := true
		for k := range pr {
			if rs[i+k] != pr[k] {
				match = false
				break
			}
		}
		if match {
			return len(pr)
		}
	}
	return 0
}

// isJSONKeyFollow reports whether the text after a closing quote (at index j)
// is only spaces and then a colon, i.e. the string was an object key.
func isJSONKeyFollow(rs []rune, j int) bool {
	for ; j < len(rs); j++ {
		switch rs[j] {
		case ' ', '\t':
			continue
		case ':':
			return true
		default:
			return false
		}
	}
	return false
}

func isCodeIdentStart(r rune) bool {
	return r == '_' || unicode.IsLetter(r)
}

func isCodeIdentPart(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}
