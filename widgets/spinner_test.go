package widgets

import (
	"strings"
	"testing"

	"github.com/topcheer/go-opentui/core"
)

func TestSpinnerFramesLabelAndHeight(t *testing.T) {
	sp := NewSpinner("sp", SpinnerOptions{
		Frames:     []string{"|", "/", "-", "\\"},
		Label:      "Loading",
		Style:      core.Style{Fg: core.Palette(75)},
		LabelStyle: core.Style{Fg: core.Palette(252), Bold: true},
	})
	if len(sp.Frames) != 4 || sp.Frame() != 0 {
		t.Fatalf("frames %d frame %d", len(sp.Frames), sp.Frame())
	}
	if sp.HeightFor(20) != 1 {
		t.Fatalf("height %d", sp.HeightFor(20))
	}
	_, lines := renderNodeLines(sp.Node, 14, 1)
	if strings.TrimRight(lines[0], " ") != "| Loading" {
		t.Fatalf("line %q", lines[0])
	}
	if !sp.Advance() || sp.Frame() != 1 {
		t.Fatalf("advance frame %d", sp.Frame())
	}
	_, lines = renderNodeLines(sp.Node, 14, 1)
	if strings.TrimRight(lines[0], " ") != "/ Loading" {
		t.Fatalf("line after advance %q", lines[0])
	}
	sp.SetFrame(9)
	if sp.Frame() != 1 {
		t.Fatalf("wrapped frame %d", sp.Frame())
	}
	sp.SetFrame(-1)
	if sp.Frame() != 3 {
		t.Fatalf("negative frame %d", sp.Frame())
	}
	// Narrow bounds truncate the label without overflowing.
	_, lines = renderNodeLines(sp.Node, 4, 1)
	if got := strings.TrimRight(lines[0], " "); got != "\\ Lo" {
		t.Fatalf("narrow line %q", got)
	}
}

func TestSpinnerDefaultsAndSingleFrame(t *testing.T) {
	sp := NewSpinner("sp", SpinnerOptions{})
	if len(sp.Frames) != len(DefaultSpinnerFrames()) || sp.Interval != DefaultSpinnerInterval {
		t.Fatalf("defaults frames=%d interval=%v", len(sp.Frames), sp.Interval)
	}
	if !sp.Advance() || sp.Frame() != 1 {
		t.Fatalf("default advance frame %d", sp.Frame())
	}
	single := NewSpinner("one", SpinnerOptions{Frames: []string{"x"}})
	if single.Advance() || single.Frame() != 0 {
		t.Fatalf("single frame advanced: %d", single.Frame())
	}
	// Measure caps at available width (no label means natural width 1).
	if w, h := sp.measure(sp.Node, 3); w != 1 || h != 1 {
		t.Fatalf("measure %dx%d", w, h)
	}
	sp.Label = "hello"
	if w, h := sp.measure(sp.Node, 3); w != 3 || h != 1 {
		t.Fatalf("measure with label %dx%d", w, h)
	}
}
