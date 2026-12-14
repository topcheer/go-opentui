// Package snapshot renders go-opentui trees to a deterministic text format and
// compares them against golden files. It is intended for visual regression
// tests of widgets and whole frames.
package snapshot

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/topcheer/go-opentui/opentui"
	"github.com/topcheer/go-opentui/textutil"
)

// Capture renders a single frame of a tree built by setup on a tcell
// SimulationScreen and returns its serialized form.
func Capture(width, height int, setup func(app *opentui.App)) (string, error) {
	if width <= 0 || height <= 0 {
		return "", fmt.Errorf("snapshot: invalid size %dx%d", width, height)
	}
	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		return "", err
	}
	defer sim.Fini()
	sim.SetSize(width, height)
	app := opentui.New(opentui.Options{Screen: sim})
	if setup != nil {
		setup(app)
	}
	app.RenderFrame()
	cells, w, h := sim.GetContents()
	return Serialize(cells, w, h), nil
}

// Serialize converts a cell grid into a readable golden format. Text rows are
// followed by an optional style line listing non-default style runs:
//
//	go-opentui snapshot 20x3
//	00|hello               |
//	00~ 0-5 fg=#ffffff bg=#000000 bold
//	01|                      |
func Serialize(cells []tcell.SimCell, width, height int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "go-opentui snapshot %dx%d\n", width, height)
	if width <= 0 || height <= 0 {
		return b.String()
	}
	for y := 0; y < height; y++ {
		row := cells[y*width : (y+1)*width]
		fmt.Fprintf(&b, "%02d|%s|\n", y, rowText(row, width))
		spans := styleSpans(row, width)
		if len(spans) > 0 {
			fmt.Fprintf(&b, "%02d~ %s\n", y, strings.Join(spans, "; "))
		}
	}
	return b.String()
}

func rowText(row []tcell.SimCell, width int) string {
	var b strings.Builder
	used := 0
	for x := 0; x < width; x++ {
		s := cellString(row[x])
		rw := textutil.Width(s)
		if rw <= 0 {
			rw = 1
		}
		if rw > width-x {
			rw = width - x
		}
		b.WriteString(s)
		used += rw
		x += rw - 1
	}
	if used < width {
		b.WriteString(strings.Repeat(" ", width-used))
	}
	return b.String()
}

func cellString(c tcell.SimCell) string {
	if len(c.Runes) > 0 {
		return string(c.Runes)
	}
	if len(c.Bytes) > 0 {
		return string(c.Bytes)
	}
	return " "
}

func styleSpans(row []tcell.SimCell, width int) []string {
	effective := make([]string, width)
	for x := 0; x < width; {
		key := styleString(row[x].Style)
		rw := textutil.Width(cellString(row[x]))
		if rw <= 0 {
			rw = 1
		}
		if rw > width-x {
			rw = width - x
		}
		for k := 0; k < rw; k++ {
			effective[x+k] = key
		}
		x += rw
	}
	def := styleString(tcell.StyleDefault)
	var spans []string
	for x := 0; x < width; {
		key := effective[x]
		end := x + 1
		for end < width && effective[end] == key {
			end++
		}
		if key != def {
			spans = append(spans, fmt.Sprintf("%d-%d %s", x, end, key))
		}
		x = end
	}
	return spans
}

func styleString(st tcell.Style) string {
	fg, bg, attrs := st.Decompose()
	parts := []string{"fg=" + colorString(fg), "bg=" + colorString(bg)}
	for _, attr := range []struct {
		mask tcell.AttrMask
		name string
	}{
		{tcell.AttrBold, "bold"},
		{tcell.AttrDim, "dim"},
		{tcell.AttrItalic, "italic"},
		{tcell.AttrUnderline, "underline"},
		{tcell.AttrReverse, "reverse"},
		{tcell.AttrBlink, "blink"},
		{tcell.AttrStrikeThrough, "strike"},
	} {
		if attrs&attr.mask != 0 {
			parts = append(parts, attr.name)
		}
	}
	return strings.Join(parts, " ")
}

func colorString(c tcell.Color) string {
	if !c.Valid() {
		if s := c.String(); s != "" {
			return s
		}
		return "none"
	}
	if h := c.Hex(); h >= 0 {
		return fmt.Sprintf("#%06x", h)
	}
	return c.String()
}

// Assert compares got with testdata/<name>.golden. When update is true the
// golden file is (re)written instead; the test still fails if the file cannot
// be written.
func Assert(t testing.TB, name, got string, update bool) {
	t.Helper()
	path := filepath.Join("testdata", name+".golden")
	if update {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("snapshot: create golden dir: %v", err)
		}
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatalf("snapshot: write golden %s: %v", path, err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		t.Fatalf("snapshot: missing golden %s (run tests with -update)", path)
	}
	if err != nil {
		t.Fatalf("snapshot: read golden %s: %v", path, err)
	}
	if string(want) == got {
		return
	}
	t.Errorf("snapshot %q does not match %s; run tests with -update to accept:\n%s", name, path, Diff(string(want), got))
}

// Diff renders a readable line diff between want and got.
func Diff(want, got string) string {
	a := splitLines(want)
	b := splitLines(got)
	n, m := len(a), len(b)
	dp := make([][]int, n+1)
	for i := range dp {
		dp[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if a[i] == b[j] {
				dp[i][j] = dp[i+1][j+1] + 1
			} else if dp[i+1][j] >= dp[i][j+1] {
				dp[i][j] = dp[i+1][j]
			} else {
				dp[i][j] = dp[i][j+1]
			}
		}
	}
	var out []string
	i, j := 0, 0
	for i < n && j < m {
		switch {
		case a[i] == b[j]:
			out = append(out, "  "+a[i])
			i++
			j++
		case dp[i+1][j] >= dp[i][j+1]:
			out = append(out, "- "+a[i])
			i++
		default:
			out = append(out, "+ "+b[j])
			j++
		}
	}
	for ; i < n; i++ {
		out = append(out, "- "+a[i])
	}
	for ; j < m; j++ {
		out = append(out, "+ "+b[j])
	}
	const maxLines = 200
	if len(out) > maxLines {
		extra := len(out) - maxLines
		out = append(out[:maxLines], fmt.Sprintf("... (%d more diff lines)", extra))
	}
	return "--- want\n+++ got\n" + strings.Join(out, "\n")
}

func splitLines(s string) []string {
	s = strings.TrimSuffix(s, "\n")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}
