package widgets

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/topcheer/go-opentui/core"
)

// --- block parser ---

type mdBlockKind uint8

const (
	mdParagraph mdBlockKind = iota
	mdHeading
	mdList
	mdQuote
	mdCode
	mdRule
)

type mdListItem struct {
	level  int
	marker string
	text   string
}

type mdBlock struct {
	kind  mdBlockKind
	level int
	text  string
	items []mdListItem
	lang  string
	code  string
}

type mdListStart struct {
	level     int
	rawIndent int
	marker    string
	text      string
}

func parseMarkdown(src string) []mdBlock {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	src = strings.ReplaceAll(src, "\r", "\n")
	if strings.TrimSpace(src) == "" {
		return nil
	}
	lines := strings.Split(src, "\n")
	var blocks []mdBlock
	for i := 0; i < len(lines); {
		line := lines[i]
		if strings.TrimSpace(line) == "" {
			i++
			continue
		}
		if fence, lang, ok := fenceStart(line); ok {
			var code []string
			i++
			for i < len(lines) {
				if fenceEnd(lines[i], fence) {
					i++
					break
				}
				code = append(code, lines[i])
				i++
			}
			blocks = append(blocks, mdBlock{kind: mdCode, code: strings.Join(code, "\n"), lang: lang})
			continue
		}
		if level, text, ok := headingStart(line); ok {
			blocks = append(blocks, mdBlock{kind: mdHeading, level: level, text: text})
			i++
			continue
		}
		if isRuleLine(line) {
			blocks = append(blocks, mdBlock{kind: mdRule})
			i++
			continue
		}
		if level, text, ok := quoteStart(line); ok {
			var b strings.Builder
			b.WriteString(strings.TrimSpace(text))
			i++
			for i < len(lines) {
				if strings.TrimSpace(lines[i]) == "" {
					break
				}
				lv, t, ok := quoteStart(lines[i])
				if !ok {
					break
				}
				if lv > level {
					level = lv
				}
				t = strings.TrimSpace(t)
				if t == "" {
					b.WriteString("\n")
				} else if b.Len() > 0 && !strings.HasSuffix(b.String(), "\n") {
					b.WriteString(" ")
					b.WriteString(t)
				} else {
					b.WriteString(t)
				}
				i++
			}
			blocks = append(blocks, mdBlock{kind: mdQuote, level: level, text: b.String()})
			continue
		}
		if first, ok := listItemStart(line); ok {
			blk := mdBlock{kind: mdList}
			cur := first
			i++
			for {
				for i < len(lines) {
					if strings.TrimSpace(lines[i]) == "" {
						break
					}
					if _, ok := listItemStart(lines[i]); ok {
						break
					}
					if isBlockStartLine(lines[i]) {
						break
					}
					if leadingIndent(lines[i]) > cur.rawIndent {
						cur.text += " " + strings.TrimSpace(lines[i])
						i++
						continue
					}
					break
				}
				blk.items = append(blk.items, mdListItem{level: cur.level, marker: cur.marker, text: cur.text})
				if i < len(lines) {
					if next, ok := listItemStart(lines[i]); ok {
						cur = next
						i++
						continue
					}
				}
				break
			}
			blocks = append(blocks, blk)
			continue
		}
		parts := []string{strings.TrimSpace(line)}
		i++
		for i < len(lines) {
			if strings.TrimSpace(lines[i]) == "" || isBlockStartLine(lines[i]) {
				break
			}
			parts = append(parts, strings.TrimSpace(lines[i]))
			i++
		}
		blocks = append(blocks, mdBlock{kind: mdParagraph, text: strings.Join(parts, " ")})
	}
	return blocks
}

func fenceStart(line string) (fence, lang string, ok bool) {
	trimmed := strings.TrimLeft(line, " ")
	if len(line)-len(trimmed) > 3 || len(trimmed) < 3 {
		return "", "", false
	}
	ch := trimmed[0]
	if ch != '`' && ch != '~' {
		return "", "", false
	}
	n := 0
	for n < len(trimmed) && trimmed[n] == ch {
		n++
	}
	if n < 3 {
		return "", "", false
	}
	rest := strings.TrimSpace(trimmed[n:])
	if ch == '`' && strings.Contains(rest, "`") {
		return "", "", false
	}
	if idx := strings.IndexAny(rest, " \t"); idx >= 0 {
		rest = rest[:idx]
	}
	return trimmed[:n], rest, true
}

func fenceEnd(line, fence string) bool {
	trimmed := strings.TrimLeft(line, " ")
	if len(line)-len(trimmed) > 3 || len(trimmed) < len(fence) {
		return false
	}
	ch := fence[0]
	n := 0
	for n < len(trimmed) && trimmed[n] == ch {
		n++
	}
	if n < len(fence) {
		return false
	}
	return strings.TrimSpace(trimmed[n:]) == ""
}

func headingStart(line string) (int, string, bool) {
	trimmed := strings.TrimLeft(line, " ")
	if len(line)-len(trimmed) > 3 {
		return 0, "", false
	}
	n := 0
	for n < len(trimmed) && trimmed[n] == '#' {
		n++
	}
	if n < 1 || n > 6 {
		return 0, "", false
	}
	if n < len(trimmed) && trimmed[n] != ' ' && trimmed[n] != '\t' {
		return 0, "", false
	}
	text := strings.TrimSpace(trimmed[n:])
	noHash := strings.TrimRight(text, "#")
	if noHash != text && (noHash == "" || strings.HasSuffix(noHash, " ") || strings.HasSuffix(noHash, "\t")) {
		text = strings.TrimSpace(noHash)
	}
	return n, text, true
}

func isRuleLine(line string) bool {
	s := strings.TrimSpace(line)
	if len(s) < 3 {
		return false
	}
	var ch byte
	count := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == ' ' || c == '\t' {
			continue
		}
		if c != '-' && c != '*' && c != '_' {
			return false
		}
		if ch == 0 {
			ch = c
		} else if c != ch {
			return false
		}
		count++
	}
	return count >= 3
}

func quoteStart(line string) (int, string, bool) {
	s := strings.TrimLeft(line, " ")
	if len(line)-len(s) > 3 || !strings.HasPrefix(s, ">") {
		return 0, "", false
	}
	level := 0
	for strings.HasPrefix(s, ">") {
		level++
		s = s[1:]
		if strings.HasPrefix(s, " ") {
			s = s[1:]
		}
	}
	return level, s, true
}

func listItemStart(line string) (mdListStart, bool) {
	indent := leadingIndent(line)
	s := strings.TrimLeft(line, " \t")
	if len(s) >= 2 && (s[0] == '-' || s[0] == '*' || s[0] == '+') && (s[1] == ' ' || s[1] == '\t') {
		return mdListStart{
			level:     indent / 2,
			rawIndent: indent,
			marker:    "• ",
			text:      strings.TrimSpace(s[2:]),
		}, true
	}
	j := 0
	for j < len(s) && s[j] >= '0' && s[j] <= '9' {
		j++
	}
	if j > 0 && j+1 < len(s) && (s[j] == '.' || s[j] == ')') && (s[j+1] == ' ' || s[j+1] == '\t') {
		return mdListStart{
			level:     indent / 2,
			rawIndent: indent,
			marker:    s[:j] + ". ",
			text:      strings.TrimSpace(s[j+2:]),
		}, true
	}
	return mdListStart{}, false
}

func leadingIndent(s string) int {
	n := 0
	for i := 0; i < len(s); i++ {
		if s[i] == ' ' {
			n++
		} else if s[i] == '\t' {
			n += 4
		} else {
			break
		}
	}
	return n
}

func isBlockStartLine(line string) bool {
	if _, _, ok := fenceStart(line); ok {
		return true
	}
	if _, _, ok := headingStart(line); ok {
		return true
	}
	if isRuleLine(line) {
		return true
	}
	if _, _, ok := quoteStart(line); ok {
		return true
	}
	if _, ok := listItemStart(line); ok {
		return true
	}
	return false
}

// --- inline parser ---

type inlineSpan struct {
	text  string
	style core.Style
	link  string
}

func parseInline(src string, base core.Style, st *mdStyles, link string) []inlineSpan {
	var out []inlineSpan
	var buf strings.Builder
	flush := func() {
		if buf.Len() > 0 {
			out = append(out, inlineSpan{text: buf.String(), style: base, link: link})
			buf.Reset()
		}
	}
	i := 0
	for i < len(src) {
		c := src[i]
		if c == '\\' && i+1 < len(src) && isASCIISymbol(src[i+1]) {
			buf.WriteByte(src[i+1])
			i += 2
			continue
		}
		if c == '`' {
			run := 0
			for i+run < len(src) && src[i+run] == '`' {
				run++
			}
			if closeStart, closeEnd, ok := findBacktickRun(src, i+run, run); ok {
				flush()
				content := strings.ReplaceAll(src[i+run:closeStart], "\n", " ")
				if len(content) >= 2 && strings.HasPrefix(content, " ") && strings.HasSuffix(content, " ") && strings.TrimSpace(content) != "" {
					content = content[1 : len(content)-1]
				}
				out = append(out, inlineSpan{text: content, style: st.codeSpan(base), link: link})
				i = closeEnd
				continue
			}
		}
		if c == '!' && i+1 < len(src) && src[i+1] == '[' {
			if labelEnd, url, end, ok := findLink(src, i+1); ok {
				flush()
				label := src[i+2 : labelEnd]
				if strings.TrimSpace(label) == "" {
					label = url
				}
				out = append(out, parseInline(label, st.link(base), st, url)...)
				i = end
				continue
			}
		}
		if c == '[' {
			if labelEnd, url, end, ok := findLink(src, i); ok {
				flush()
				label := src[i+1 : labelEnd]
				if strings.TrimSpace(label) == "" {
					label = url
				}
				out = append(out, parseInline(label, st.link(base), st, url)...)
				i = end
				continue
			}
		}
		if c == '<' {
			if url, display, end, ok := findAutolink(src, i); ok {
				flush()
				out = append(out, inlineSpan{text: display, style: st.link(base), link: url})
				i = end
				continue
			}
		}
		if c == 'h' {
			if end, ok := matchBareURL(src, i); ok {
				flush()
				url := src[i:end]
				out = append(out, inlineSpan{text: url, style: st.link(base), link: url})
				i = end
				continue
			}
		}
		if c == '*' || c == '_' {
			if run, cStart, cEnd, end, ok := matchEmphasis(src, i); ok {
				flush()
				inner := base
				switch run {
				case 1:
					inner = st.italic(base)
				case 2:
					inner = st.bold(base)
				default:
					inner = st.boldItalic(base)
				}
				out = append(out, parseInline(src[cStart:cEnd], inner, st, link)...)
				i = end
				continue
			}
		}
		buf.WriteByte(c)
		i++
	}
	flush()
	return out
}

func isASCIISymbol(b byte) bool {
	return strings.IndexByte("!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~", b) >= 0
}

func findBacktickRun(src string, from, n int) (start, end int, ok bool) {
	for i := from; i < len(src); {
		if src[i] != '`' {
			i++
			continue
		}
		j := i
		for j < len(src) && src[j] == '`' {
			j++
		}
		if j-i == n {
			return i, j, true
		}
		i = j
	}
	return 0, 0, false
}

func findLink(src string, i int) (labelEnd int, url string, end int, ok bool) {
	if i >= len(src) || src[i] != '[' {
		return 0, "", 0, false
	}
	j := i + 1
	for j < len(src) {
		if src[j] == '\\' && j+1 < len(src) {
			j += 2
			continue
		}
		if src[j] == ']' {
			break
		}
		if src[j] == '\n' {
			return 0, "", 0, false
		}
		j++
	}
	if j >= len(src) || src[j] != ']' {
		return 0, "", 0, false
	}
	labelEnd = j
	if j+1 >= len(src) || src[j+1] != '(' {
		return 0, "", 0, false
	}
	k := j + 2
	for k < len(src) && (src[k] == ' ' || src[k] == '\t') {
		k++
	}
	if k < len(src) && src[k] == '<' {
		k++
		start := k
		for k < len(src) && src[k] != '>' && src[k] != '\n' {
			k++
		}
		if k >= len(src) || src[k] != '>' {
			return 0, "", 0, false
		}
		url = src[start:k]
		k++
		for k < len(src) && src[k] != ')' {
			if src[k] == '\n' {
				return 0, "", 0, false
			}
			k++
		}
		if k >= len(src) {
			return 0, "", 0, false
		}
		return labelEnd, url, k + 1, true
	}
	start := k
	depth := 0
	for k < len(src) {
		ch := src[k]
		if ch == '\\' && k+1 < len(src) {
			k += 2
			continue
		}
		if ch == '(' {
			depth++
		}
		if ch == ')' {
			if depth == 0 {
				break
			}
			depth--
		}
		if (ch == ' ' || ch == '\t') && depth == 0 {
			break
		}
		k++
	}
	url = strings.TrimSpace(src[start:k])
	for k < len(src) && src[k] != ')' {
		if src[k] == '\n' {
			return 0, "", 0, false
		}
		k++
	}
	if k >= len(src) || src[k] != ')' {
		return 0, "", 0, false
	}
	return labelEnd, url, k + 1, true
}

func findAutolink(src string, i int) (url, display string, end int, ok bool) {
	j := i + 1
	for j < len(src) && src[j] != '>' && src[j] != ' ' && src[j] != '\t' && src[j] != '\n' && src[j] != '<' {
		j++
	}
	if j >= len(src) || src[j] != '>' || j == i+1 {
		return "", "", 0, false
	}
	raw := src[i+1 : j]
	lower := strings.ToLower(raw)
	switch {
	case strings.HasPrefix(lower, "http://"), strings.HasPrefix(lower, "https://"):
		return raw, raw, j + 1, true
	case strings.HasPrefix(lower, "mailto:"):
		addr := raw[len("mailto:"):]
		if addr == "" {
			return "", "", 0, false
		}
		return raw, addr, j + 1, true
	}
	return "", "", 0, false
}

func matchBareURL(src string, i int) (end int, ok bool) {
	prefix := 0
	switch {
	case strings.HasPrefix(src[i:], "https://"):
		prefix = len("https://")
	case strings.HasPrefix(src[i:], "http://"):
		prefix = len("http://")
	default:
		return 0, false
	}
	if i > 0 {
		prev, _ := utf8.DecodeLastRuneInString(src[:i])
		if isWordRune(prev) {
			return 0, false
		}
	}
	j := i + prefix
	for j < len(src) {
		c := src[j]
		if c == ' ' || c == '\t' || c == '\n' || c == ')' || c == '>' || c == ']' || c == '"' || c == '\'' {
			break
		}
		j++
	}
	for j > i+prefix && strings.ContainsRune(".,;:!?", rune(src[j-1])) {
		j--
	}
	if j <= i+prefix {
		return 0, false
	}
	return j, true
}

func matchEmphasis(src string, i int) (run, cStart, cEnd, end int, ok bool) {
	ch := src[i]
	n := 0
	for i+n < len(src) && src[i+n] == ch {
		n++
	}
	if n > 3 {
		n = 3
	}
	prev, _ := utf8.DecodeLastRuneInString(src[:i])
	if ch == '_' && isWordRune(prev) {
		return 0, 0, 0, 0, false
	}
	next, _ := utf8.DecodeRuneInString(src[i+n:])
	if next == utf8.RuneError || unicode.IsSpace(next) {
		return 0, 0, 0, 0, false
	}
	for try := n; try >= 1; try-- {
		delim := strings.Repeat(string(ch), try)
		j := i + try
		for j < len(src) {
			idx := strings.Index(src[j:], delim)
			if idx < 0 {
				break
			}
			pos := j + idx
			prevChar, _ := utf8.DecodeLastRuneInString(src[:pos])
			if pos > i+try && !unicode.IsSpace(prevChar) {
				nextChar, _ := utf8.DecodeRuneInString(src[pos+try:])
				if ch == '_' && isWordRune(nextChar) {
					j = pos + try
					continue
				}
				closeRun := 0
				for pos+closeRun < len(src) && src[pos+closeRun] == ch {
					closeRun++
				}
				if closeRun >= try {
					return try, i + try, pos, pos + try, true
				}
			}
			j = pos + 1
		}
	}
	return 0, 0, 0, 0, false
}

func isWordRune(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}
