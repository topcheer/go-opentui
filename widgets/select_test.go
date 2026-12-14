package widgets

import (
	"testing"

	"github.com/topcheer/go-opentui/core"
)

func testSelect() (*Select, *string) {
	selected := ""
	sel := NewSelect("sel", SelectOptions{
		Items: []SelectItem{
			{ID: "a", Label: "Alpha"},
			{ID: "b", Label: "Beta"},
			{ID: "c", Label: "Gamma", Disabled: true},
		},
		OnSelect: func(item SelectItem, index int) { selected = item.ID },
	})
	for i, row := range sel.rows {
		row.SetBounds(core.Rect{X: 0, Y: i, W: 20, H: 1})
	}
	return sel, &selected
}

func TestSelectHoverAndClick(t *testing.T) {
	sel, selected := testSelect()
	row := sel.rows[1]
	row.EventFunc(row, &core.Event{Type: core.EventMouse, Mouse: core.MouseEvent{Action: core.MouseEnter, X: 1, Y: 1}})
	if sel.SelectedIndex() != 1 {
		t.Fatalf("selected %d", sel.SelectedIndex())
	}
	row.EventFunc(row, &core.Event{Type: core.EventMouse, Mouse: core.MouseEvent{Action: core.MouseClick, X: 1, Y: 1}})
	if *selected != "b" {
		t.Fatalf("got %q", *selected)
	}
}

func TestSelectSkipsDisabled(t *testing.T) {
	sel, selected := testSelect()
	sendKey := func(k core.Key) {
		sel.Node.KeyFunc(sel.Node, &core.KeyEvent{Key: k})
	}
	sendKey(core.KeyDown)
	sendKey(core.KeyDown)
	if sel.SelectedIndex() != 1 {
		t.Fatalf("selected %d", sel.SelectedIndex())
	}
	sendKey(core.KeyEnter)
	if *selected != "b" {
		t.Fatalf("got %q", *selected)
	}
}

func TestSelectSetItemsResets(t *testing.T) {
	sel, _ := testSelect()
	sel.SetSelected(1)
	sel.SetItems([]SelectItem{{ID: "x", Label: "X"}})
	if sel.SelectedIndex() != 0 {
		t.Fatalf("selected %d", sel.SelectedIndex())
	}
	if len(sel.rows) != 1 {
		t.Fatalf("rows %d", len(sel.rows))
	}
}
