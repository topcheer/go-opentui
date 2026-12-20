package opentui

import (
	"testing"

	"github.com/topcheer/go-opentui/core"
	"github.com/topcheer/go-opentui/widgets"
)

func TestShowDropdownPushesLayerAndUnwindsThroughClose(t *testing.T) {
	a := New(Options{})
	root := core.NewNode("root")
	a.SetRoot(root)
	trigger := widgets.NewButton("trigger", widgets.ButtonOptions{Label: "History"})
	root.AddChild(trigger.Node)
	a.Focus(trigger.Node)

	var picked string
	closed := 0
	d := widgets.NewDropdown(widgets.DropdownOptions{
		ID:       "dd",
		Items:    []widgets.SelectItem{{ID: "a", Label: "A"}, {ID: "b", Label: "B"}},
		OnSelect: func(item widgets.SelectItem, _ int) { picked = item.ID },
		OnClose:  func() { closed++ },
	})
	l := a.ShowDropdown(d, trigger.Node)
	if l == nil || a.TopLayer() != l || !d.IsOpen() {
		t.Fatalf("layer=%v top=%v open=%v", l, a.TopLayer(), d.IsOpen())
	}
	if d.Root.ParentNode != a.Overlay() {
		t.Fatalf("dropdown root attached to %v, want the overlay", d.Root.ParentNode)
	}
	if a.Focused() != d.Select.Node {
		t.Fatalf("focus %v, want the list", a.Focused())
	}

	// Keyboard pick closes through the widget; the app reconciles the layer
	// and restores focus to the trigger.
	a.handleKey(core.KeyEvent{Key: core.KeyDown})
	a.handleKey(core.KeyEvent{Key: core.KeyEnter})
	if picked != "b" || closed != 1 {
		t.Fatalf("picked %q closed %d", picked, closed)
	}
	a.reconcileLayers()
	if a.TopLayer() != nil || d.IsOpen() {
		t.Fatalf("layer survived the pick: %v", a.TopLayer())
	}
	if a.Focused() != trigger.Node {
		t.Fatalf("focus after close %v, want the trigger", a.Focused())
	}

	// Reopening the same widget pushes a fresh layer; Esc unwinds it.
	if l2 := a.ShowDropdown(d, trigger.Node); l2 == nil || !d.IsOpen() {
		t.Fatal("second open failed")
	}
	a.handleKey(core.KeyEvent{Key: core.KeyEsc})
	a.reconcileLayers()
	if a.TopLayer() != nil || d.IsOpen() || closed != 2 {
		t.Fatalf("esc: top=%v open=%v closed=%d", a.TopLayer(), d.IsOpen(), closed)
	}
	if a.Focused() != trigger.Node {
		t.Fatalf("focus after esc %v", a.Focused())
	}
}
