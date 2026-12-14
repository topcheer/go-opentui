package widgets

import (
	"strings"

	"github.com/topcheer/go-opentui/core"
	"github.com/topcheer/go-opentui/textutil"
)

// ToastOptions configures a compact notification card. Style defaults to light
// text on a dark panel; MaxWidth bounds the card width (default 48); Padding is
// added inside the border (default one cell left/right).
type ToastOptions struct {
	ID          string
	Message     string
	Style       core.Style
	BorderStyle core.Style
	MaxWidth    int
	Padding     core.Insets
	OnDismiss   func()
}

// Toast is a click-to-dismiss bordered message card. App.ShowToast manages
// placement, stacking, and auto-dismiss; the widget also works standalone. The
// whole card is clickable and Dismiss is idempotent.
type Toast struct {
	Root    *core.Node
	Text    *Text
	Message string

	dismissed bool
	onDismiss func()
}

func NewToast(opts ToastOptions) *Toast {
	style := opts.Style
	if style.Fg.IsDefault() && style.Bg.IsDefault() {
		style.Fg = core.Palette(252)
		style.Bg = core.Palette(236)
	}
	maxWidth := opts.MaxWidth
	if maxWidth <= 0 {
		maxWidth = 48
	}
	pad := opts.Padding
	if pad == (core.Insets{}) {
		pad = core.Symmetric(0, 1)
	}
	t := &Toast{Message: opts.Message, onDismiss: opts.OnDismiss}
	root := NewBox(opts.ID+".box", BoxOptions{
		Style:       style,
		Border:      true,
		BorderStyle: opts.BorderStyle,
	})
	// NewBox reserved one cell per side for the border; add the inner padding.
	root.Style.Padding.Top += pad.Top
	root.Style.Padding.Right += pad.Right
	root.Style.Padding.Bottom += pad.Bottom
	root.Style.Padding.Left += pad.Left
	root.Style.Direction = core.Column
	root.Style.FlexShrink = 0

	padH := root.Style.Padding.Horizontal()
	innerMax := max(4, maxWidth-padH)
	natural := 0
	for _, line := range strings.Split(opts.Message, "\n") {
		natural = max(natural, textutil.Width(line))
	}
	innerW := min(max(1, natural), innerMax)
	root.Style.Width = core.Px(innerW + padH)

	textStyle := style
	t.Text = NewText(opts.ID+".text", TextOptions{
		Text:  opts.Message,
		Style: textStyle,
		Wrap:  textutil.WrapWord,
	})
	t.Text.Node.Style.Width = core.Px(innerW)
	root.AddChild(t.Text.Node)
	root.AcceptsMouse = true
	root.EventFunc = func(n *core.Node, ev *core.Event) bool {
		if ev != nil && ev.Type == core.EventMouse && ev.Mouse.Action == core.MouseClick && ev.Mouse.Button == core.ButtonLeft {
			t.Dismiss()
			return true
		}
		return false
	}
	t.Root = root
	return t
}

// Dismiss hides the toast and runs OnDismiss once.
func (t *Toast) Dismiss() {
	if t == nil || t.dismissed {
		return
	}
	t.dismissed = true
	if t.Root != nil {
		t.Root.Visible = false
		t.Root.MarkDirty()
	}
	if t.onDismiss != nil {
		t.onDismiss()
	}
}

// Dismissed reports whether Dismiss has already run.
func (t *Toast) Dismissed() bool {
	return t == nil || t.dismissed
}
