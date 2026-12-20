package widgets

import (
	"strings"
	"testing"

	"github.com/topcheer/go-opentui/core"
	"github.com/topcheer/go-opentui/textutil"
)

func TestTextTableAlignAndHeader(t *testing.T) {
	table := NewTextTable("table", TextTableOptions{
		Headers: []string{"id", "name"},
		Rows: [][]string{
			{"1", "a"},
			{"22", "bb"},
		},
		Align: []TextAlign{AlignRight, AlignLeft},
		Gap:   1,
	})
	if h := table.HeightFor(10); h != 3 {
		t.Fatalf("height %d", h)
	}
	buf, lines := renderNodeLines(table.Node, 10, 3)
	want := []string{"id name", " 1 a", "22 bb"}
	for i, w := range want {
		if strings.TrimRight(lines[i], " ") != w {
			t.Fatalf("line %d = %q want %q", i, strings.TrimRight(lines[i], " "), w)
		}
	}
	if !buf.Cells[0].Style.Bold {
		t.Fatalf("header should be bold: %+v", buf.Cells[0].Style)
	}
	if buf.Cells[1*10+0].Style.Bold {
		t.Fatal("body row should not be bold")
	}
}

func TestTextTableWrappingHeightMatchesDraw(t *testing.T) {
	table := NewTextTable("table", TextTableOptions{
		Headers: []string{"Name", "Note"},
		Rows: [][]string{
			{"alpha", "a long note with several words"},
			{"中文名", "短的说明 mixed 中文 and words"},
			{"empty", ""},
		},
		Style: core.Style{Fg: core.Palette(252)},
	})
	const width = 16
	h := table.HeightFor(width)
	lines := table.lines(width)
	if h != len(lines) {
		t.Fatalf("HeightFor %d != lines %d", h, len(lines))
	}
	if h <= 4 {
		t.Fatalf("expected wrapped lines, height %d", h)
	}
	for _, l := range lines {
		if glyphsWidth(l.Glyphs) > width {
			t.Fatalf("line exceeds width %d: %q", width, codeLineText(l))
		}
	}
	_, rendered := renderNodeLines(table.Node, width, h+2)
	if len(rendered) < h {
		t.Fatalf("rendered lines %d < %d", len(rendered), h)
	}
	joined := strings.Join(rendered[:h], "\n")
	for _, want := range []string{"Name", "alpha", "long", "mixed", "empty"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("rendered table missing %q:\n%s", want, joined)
		}
	}
	compact := strings.ReplaceAll(joined, " ", "")
	for _, want := range []string{"中文名", "短的说明"} {
		if !strings.Contains(compact, want) {
			t.Fatalf("rendered table missing %q:\n%s", want, joined)
		}
	}
	// Trim trailing spaces for exact first line sanity.
	if got := strings.TrimRight(rendered[0], " "); got != "Name    Note" {
		t.Fatalf("header line %q", got)
	}
}

func TestTextTableSetRowsInvalidatesCache(t *testing.T) {
	table := NewTextTable("table", TextTableOptions{
		Headers: []string{"A"},
		Rows:    [][]string{{"first"}},
	})
	if got := strings.TrimRight(codeLineText(table.lines(20)[1]), " "); got != "first" {
		t.Fatalf("initial %q", got)
	}
	table.SetRows([][]string{{"second"}, {"third"}})
	lines := table.lines(20)
	if len(lines) != 3 {
		t.Fatalf("lines %d", len(lines))
	}
	if got := strings.TrimRight(codeLineText(lines[1]), " "); got != "second" {
		t.Fatalf("after SetRows %q", got)
	}
	// Natural width used by Measure when unconstrained.
	w, mh := table.measure(table.Node, 0)
	if w < 6 || mh != 3 {
		t.Fatalf("measure %d,%d", w, mh)
	}
	if textutil.Width("second") > w {
		t.Fatalf("natural width %d too small", w)
	}
}

func TestTextTableCellStyles(t *testing.T) {
	ok := core.Style{Fg: core.Palette(71)}
	base := core.Style{Fg: core.Palette(252)}
	table := NewTextTable("table", TextTableOptions{
		Headers:    []string{"id", "state"},
		Rows:       [][]string{{"sa-1", "running"}, {"sa-2", "done"}},
		CellStyles: [][]core.Style{{}, {core.Style{}, ok}},
		Style:      base,
	})
	const width = 20
	buf, lines := renderNodeLines(table.Node, width, 3)
	if got := strings.TrimRight(lines[1], " "); got != "sa-1  running" {
		t.Fatalf("row %q", got)
	}
	// Column 0 is "sa-1" (4 wide) + gap 2 → "state" starts at x=6. Row 0 has
	// no explicit style and keeps the base colour; row 1's state cell is
	// coloured; the header keeps its bold style.
	if c := buf.Cells[1*width+6].Style; c.Fg != base.Fg {
		t.Fatalf("fallback cell %+v, want base fg %v", c, base.Fg)
	}
	if c := buf.Cells[2*width+6].Style; c.Fg != ok.Fg {
		t.Fatalf("styled cell %+v, want fg %v", c, ok.Fg)
	}
	if c := buf.Cells[2*width+0].Style; c.Fg != base.Fg {
		t.Fatalf("unstyled cell in a styled row %+v", c)
	}
	if !buf.Cells[0].Style.Bold {
		t.Fatal("header lost its bold style")
	}
	// Styles never change layout, and SetCellStyles invalidates the cache.
	plain := NewTextTable("plain", TextTableOptions{Headers: []string{"id", "state"}, Rows: table.Rows})
	if plain.HeightFor(width) != table.HeightFor(width) {
		t.Fatalf("styled height %d != plain %d", table.HeightFor(width), plain.HeightFor(width))
	}
	warn := core.Style{Fg: core.Palette(214)}
	table.SetCellStyles([][]core.Style{{core.Style{}, warn}, {}})
	buf, _ = renderNodeLines(table.Node, width, 3)
	if c := buf.Cells[1*width+6].Style; c.Fg != warn.Fg {
		t.Fatalf("SetCellStyles not applied: %+v", c)
	}
	if c := buf.Cells[2*width+6].Style; c.Fg != base.Fg {
		t.Fatalf("SetCellStyles left a stale cell: %+v", c)
	}
}
