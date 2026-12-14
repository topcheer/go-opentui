package widgets

import (
	"testing"

	"github.com/topcheer/go-opentui/core"
	"github.com/topcheer/go-opentui/layout"
)

func block(id string, h int) *core.Node {
	n := core.NewNode(id)
	n.Style.Height = core.Px(h)
	return n
}

func wheel(sb *ScrollBox, scroll int) {
	sb.Node.EventFunc(sb.Node, &core.Event{
		Type:  core.EventMouse,
		Mouse: core.MouseEvent{Action: core.MouseScroll, Scroll: scroll},
	})
}

func TestScrollBoxWheelAndClamp(t *testing.T) {
	sb := NewScrollBox("sb", ScrollBoxOptions{Step: 1})
	for i := 0; i < 3; i++ {
		sb.Content.AddChild(block(string(rune('a'+i)), 10))
	}
	layout.Compute(sb.Node, 20, 5)
	if sb.Offset() != 0 {
		t.Fatalf("offset %d", sb.Offset())
	}
	wheel(sb, 1)
	if sb.Offset() != 3 {
		t.Fatalf("offset %d", sb.Offset())
	}
	if sb.Content.Bounds.Y != -3 {
		t.Fatalf("content y %d", sb.Content.Bounds.Y)
	}
	if sb.Content.ChildNodes[0].Bounds.Y != -3 {
		t.Fatalf("child y %d", sb.Content.ChildNodes[0].Bounds.Y)
	}
	wheel(sb, 100)
	if sb.Offset() != 25 {
		t.Fatalf("offset %d", sb.Offset())
	}
	wheel(sb, -100)
	if sb.Offset() != 0 {
		t.Fatalf("offset %d", sb.Offset())
	}
}

func TestScrollBoxStickyBottom(t *testing.T) {
	sb := NewScrollBox("sb", ScrollBoxOptions{Step: 1, StickyBottom: true})
	for i := 0; i < 3; i++ {
		sb.Content.AddChild(block(string(rune('a'+i)), 10))
	}
	layout.Compute(sb.Node, 20, 5)
	if sb.Offset() != 25 {
		t.Fatalf("offset %d", sb.Offset())
	}
	sb.Append(block("d", 5))
	layout.Compute(sb.Node, 20, 5)
	if sb.Offset() != 30 {
		t.Fatalf("offset %d", sb.Offset())
	}
	wheel(sb, -1)
	if sb.Offset() != 27 {
		t.Fatalf("offset %d", sb.Offset())
	}
	layout.Compute(sb.Node, 20, 5)
	if sb.Offset() != 27 {
		t.Fatalf("offset %d", sb.Offset())
	}
}

func TestScrollBoxScrollToBottom(t *testing.T) {
	sb := NewScrollBox("sb", ScrollBoxOptions{Step: 1})
	sb.Content.AddChild(block("a", 30))
	layout.Compute(sb.Node, 20, 5)
	sb.ScrollToBottom()
	if sb.Offset() != 25 {
		t.Fatalf("offset %d", sb.Offset())
	}
	if sb.Content.Bounds.Y != -25 {
		t.Fatalf("content y %d", sb.Content.Bounds.Y)
	}
}

func TestScrollBoxScrollByClamps(t *testing.T) {
	sb := NewScrollBox("sb", ScrollBoxOptions{Step: 1})
	for i := 0; i < 3; i++ {
		sb.Content.AddChild(block(string(rune('a'+i)), 10))
	}
	layout.Compute(sb.Node, 20, 5)
	sb.ScrollBy(4)
	if sb.Offset() != 4 || sb.Content.Bounds.Y != -4 {
		t.Fatalf("after ScrollBy(4): offset=%d contentY=%d", sb.Offset(), sb.Content.Bounds.Y)
	}
	sb.ScrollBy(-100)
	if sb.Offset() != 0 || sb.Content.Bounds.Y != 0 {
		t.Fatalf("after ScrollBy(-100): offset=%d contentY=%d", sb.Offset(), sb.Content.Bounds.Y)
	}
	sb.ScrollBy(1000)
	if sb.Offset() != sb.MaxOffset() {
		t.Fatalf("after ScrollBy(1000): offset=%d max=%d", sb.Offset(), sb.MaxOffset())
	}
}
