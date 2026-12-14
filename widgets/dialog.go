package widgets

import "github.com/topcheer/go-opentui/core"

type DialogOptions struct {
	ID          string
	Title       string
	Width       int
	Style       core.Style
	BorderStyle core.Style
	// ScrollBody wraps Body in a ScrollBox with a scrollbar so tall dialog
	// content scrolls with the wheel instead of being clipped by the card's
	// max height.
	ScrollBody bool
	OnClose    func()
}

type Dialog struct {
	Root        *core.Node
	Card        *core.Node
	Header      *core.Node
	Body        *core.Node
	Footer      *core.Node
	Scroll      *ScrollBox
	Title       *Text
	CloseButton *Button

	opts   DialogOptions
	closed bool
}

func NewDialog(opts DialogOptions) *Dialog {
	if opts.Width <= 0 {
		opts.Width = 60
	}
	if opts.Style.Bg.IsDefault() {
		opts.Style.Bg = core.Palette(236)
	}
	if opts.Style.Fg.IsDefault() {
		opts.Style.Fg = core.Palette(252)
	}
	d := &Dialog{opts: opts}

	d.Root = core.NewNode(opts.ID + ".root")
	d.Root.Style.Width = core.Percent(100)
	d.Root.Style.Height = core.Percent(100)
	d.Root.Style.Direction = core.Column
	d.Root.Style.Justify = core.JustifyCenter
	d.Root.Style.AlignItems = core.AlignCenter
	d.Root.Style.Padding = core.Symmetric(2, 2)
	d.Root.AcceptsMouse = true
	d.Root.EventFunc = d.backdropEvent
	d.Root.KeyFunc = d.rootKey

	d.Card = NewBox(opts.ID+".card", BoxOptions{
		Style:       opts.Style,
		Border:      true,
		BorderStyle: opts.BorderStyle,
	})
	d.Card.Style.Width = core.Px(opts.Width)
	d.Card.Style.MaxWidth = core.Percent(100)
	d.Card.Style.MaxHeight = core.Percent(100)
	d.Card.Style.Direction = core.Column
	d.Card.EventFunc = consumeMouse
	d.Card.AllowSelection = true

	d.Header = core.NewNode(opts.ID + ".header")
	d.Header.Style.Direction = core.Row
	d.Header.Style.Justify = core.JustifySpaceBetween
	d.Header.Style.AlignItems = core.AlignCenter
	d.Header.Style.Height = core.Px(1)
	d.Header.Style.FlexShrink = 0
	titleStyle := opts.Style
	titleStyle.Bold = true
	d.Title = NewText(opts.ID+".title", TextOptions{Text: opts.Title, Style: titleStyle, Wrap: 0, Truncate: true})
	d.Title.Node.Style.FlexGrow = 1
	d.CloseButton = NewButton(opts.ID+".close", ButtonOptions{
		Label:   "✕",
		Style:   opts.Style,
		OnClick: d.Close,
	})
	d.Header.AddChild(d.Title.Node)
	d.Header.AddChild(d.CloseButton.Node)
	d.Card.AddChild(d.Header)

	d.Body = core.NewNode(opts.ID + ".body")
	d.Body.Style.Direction = core.Column
	if opts.ScrollBody {
		scroll := NewScrollBox(opts.ID+".scroll", ScrollBoxOptions{
			Background:    core.Style{Bg: opts.Style.Bg},
			ShowScrollbar: true,
		})
		scroll.Node.Style.FlexGrow = 1
		scroll.Node.Style.FlexShrink = 1
		scroll.Node.Style.MinHeight = core.Px(1)
		d.Body.Style.FlexShrink = 0
		scroll.Append(d.Body)
		d.Scroll = scroll
		d.Card.AddChild(scroll.Node)
	} else {
		d.Card.AddChild(d.Body)
	}

	d.Footer = core.NewNode(opts.ID + ".footer")
	d.Footer.Style.Direction = core.Row
	d.Footer.Style.Gap = 2
	d.Footer.Style.Height = core.Px(1)
	d.Footer.Style.FlexShrink = 0
	d.Card.AddChild(d.Footer)

	d.Root.AddChild(d.Card)
	return d
}

func (d *Dialog) SetTitle(s string) {
	d.Title.SetText(s)
}

func (d *Dialog) Close() {
	if d.closed {
		return
	}
	d.closed = true
	if d.Root.ParentNode != nil {
		d.Root.ParentNode.RemoveChild(d.Root)
	}
	if d.opts.OnClose != nil {
		d.opts.OnClose()
	}
}

func (d *Dialog) backdropEvent(n *core.Node, ev *core.Event) bool {
	if ev.Type == core.EventMouse && ev.Mouse.Action == core.MouseClick {
		d.Close()
		return true
	}
	return false
}

func (d *Dialog) rootKey(n *core.Node, ev *core.KeyEvent) bool {
	if ev.Key == core.KeyEsc {
		d.Close()
		return true
	}
	return false
}

func consumeMouse(n *core.Node, ev *core.Event) bool {
	if ev.Type != core.EventMouse {
		return false
	}
	switch ev.Mouse.Action {
	case core.MouseDown, core.MouseUp, core.MouseClick:
		return true
	}
	return false
}
