package widgets

import (
	"testing"

	"github.com/topcheer/go-opentui/core"
	"github.com/topcheer/go-opentui/layout"
)

// dropdownStage builds a screen-sized root with an anchor node positioned by
// margin and the dropdown's layer root on top, laid out at w×h.
func dropdownStage(t *testing.T, d *Dropdown, w, h int, anchorStyle func(*core.Node)) (*core.Node, *core.Node) {
	t.Helper()
	root := core.NewNode("stage")
	root.Style.Direction = core.Column
	root.Style.Width = core.Px(w)
	root.Style.Height = core.Px(h)
	anchor := core.NewNode("anchor")
	anchor.Style.Width = core.Px(10)
	anchor.Style.Height = core.Px(1)
	if anchorStyle != nil {
		anchorStyle(anchor)
	}
	root.AddChild(anchor)
	d.Root.Style.Position = core.PositionAbsolute
	root.AddChild(d.Root)
	layout.Compute(root, w, h)
	d.Open(anchor, w, h)
	layout.Compute(root, w, h)
	return root, anchor
}

func dropdownItems(n int) []SelectItem {
	items := make([]SelectItem, n)
	for i := range items {
		items[i] = SelectItem{ID: "item" + itoa(i), Label: "Item " + itoa(i)}
	}
	return items
}

func TestDropdownOpensBelowAnchorAtAnchorWidth(t *testing.T) {
	d := NewDropdown(DropdownOptions{ID: "dd", Items: dropdownItems(3)})
	defer d.Close()
	_, anchor := dropdownStage(t, d, 80, 24, func(n *core.Node) { n.Style.Margin.Left = 4 })
	if !d.IsOpen() {
		t.Fatal("dropdown should be open")
	}
	if anchor.Bounds.X != 4 || anchor.Bounds.Y != 0 {
		t.Fatalf("anchor bounds %+v", anchor.Bounds)
	}
	// Width 0 → MinWidth (24); height = rows + border.
	want := core.Rect{X: 4, Y: 1, W: 24, H: 5}
	if d.Panel.Bounds != want {
		t.Fatalf("panel bounds %+v, want %+v", d.Panel.Bounds, want)
	}
	// Rows render inside the border and the list fills the panel width.
	got := d.Select.Node.Bounds
	if got.X != 5 || got.Y != 2 || got.W != 22 || got.H != 3 {
		t.Fatalf("select bounds %+v", got)
	}
}

func TestDropdownFlipsAboveWhenBottomIsClose(t *testing.T) {
	d := NewDropdown(DropdownOptions{ID: "dd", Items: dropdownItems(8), Width: 30})
	defer d.Close()
	_, anchor := dropdownStage(t, d, 80, 24, func(n *core.Node) {
		n.Style.Margin.Top = 22
	})
	// 8 rows + border = 10; below would end at 33, so it opens above y=22.
	want := core.Rect{X: 0, Y: 12, W: 30, H: 10}
	if d.Panel.Bounds != want {
		t.Fatalf("panel bounds %+v, want %+v", d.Panel.Bounds, want)
	}
	if anchor.Bounds.Y != 22 {
		t.Fatalf("anchor bounds %+v", anchor.Bounds)
	}
}

func TestDropdownShrinksRowsWhenNeitherSideFits(t *testing.T) {
	// Anchor at the bottom of a 5-row screen with 8 items: no room above or
	// below for the full window, so the list shrinks to the rows that fit.
	d := NewDropdown(DropdownOptions{ID: "dd", Items: dropdownItems(8), Width: 20})
	defer d.Close()
	dropdownStage(t, d, 40, 5, func(n *core.Node) { n.Style.Margin.Top = 4 })
	if d.Panel.Bounds.H != 3 || d.Select.VisibleRows() != 1 {
		t.Fatalf("panel %+v rows %d, want 3-high panel with 1 row", d.Panel.Bounds, d.Select.VisibleRows())
	}
	if d.Panel.Bounds.Y != 2 || d.Panel.Bounds.Bottom() != 5 {
		t.Fatalf("panel not clamped to the screen bottom: %+v", d.Panel.Bounds)
	}
}

func TestDropdownRightAlignAndHorizontalClamp(t *testing.T) {
	d := NewDropdown(DropdownOptions{ID: "dd", Items: dropdownItems(2), Width: 30, Align: DropdownAlignRight})
	defer d.Close()
	dropdownStage(t, d, 80, 24, func(n *core.Node) { n.Style.Margin.Left = 70 })
	// 70 + 10 - 30 = 50 fits; left alignment would have needed clamping to 50 too.
	if d.Panel.Bounds.X != 50 {
		t.Fatalf("right-aligned panel x = %d, want 50", d.Panel.Bounds.X)
	}
	d2 := NewDropdown(DropdownOptions{ID: "dd2", Items: dropdownItems(2), Width: 30})
	defer d2.Close()
	dropdownStage(t, d2, 80, 24, func(n *core.Node) { n.Style.Margin.Left = 72 })
	if d2.Panel.Bounds.X != 50 || d2.Panel.Bounds.W != 30 {
		t.Fatalf("left panel not clamped: %+v", d2.Panel.Bounds)
	}
	// A panel wider than the screen shrinks to the screen.
	d3 := NewDropdown(DropdownOptions{ID: "dd3", Items: dropdownItems(2), Width: 100})
	defer d3.Close()
	dropdownStage(t, d3, 40, 24, nil)
	if d3.Panel.Bounds.W != 40 || d3.Panel.Bounds.X != 0 {
		t.Fatalf("oversized panel not shrunk: %+v", d3.Panel.Bounds)
	}
}

func TestDropdownReanchorsOnResize(t *testing.T) {
	d := NewDropdown(DropdownOptions{ID: "dd", Items: dropdownItems(2), Width: 20})
	defer d.Close()
	root, _ := dropdownStage(t, d, 80, 24, func(n *core.Node) {
		n.Style.Margin.Left = 10
		n.Style.Margin.Top = 3
	})
	if d.Panel.Bounds.X != 10 || d.Panel.Bounds.Y != 4 {
		t.Fatalf("initial panel %+v", d.Panel.Bounds)
	}
	// Move the anchor and shrink the screen: the panel follows on the next
	// layout pass without another Open call.
	for _, c := range root.ChildNodes {
		if c.ID == "anchor" {
			c.Style.Margin.Left = 30
			c.Style.Margin.Top = 20
		}
	}
	layout.Compute(root, 60, 24)
	// Anchor at y=20: the 4-high panel no longer fits below (24 rows), so it
	// flips above; the explicit width survives the re-layout.
	if d.Panel.Bounds != (core.Rect{X: 30, Y: 16, W: 20, H: 4}) {
		t.Fatalf("panel did not follow the anchor/resize: %+v", d.Panel.Bounds)
	}
}

func TestDropdownClosesOnPickOutsideEscAndTab(t *testing.T) {
	var picked []string
	closes := 0
	d := NewDropdown(DropdownOptions{
		ID:       "dd",
		Items:    dropdownItems(3),
		OnSelect: func(item SelectItem, _ int) { picked = append(picked, item.ID) },
		OnClose:  func() { closes++ },
	})
	root, _ := dropdownStage(t, d, 80, 24, nil)
	before := closes
	closeCase := func(name string, fire func()) {
		layout.Compute(root, 80, 24)
		d.Open(nil, 80, 24)
		if d.Root.ParentNode == nil {
			// Open does not re-attach a detached root; the app's PushLayer
			// does. Mirror it here.
			root.AddChild(d.Root)
			layout.Compute(root, 80, 24)
		}
		fire()
		if d.IsOpen() {
			t.Fatalf("still open after %s", name)
		}
	}
	// Rows are hit-testable and a pick closes + reports.
	target := root.HitTest(6, 3)
	if target == nil || target.ID != "dd.select.row.1" {
		t.Fatalf("row 1 not hit-testable: %v", target)
	}
	if target := root.HitTest(60, 20); target != d.Root {
		t.Fatalf("outside click target = %v, want backdrop", target)
	}
	closeCase("pick", func() {
		if !target.HandleEvent(&core.Event{Type: core.EventMouse, Mouse: core.MouseEvent{Action: core.MouseClick, X: 6, Y: 3}}) {
			t.Fatal("row click not handled")
		}
	})
	if len(picked) != 1 || picked[0] != "item1" {
		t.Fatalf("picked %v", picked)
	}
	closeCase("outside click", func() {
		if !d.Root.HandleEvent(&core.Event{Type: core.EventMouse, Mouse: core.MouseEvent{Action: core.MouseClick, X: 70, Y: 20}}) {
			t.Fatal("backdrop click not handled")
		}
	})
	closeCase("esc", func() {
		if !d.Root.HandleKey(&core.KeyEvent{Key: core.KeyEsc}) {
			t.Fatal("esc not handled")
		}
	})
	closeCase("tab", func() {
		if !d.Root.HandleKey(&core.KeyEvent{Key: core.KeyTab}) {
			t.Fatal("tab not handled")
		}
	})
	if closes != before+4 {
		t.Fatalf("OnClose ran %d times, want %d", closes-before, 4)
	}
	// A click on the border is consumed by the panel, not the backdrop.
	layout.Compute(root, 80, 24)
	d.Open(nil, 80, 24)
	root.AddChild(d.Root)
	layout.Compute(root, 80, 24)
	border := root.HitTest(0, 1)
	if border != d.Panel {
		t.Fatalf("border target = %v", border)
	}
	if !border.HandleEvent(&core.Event{Type: core.EventMouse, Mouse: core.MouseEvent{Action: core.MouseClick, X: 0, Y: 1}}) || !d.IsOpen() {
		t.Fatal("border click should be swallowed without closing")
	}
	// Double close is a no-op.
	d.Close()
	d.Close()
	if closes != before+5 {
		t.Fatalf("double close ran OnClose twice: %d", closes-before)
	}
}
