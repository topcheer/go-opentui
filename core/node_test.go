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
