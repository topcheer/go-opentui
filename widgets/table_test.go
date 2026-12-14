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
