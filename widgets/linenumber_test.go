package widgets

import (
	"strings"
	"testing"

	"github.com/topcheer/go-opentui/core"
)

func TestLineNumberGutter(t *testing.T) {
	ln := NewLineNumber("ln", LineNumberOptions{
		Start:        8,
		Count:        4,
		Current:      10,
		Separator:    " │",
		Style:        core.Style{Fg: core.Palette(245)},
		CurrentStyle: core.Style{Fg: core.Palette(39), Bold: true},
	})
	if ln.HeightFor(0) != 4 || ln.HeightFor(40) != 4 {
		t.Fatalf("height %d/%d", ln.HeightFor(0), ln.HeightFor(40))
	}
	w, h := ln.measure(ln.Node, 0)
	if w != 4 || h != 4 {
		t.Fatalf("measure %d,%d", w, h)
	}
	buf, lines := renderNodeLines(ln.Node, 6, 4)
	want := []string{"   8 │", "   9 │", "  10 │", "  11 │"}
	for i, w := range want {
		if lines[i] != w {
			t.Fatalf("line %d = %q want %q", i, lines[i], w)
		}
	}
	// Row 2 is current line 10: styled with CurrentStyle, others with Style.
	if !buf.Cells[2*6].Style.Bold || buf.Cells[2*6].Style.Fg != core.Palette(39) {
		t.Fatalf("current row style %+v", buf.Cells[2*6].Style)
	}
	if buf.Cells[0].Style.Bold || buf.Cells[0].Style.Fg != core.Palette(245) {
		t.Fatalf("normal row style %+v", buf.Cells[0].Style)
	}
	ln.SetCount(2)
	ln.SetStart(98)
	ln.SetCurrent(99)
	if ln.HeightFor(0) != 2 {
		t.Fatalf("height after SetCount %d", ln.HeightFor(0))
	}
	_, lines = renderNodeLines(ln.Node, 6, 2)
	if !strings.Contains(lines[0], " 98") || !strings.Contains(lines[1], " 99") {
		t.Fatalf("rendered %q", lines)
	}
}

func TestLineNumberDefaults(t *testing.T) {
	ln := NewLineNumber("ln", LineNumberOptions{Count: 3})
	if ln.Start != 1 || ln.Separator != " " {
		t.Fatalf("defaults start=%d sep=%q", ln.Start, ln.Separator)
	}
	_, lines := renderNodeLines(ln.Node, 2, 3)
	if strings.TrimRight(lines[0], " ") != "1" || strings.TrimRight(lines[2], " ") != "3" {
		t.Fatalf("lines %q", lines)
	}
}
