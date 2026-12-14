package widgets

import (
	"fmt"
	"math"
	"strings"

	"github.com/topcheer/go-opentui/core"
	"github.com/topcheer/go-opentui/textutil"
)

// MeterOptions configures a one-line progress/usage bar. Value is clamped to
// 0..1. Label sits left of the bar; Text (or an automatic percentage when
// ShowPercent is set) sits right.
type MeterOptions struct {
	Value       float64
	Label       string
	Text        string
	ShowPercent bool
	Style       core.Style
	FillStyle   core.Style
	TrackStyle  core.Style
	FillChar    rune
	EmptyChar   rune
}

// Meter is a compact single-row bar for context usage, token budgets, or
// progress. Call SetValue/SetLabel/SetText to update it in place.
type Meter struct {
	Node *core.Node

	Value       float64
	Label       string
	Text        string
	ShowPercent bool
	Style       core.Style
	FillStyle   core.Style
	TrackStyle  core.Style
	FillChar    rune
	EmptyChar   rune
}

func NewMeter(id string, opts MeterOptions) *Meter {
	if opts.FillChar == 0 {
		opts.FillChar = '█'
	}
	if opts.EmptyChar == 0 {
		opts.EmptyChar = '░'
	}
	m := &Meter{
		Node:        core.NewNode(id),
		Value:       clampMeter(opts.Value),
		Label:       opts.Label,
		Text:        opts.Text,
		ShowPercent: opts.ShowPercent,
		Style:       opts.Style,
		FillStyle:   opts.FillStyle,
		TrackStyle:  opts.TrackStyle,
		FillChar:    opts.FillChar,
		EmptyChar:   opts.EmptyChar,
	}
	m.Node.Style.Height = core.Px(1)
	m.Node.Style.FlexShrink = 0
	m.Node.DrawFunc = m.draw
	return m
}

func (m *Meter) SetValue(v float64) {
	v = clampMeter(v)
	if v == m.Value {
		return
	}
	m.Value = v
	m.Node.MarkDirty()
}

func (m *Meter) SetLabel(s string) {
	if s == m.Label {
		return
	}
	m.Label = s
	m.Node.MarkDirty()
}

func (m *Meter) SetText(s string) {
	if s == m.Text {
		return
	}
	m.Text = s
	m.Node.MarkDirty()
}

func (m *Meter) HeightFor(width int) int { return 1 }

func (m *Meter) draw(n *core.Node, ctx *core.DrawContext) {
	if n.Bounds.W <= 0 || n.Bounds.H <= 0 {
		return
	}
	base := m.Style
	if !base.Bg.IsDefault() {
		ctx.Fill(n.Bounds, core.Style{Bg: base.Bg})
	}
	right := n.Bounds.Right()
	y := n.Bounds.Y
	x := n.Bounds.X

	suffix := ""
	if m.Text != "" {
		suffix = " " + m.Text
	} else if m.ShowPercent {
		suffix = fmt.Sprintf(" %d%%", int(math.Round(clampMeter(m.Value)*100)))
	}
	suffixW := textutil.Width(suffix)
	label := m.Label
	if label != "" {
		maxLabel := right - x - 2 - 3 - suffixW
		if maxLabel < 0 {
			maxLabel = 0
		}
		if textutil.Width(label) > maxLabel {
			label = textutil.Truncate(label, maxLabel, "\u2026")
		}
		lw := textutil.Width(label)
		if lw > 0 && lw <= right-x {
			ctx.Text(x, y, label, base, "")
			x += lw
			if x < right {
				ctx.Text(x, y, " ", base, "")
				x++
			}
		}
	}
	if x >= right {
		return
	}
	rem := right - x
	if rem < suffixW+2+1 {
		suffix = ""
		suffixW = 0
	}
	barW := rem - 2 - suffixW
	if barW < 1 {
		m.drawBar(ctx, x, y, rem, base)
		return
	}
	track := m.TrackStyle
	if !styleSet(track) {
		track = base
		track.Dim = true
	}
	ctx.Text(x, y, "[", track, "")
	m.drawBar(ctx, x+1, y, barW, base)
	ctx.Text(x+1+barW, y, "]", track, "")
	if suffix != "" {
		sx := x + 2 + barW
		if textutil.Width(suffix) <= right-sx {
			ctx.Text(sx, y, suffix, base, "")
		}
	}
}

func (m *Meter) drawBar(ctx *core.DrawContext, x, y, width int, base core.Style) {
	if width <= 0 {
		return
	}
	fill := m.FillStyle
	if !styleSet(fill) {
		fill = base
		fill.Bold = true
	}
	track := m.TrackStyle
	if !styleSet(track) {
		track = base
		track.Dim = true
	}
	fillW := int(math.Round(clampMeter(m.Value) * float64(width)))
	if fillW < 0 {
		fillW = 0
	}
	if fillW > width {
		fillW = width
	}
	if fillW > 0 {
		ctx.Text(x, y, strings.Repeat(string(m.FillChar), fillW), fill, "")
	}
	if fillW < width {
		ctx.Text(x+fillW, y, strings.Repeat(string(m.EmptyChar), width-fillW), track, "")
	}
}

func clampMeter(v float64) float64 {
	if math.IsNaN(v) || v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
