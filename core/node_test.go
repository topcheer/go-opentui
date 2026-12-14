package core

import "testing"

func TestHitTestZOrder(t *testing.T) {
	root := NewNode("root")
	root.SetBounds(Rect{X: 0, Y: 0, W: 10, H: 10})
	a := NewNode("a")
	a.SetBounds(Rect{X: 0, Y: 0, W: 6, H: 6})
	b := NewNode("b")
	b.SetBounds(Rect{X: 2, Y: 2, W: 6, H: 6})
	b.Z = 5
	root.AddChild(a)
	root.AddChild(b)
	if got := root.HitTest(3, 3); got != b {
		t.Fatalf("got %v", got)
	}
	if got := root.HitTest(1, 1); got != a {
		t.Fatalf("got %v", got)
	}
}

func TestHitTestAcceptsMouse(t *testing.T) {
	root := NewNode("root")
	root.SetBounds(Rect{X: 0, Y: 0, W: 10, H: 10})
	child := NewNode("child")
	child.SetBounds(Rect{X: 0, Y: 0, W: 5, H: 5})
	child.AcceptsMouse = false
	root.AddChild(child)
	if got := root.HitTest(1, 1); got != root {
		t.Fatalf("got %v", got)
	}
}

func TestEventBubbles(t *testing.T) {
	root := NewNode("root")
	child := NewNode("child")
	root.AddChild(child)
	rootEvent := false
	root.EventFunc = func(n *Node, ev *Event) bool {
		rootEvent = true
		return true
	}
	child.HandleEvent(&Event{Type: EventMouse})
	if !rootEvent {
		t.Fatal("expected bubble to root")
	}
}

func TestDirtyPropagation(t *testing.T) {
	root := NewNode("root")
	child := NewNode("child")
	root.AddChild(child)
	calls := 0
	root.SetNotifyDirty(func() { calls++ })
	child.DirtyFlag = false
	root.DirtyFlag = false
	child.MarkDirty()
	if !child.DirtyFlag || !root.DirtyFlag {
		t.Fatal("expected dirty flags")
	}
	if calls != 1 {
		t.Fatalf("calls %d", calls)
	}
}

func TestSelectionOptInFlags(t *testing.T) {
	root := NewNode("root")
	child := NewNode("child")
	grand := NewNode("grand")
	root.AddChild(child)
	child.AddChild(grand)
	if root.AllowsSelection() || grand.AllowsSelection() {
		t.Fatal("selection should be opt-in by default")
	}
	child.AllowSelection = true
	if !child.AllowsSelection() || !grand.AllowsSelection() {
		t.Fatal("descendant should inherit AllowSelection")
	}
	if root.AllowsSelection() {
		t.Fatal("ancestor must not inherit descendant AllowSelection")
	}
	if grand.BlockSelection {
		t.Fatal("BlockSelection should not inherit")
	}
}

func TestHiddenNodeDoesNotHandleKeys(t *testing.T) {
	root := NewNode("root")
	child := NewNode("child")
	root.AddChild(child)
	handled := 0
	child.KeyFunc = func(n *Node, ev *KeyEvent) bool {
		handled++
		return true
	}
	ev := &KeyEvent{Key: KeyRune, Rune: 'a'}
	if !child.HandleKey(ev) || handled != 1 {
		t.Fatal("visible node should handle keys")
	}
	root.Visible = false
	if child.HandleKey(ev) || handled != 1 {
		t.Fatal("node under hidden ancestor must not handle keys")
	}
	root.Visible = true
	child.Visible = false
	if child.HandleKey(ev) || handled != 1 {
		t.Fatal("hidden node must not handle keys")
	}
}
