package widgets

import (
	"testing"

	"github.com/topcheer/go-opentui/core"
	"github.com/topcheer/go-opentui/layout"
)

func TestSelectMaxVisibleWindowFollowsSelection(t *testing.T) {
	items := make([]SelectItem, 12)
	for i := range items {
		items[i] = SelectItem{ID: itoa(i), Label: "item-" + itoa(i)}
	}
	chosen := -1
	sel := NewSelect("sel", SelectOptions{
		Items:      items,
		MaxVisible: 4,
		OnSelect:   func(item SelectItem, index int) { chosen = index },
	})
	wrap := core.NewNode("wrap")
	wrap.Style.Direction = core.Column
	wrap.AddChild(sel.Node)
	layout.Compute(wrap, 20, 20)
	if sel.Node.Bounds.H != 4 {
		t.Fatalf("select height %d want 4", sel.Node.Bounds.H)
	}
	if len(sel.Node.ChildNodes) != 4 || sel.windowStart != 0 {
		t.Fatalf("initial window start=%d rows=%d", sel.windowStart, len(sel.Node.ChildNodes))
	}
	for i := 0; i < 5; i++ {
		sel.Node.HandleKey(&core.KeyEvent{Key: core.KeyDown})
	}
	if sel.SelectedIndex() != 5 || sel.windowStart != 2 {
		t.Fatalf("after down selected=%d start=%d", sel.SelectedIndex(), sel.windowStart)
	}
	if len(sel.Node.ChildNodes) != 4 || sel.Node.ChildNodes[0].ID != "sel.row.2" {
		t.Fatalf("window rows unexpected: n=%d first=%s", len(sel.Node.ChildNodes), sel.Node.ChildNodes[0].ID)
	}
	sel.Node.HandleKey(&core.KeyEvent{Key: core.KeyEnd})
	if sel.SelectedIndex() != 11 || sel.windowStart != 8 {
		t.Fatalf("after end selected=%d start=%d", sel.SelectedIndex(), sel.windowStart)
	}
	// Wheel up from a visible row bubbles to the Select and moves selection.
	ev := &core.Event{Type: core.EventMouse, Mouse: core.MouseEvent{Action: core.MouseScroll, Scroll: -1}}
	if !sel.Node.ChildNodes[0].HandleEvent(ev) {
		t.Fatal("wheel event not handled")
	}
	if sel.SelectedIndex() != 10 || sel.windowStart != 8 {
		t.Fatalf("after wheel selected=%d start=%d", sel.SelectedIndex(), sel.windowStart)
	}
	sel.Node.HandleKey(&core.KeyEvent{Key: core.KeyHome})
	if sel.SelectedIndex() != 0 || sel.windowStart != 0 {
		t.Fatalf("after home selected=%d start=%d", sel.SelectedIndex(), sel.windowStart)
	}
	sel.Node.HandleKey(&core.KeyEvent{Key: core.KeyEnd})
	sel.Node.HandleKey(&core.KeyEvent{Key: core.KeyEnter})
	if chosen != 11 {
		t.Fatalf("chosen %d want 11", chosen)
	}
	layout.Compute(wrap, 20, 20)
	if sel.Node.Bounds.H != 4 {
		t.Fatalf("select height after window change %d want 4", sel.Node.Bounds.H)
	}
}

// A list pane that grows or shrinks (terminal resize, taller dialog) re-windows
// the Select through SetMaxVisible; the selection must stay in view.
func TestSelectSetMaxVisibleRewindowsAroundSelection(t *testing.T) {
	items := make([]SelectItem, 12)
	for i := range items {
		items[i] = SelectItem{ID: itoa(i), Label: "item-" + itoa(i)}
	}
	sel := NewSelect("sel", SelectOptions{Items: items, MaxVisible: 4})
	wrap := core.NewNode("wrap")
	wrap.Style.Direction = core.Column
	wrap.AddChild(sel.Node)
	layout.Compute(wrap, 20, 20)
	sel.Node.HandleKey(&core.KeyEvent{Key: core.KeyEnd})
	if sel.SelectedIndex() != 11 || sel.windowStart != 8 {
		t.Fatalf("precondition selected=%d start=%d", sel.SelectedIndex(), sel.windowStart)
	}

	sel.SetMaxVisible(8)
	layout.Compute(wrap, 20, 20)
	if sel.Node.Bounds.H != 8 || len(sel.Node.ChildNodes) != 8 || sel.windowStart != 4 || sel.SelectedIndex() != 11 {
		t.Fatalf("grown window h=%d rows=%d start=%d selected=%d", sel.Node.Bounds.H, len(sel.Node.ChildNodes), sel.windowStart, sel.SelectedIndex())
	}

	sel.SetMaxVisible(3)
	layout.Compute(wrap, 20, 20)
	if sel.Node.Bounds.H != 3 || len(sel.Node.ChildNodes) != 3 || sel.windowStart != 9 || sel.SelectedIndex() != 11 {
		t.Fatalf("shrunk window h=%d rows=%d start=%d selected=%d", sel.Node.Bounds.H, len(sel.Node.ChildNodes), sel.windowStart, sel.SelectedIndex())
	}

	sel.SetMaxVisible(0)
	if len(sel.Node.ChildNodes) != 12 || sel.windowStart != 0 || sel.SelectedIndex() != 11 {
		t.Fatalf("zero must show every row: rows=%d start=%d selected=%d", len(sel.Node.ChildNodes), sel.windowStart, sel.SelectedIndex())
	}

	// Negative clamps to zero and a repeated value is a no-op (rows keep their identity).
	first := sel.Node.ChildNodes[0]
	sel.SetMaxVisible(-1)
	sel.SetMaxVisible(0)
	if len(sel.Node.ChildNodes) != 12 || sel.Node.ChildNodes[0] != first {
		t.Fatalf("repeated bound must not rebuild: rows=%d", len(sel.Node.ChildNodes))
	}
}
