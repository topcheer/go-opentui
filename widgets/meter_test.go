package widgets

import (
	"strings"
	"testing"

	"github.com/topcheer/go-opentui/core"
)

func TestMeterRendersFillPercentAndUpdates(t *testing.T) {
	m := NewMeter("m", MeterOptions{
		Value:       0.5,
		Label:       "ctx",
		ShowPercent: true,
		FillChar:    '#',
		EmptyChar:   '.',
		Style:       core.Style{Fg: core.Palette(252)},
		FillStyle:   core.Style{Fg: core.Palette(75)},
	})
	if got := m.HeightFor(10); got != 1 {
		t.Fatalf("HeightFor = %d want 1", got)
	}
	_, lines := renderNodeLines(m.Node, 24, 1)
	line := strings.TrimRight(lines[0], " ")
	if !strings.HasPrefix(line, "ctx [") || !strings.HasSuffix(line, "] 50%") {
		t.Fatalf("line = %q", line)
	}
	if strings.Count(line, "#") == 0 || strings.Count(line, ".") == 0 {
		t.Fatalf("expected filled and empty bar cells: %q", line)
	}

	m.SetValue(1.5)
	_, lines = renderNodeLines(m.Node, 24, 1)
	line = strings.TrimRight(lines[0], " ")
	if !strings.HasSuffix(line, "] 100%") || strings.Contains(line, ".") {
		t.Fatalf("full meter line = %q", line)
	}
	m.SetValue(-1)
	_, lines = renderNodeLines(m.Node, 24, 1)
	line = strings.TrimRight(lines[0], " ")
	if !strings.HasSuffix(line, "] 0%") || strings.Contains(line, "#") {
		t.Fatalf("empty meter line = %q", line)
	}

	m.SetValue(0.25)
	m.SetText("12k/128k")
	_, lines = renderNodeLines(m.Node, 30, 1)
	line = strings.TrimRight(lines[0], " ")
	if !strings.HasSuffix(line, "] 12k/128k") || strings.Contains(line, "%") {
		t.Fatalf("custom text line = %q", line)
	}
}

func TestMeterCJKLabelAndVeryNarrowWidth(t *testing.T) {
	m := NewMeter("m", MeterOptions{
		Value:       0.4,
		Label:       "上下文",
		ShowPercent: true,
	})
	_, lines := renderNodeLines(m.Node, 20, 1)
	line := strings.TrimRight(lines[0], " ")
	if len([]rune(line)) > 20 {
		t.Fatalf("line overflows width 20: %q width=%d", line, len([]rune(line)))
	}
	if !strings.HasSuffix(line, "] 40%") {
		t.Fatalf("width 20 line = %q", line)
	}

	_, lines = renderNodeLines(m.Node, 4, 1)
	line = strings.TrimRight(lines[0], " ")
	if len([]rune(line)) > 4 {
		t.Fatalf("narrow line overflows width 4: %q", line)
	}

	// A label that cannot fit is truncated with the ellipsis escape rather
	// than pushing the bar out of bounds.
	m2 := NewMeter("m2", MeterOptions{Value: 0.5, Label: "very long label", ShowPercent: true})
	_, lines = renderNodeLines(m2.Node, 14, 1)
	line = strings.TrimRight(lines[0], " ")
	if len([]rune(line)) > 14 {
		t.Fatalf("truncated label overflows width 14: %q", line)
	}
	if !strings.Contains(line, "\u2026") {
		t.Fatalf("expected ellipsis in truncated label: %q", line)
	}
}
