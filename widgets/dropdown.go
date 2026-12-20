package widgets

import (
	"github.com/topcheer/go-opentui/core"
	"github.com/topcheer/go-opentui/layout"
)

// DropdownAlign controls which edge of the open panel lines up with the
// anchor. Left lines up the left edges (a trigger at the left of a sidebar);
// Right lines up the right edges (a trigger near the right screen edge).
type DropdownAlign int

const (
	DropdownAlignLeft DropdownAlign = iota
	DropdownAlignRight
)

// DropdownOptions configures a Dropdown.
type DropdownOptions struct {
	ID    string
	Items []SelectItem
	// Width is the panel width in cells. Zero sizes the panel to the anchor's
	// width (never narrower than MinWidth).
	Width    int
	MinWidth int
	// MaxVisible bounds the rendered rows before the list windows; zero is 8.
	MaxVisible int
	Align      DropdownAlign
	// SelectedIndex is the row highlighted when the dropdown opens.
	SelectedIndex int

	Style         core.Style
	BorderStyle   core.Style
	SelectedStyle core.Style
	HoverStyle    core.Style
	Description   core.Style

	// OnSelect runs after the panel closed for a chosen item.
	OnSelect func(item SelectItem, index int)
	// OnClose runs once per close, whether by pick, Esc, Tab or outside click.
	OnClose func()
}

// Dropdown is a true floating dropdown: a bordered list positioned under (or
// above) an anchor node, pushed as a modal layer. The list is a Select, so
// keyboard, wheel and mouse navigation match every other list in the app.
//
// Root fills the layer and only exists to catch outside clicks; Panel is
// absolutely positioned from the anchor's bounds on every layout pass, so the
// panel follows the anchor across resizes.
type Dropdown struct {
	Root   *core.Node
	Panel  *core.Node
	Select *Select
	Anchor *core.Node

	opts   DropdownOptions
	closed bool
}

// NewDropdown builds the tree. Call Open with the anchor, then push Root onto
// the app's layer stack (opentui.App.ShowDropdown does both).
func NewDropdown(opts DropdownOptions) *Dropdown {
	if opts.ID == "" {
		opts.ID = "dropdown"
	}
	if opts.MinWidth <= 0 {
		opts.MinWidth = 24
	}
	if opts.MaxVisible <= 0 {
		opts.MaxVisible = 8
	}
	if opts.Style.Bg.IsDefault() {
		opts.Style.Bg = core.Palette(236)
	}
	if opts.Style.Fg.IsDefault() {
		opts.Style.Fg = core.Palette(252)
	}
	if opts.BorderStyle.Fg.IsDefault() {
		opts.BorderStyle.Fg = opts.Style.Fg
	}
	d := &Dropdown{opts: opts, closed: true}

	d.Root = core.NewNode(opts.ID + ".root")
	d.Root.Style.Width = core.Percent(100)
	d.Root.Style.Height = core.Percent(100)
	d.Root.AcceptsMouse = true
	d.Root.EventFunc = d.backdropEvent
	d.Root.KeyFunc = d.rootKey
	d.Root.OnLayoutFunc = d.onLayout

	d.Panel = NewBox(opts.ID+".panel", BoxOptions{Style: opts.Style, Border: true, BorderStyle: opts.BorderStyle})
	d.Panel.Style.Position = core.PositionAbsolute
	d.Panel.Style.Direction = core.Column
	d.Panel.EventFunc = consumeMouse

	style := opts.Style
	style.Bg = core.ColorDefault
	d.Select = NewSelect(opts.ID+".select", SelectOptions{
		Items:         opts.Items,
		Style:         style,
		SelectedStyle: opts.SelectedStyle,
		HoverStyle:    opts.HoverStyle,
		Description:   opts.Description,
		Padding:       core.Symmetric(0, 1),
		MaxVisible:    opts.MaxVisible,
		OnSelect: func(item SelectItem, index int) {
			d.Close()
			if d.opts.OnSelect != nil {
				d.opts.OnSelect(item, index)
			}
		},
	})
	d.Select.Node.Style.FlexShrink = 0
	if opts.SelectedIndex > 0 && opts.SelectedIndex < len(opts.Items) {
		d.Select.SetSelected(opts.SelectedIndex)
	}
	d.Panel.AddChild(d.Select.Node)
	d.Root.AddChild(d.Panel)
	return d
}

// SetItems replaces the list and re-windows it around the first row.
func (d *Dropdown) SetItems(items []SelectItem) { d.Select.SetItems(items) }

// IsOpen reports whether Root is attached to a parent.
func (d *Dropdown) IsOpen() bool { return !d.closed && d.Root.ParentNode != nil }

// Open attaches the dropdown to anchor and positions the panel from the
// anchor's current bounds. screenW/screenH are the layer's extents; zero
// values skip the initial placement (the first layout pass positions it).
func (d *Dropdown) Open(anchor *core.Node, screenW, screenH int) {
	d.Anchor = anchor
	d.closed = false
	if screenW > 0 && screenH > 0 {
		var bounds core.Rect
		if anchor != nil {
			bounds = anchor.Bounds
		}
		d.Place(bounds, core.Rect{W: screenW, H: screenH})
	}
}

// Close detaches the layer root. The app reconciles its layer stack and
// restores focus; OnClose runs once.
func (d *Dropdown) Close() {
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

// PanelHeight reports the panel's height in cells for the current row window
// (rows plus the border).
func (d *Dropdown) PanelHeight() int { return d.Select.VisibleRows() + 2 }

func (d *Dropdown) panelWidth(anchorW int) int {
	if d.opts.Width > 0 {
		return d.opts.Width
	}
	if anchorW < d.opts.MinWidth {
		return d.opts.MinWidth
	}
	return anchorW
}

// Place computes the panel rectangle for an anchor inside screen and applies
// it: below the anchor, flipped above when the screen bottom is too close,
// shrunk to the available rows when neither fits, and clamped horizontally.
func (d *Dropdown) Place(anchor, screen core.Rect) core.Rect {
	w := d.panelWidth(anchor.W)
	if screen.W > 0 && w > screen.W {
		w = screen.W
	}
	left := anchor.X
	if d.opts.Align == DropdownAlignRight {
		left = anchor.X + anchor.W - w
	}
	if screen.W > 0 && left+w > screen.X+screen.W {
		left = screen.X + screen.W - w
	}
	if left < screen.X {
		left = screen.X
	}

	// Keep the configured window unless the screen forces fewer rows.
	d.Select.SetMaxVisible(d.opts.MaxVisible)
	need := d.PanelHeight()
	top := anchor.Y + anchor.H
	if screen.H > 0 && top+need > screen.Y+screen.H && anchor.Y-need >= screen.Y {
		top = anchor.Y - need
	}
	if screen.H > 0 {
		if avail := screen.Y + screen.H - top - 2; avail < d.Select.VisibleRows() {
			if avail < 1 {
				avail = 1
			}
			d.Select.SetMaxVisible(avail)
			need = d.PanelHeight()
		}
		if top+need > screen.Y+screen.H {
			top = screen.Y + screen.H - need
		}
		if top < screen.Y {
			top = screen.Y
		}
	}
	rect := core.Rect{X: left, Y: top, W: w, H: need}
	d.apply(rect, screen)
	return rect
}

// apply stores rect (screen coordinates) as the panel's absolute offsets
// inside Root, whose bounds are origin.
func (d *Dropdown) apply(rect core.Rect, origin core.Rect) {
	d.Panel.Style.Left = core.Px(rect.X - origin.X)
	d.Panel.Style.Top = core.Px(rect.Y - origin.Y)
	d.Panel.Style.Width = core.Px(rect.W)
	d.Panel.Style.Height = core.Px(rect.H)
	d.Panel.Style.MaxWidth = core.Px(origin.W)
	d.Panel.Style.MaxHeight = core.Px(origin.H)
}

// onLayout re-anchors the panel once Root has its real bounds, so the panel
// tracks the anchor through resizes and is correct even when Open ran before
// the anchor was ever laid out.
func (d *Dropdown) onLayout(*core.Node) {
	if d.Anchor == nil {
		return
	}
	screen := d.Root.Bounds
	rect := d.Place(d.Anchor.Bounds, screen)
	// The layout pass positioned Panel from its previous offsets; lay it out
	// again at the final rectangle so this frame is already correct.
	d.apply(rect, screen)
	layout.Place(d.Panel, core.Rect{X: rect.X, Y: rect.Y, W: rect.W, H: rect.H})
}

func (d *Dropdown) backdropEvent(n *core.Node, ev *core.Event) bool {
	if ev.Type != core.EventMouse {
		return false
	}
	switch ev.Mouse.Action {
	case core.MouseClick:
		d.Close()
		return true
	case core.MouseDown, core.MouseUp, core.MouseScroll:
		return true
	}
	return false
}

func (d *Dropdown) rootKey(n *core.Node, ev *core.KeyEvent) bool {
	switch ev.Key {
	case core.KeyEsc, core.KeyTab:
		d.Close()
		return true
	}
	return false
}
