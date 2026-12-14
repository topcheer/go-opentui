package widgets

import (
	"time"

	"github.com/topcheer/go-opentui/core"
	"github.com/topcheer/go-opentui/textutil"
)

// SpinnerOptions configures a one-line spinner. Frames defaults to a braille
// cycle and Label is shown after the frame separated by one space. Style applies
// to the frame; LabelStyle defaults to Style.
type SpinnerOptions struct {
	Frames     []string
	Interval   time.Duration
	Style      core.Style
	Label      string
	LabelStyle core.Style
	Frame      int
}

// DefaultSpinnerInterval is the suggested animation interval for Spinner. The
// Spinner itself is passive; drive it with App.AddTicker so the app only wakes
// (and renders) while the spinner is visible.
const DefaultSpinnerInterval = 100 * time.Millisecond

// DefaultSpinnerFrames returns a fresh copy of the default braille frames.
func DefaultSpinnerFrames() []string {
	return []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
}

// Spinner renders an advancing frame plus optional label. Call Advance from an
// App ticker; Advance marks the node dirty, so RequestRender happens through the
// normal dirty path.
type Spinner struct {
	Node       *core.Node
	Frames     []string
	Style      core.Style
	Label      string
	LabelStyle core.Style
	Interval   time.Duration

	frame int
}

func NewSpinner(id string, opts SpinnerOptions) *Spinner {
	frames := opts.Frames
	if len(frames) == 0 {
		frames = DefaultSpinnerFrames()
	} else {
		frames = append([]string(nil), frames...)
	}
	interval := opts.Interval
	if interval <= 0 {
		interval = DefaultSpinnerInterval
	}
	sp := &Spinner{
		Node:       core.NewNode(id),
		Frames:     frames,
		Style:      opts.Style,
		Label:      opts.Label,
		LabelStyle: opts.LabelStyle,
		Interval:   interval,
		frame:      opts.Frame,
	}
	sp.setFrameIndex(opts.Frame)
	sp.Node.MeasureFunc = sp.measure
	sp.Node.DrawFunc = sp.draw
	return sp
}

func (s *Spinner) setFrameIndex(i int) {
	n := len(s.Frames)
	if n == 0 {
		s.frame = 0
		return
	}
	s.frame = ((i % n) + n) % n
}

// Frame returns the current frame index.
func (s *Spinner) Frame() int {
	return s.frame
}

// SetFrame selects a frame index (wrapping in both directions).
func (s *Spinner) SetFrame(i int) {
	if len(s.Frames) == 0 {
		return
	}
	next := ((i % len(s.Frames)) + len(s.Frames)) % len(s.Frames)
	if next == s.frame {
		return
	}
	s.frame = next
	s.Node.MarkDirty()
}

// Advance moves to the next frame and returns true when the displayed frame
// changed. A single-frame spinner returns false.
func (s *Spinner) Advance() bool {
	if len(s.Frames) <= 1 {
		return false
	}
	s.frame = (s.frame + 1) % len(s.Frames)
	s.Node.MarkDirty()
	return true
}

// HeightFor returns the fixed spinner height: one line.
func (s *Spinner) HeightFor(width int) int {
	return 1
}

func (s *Spinner) labelStyle(base core.Style) core.Style {
	if !styleSet(s.LabelStyle) {
		return base
	}
	return applyStyle(base, s.LabelStyle)
}

func (s *Spinner) naturalWidth() int {
	frameW := 0
	if len(s.Frames) > 0 {
		frameW = textutil.Width(s.Frames[s.frame])
	}
	if s.Label == "" {
		return frameW
	}
	return frameW + 1 + textutil.Width(s.Label)
}

func (s *Spinner) measure(n *core.Node, availW int) (int, int) {
	w := s.naturalWidth()
	if availW > 0 && w > availW {
		w = availW
	}
	return w, 1
}

func (s *Spinner) draw(n *core.Node, ctx *core.DrawContext) {
	if n.Bounds.W <= 0 || n.Bounds.H <= 0 {
		return
	}
	if !s.Style.Bg.IsDefault() {
		ctx.Fill(n.Bounds, core.Style{Bg: s.Style.Bg})
	}
	x := n.Bounds.X
	maxX := n.Bounds.Right()
	frame := ""
	if len(s.Frames) > 0 {
		frame = s.Frames[s.frame]
	}
	if frame != "" && x < maxX {
		ctx.Text(x, n.Bounds.Y, textutil.Truncate(frame, maxX-x, ""), s.Style, "")
		x += textutil.Width(frame)
	}
	if s.Label != "" {
		label := s.Label
		if x < maxX {
			ctx.Text(x, n.Bounds.Y, " ", s.Style, "")
			x++
		}
		if x < maxX {
			ctx.Text(x, n.Bounds.Y, textutil.Truncate(label, maxX-x, ""), s.labelStyle(s.Style), "")
		}
	}
}
