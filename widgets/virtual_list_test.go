package widgets

import (
	"fmt"
	"testing"

	"github.com/topcheer/go-opentui/core"
	"github.com/topcheer/go-opentui/layout"
)

func fixedList(builds *int) *VirtualList {
	return NewVirtualList("list", VirtualListOptions{
		FixedItemHeight: 2,
		Build: func(index int) *core.Node {
			*builds = *builds + 1
			return core.NewNode(fmt.Sprintf("row.%d", index))
		},
	})
}

func TestVirtualListBuildsOnlyVisible(t *testing.T) {
	builds := 0
	l := fixedList(&builds)
	l.SetCount(100)
	layout.Compute(l.Node, 20, 10)
	if l.Count() != 100 {
		t.Fatalf("count %d", l.Count())
	}
	visible := l.VisibleIndices()
	want := []int{0, 1, 2, 3, 4}
	if len(visible) != len(want) {
		t.Fatalf("visible %v", visible)
	}
	for i := range want {
		if visible[i] != want[i] {
			t.Fatalf("visible %v", visible)
		}
	}
	if builds != 5 {
		t.Fatalf("builds %d", builds)
	}
	l.ScrollToIndex(50)
	layout.Compute(l.Node, 20, 10)
	if l.Offset() != 100 {
		t.Fatalf("offset %d", l.Offset())
	}
	visible = l.VisibleIndices()
	if len(visible) == 0 || visible[0] != 50 || visible[len(visible)-1] != 54 {
		t.Fatalf("visible %v", visible)
	}
	if builds != 10 {
		t.Fatalf("builds %d", builds)
	}
}

func TestVirtualListWheelAndSticky(t *testing.T) {
	builds := 0
	l := NewVirtualList("list", VirtualListOptions{
		FixedItemHeight: 2,
		StickyBottom:    true,
		Build: func(index int) *core.Node {
			builds++
			return core.NewNode(fmt.Sprintf("row.%d", index))
		},
	})
	l.SetCount(100)
	layout.Compute(l.Node, 20, 10)
	if l.Offset() != 190 {
		t.Fatalf("offset %d", l.Offset())
	}
	l.Node.EventFunc(l.Node, &core.Event{
		Type:  core.EventMouse,
		Mouse: core.MouseEvent{Action: core.MouseScroll, Scroll: -1},
	})
	if l.Offset() != 187 {
		t.Fatalf("offset %d", l.Offset())
	}
	layout.Compute(l.Node, 20, 10)
	if l.Offset() != 187 {
		t.Fatalf("offset %d", l.Offset())
	}
}

func TestVirtualListVariableHeights(t *testing.T) {
	l := NewVirtualList("list", VirtualListOptions{
		HeightFor: func(index, width int) int { return index + 1 },
	})
	l.SetCount(10)
	layout.Compute(l.Node, 20, 10)
	visible := l.VisibleIndices()
	if len(visible) != 4 || visible[0] != 0 || visible[3] != 3 {
		t.Fatalf("visible %v", visible)
	}
	l.ScrollToIndex(9)
	layout.Compute(l.Node, 20, 10)
	visible = l.VisibleIndices()
	if len(visible) != 1 || visible[0] != 9 {
		t.Fatalf("visible %v", visible)
	}
}

func TestVirtualListReload(t *testing.T) {
	builds := 0
	l := fixedList(&builds)
	l.SetCount(20)
	layout.Compute(l.Node, 20, 10)
	l.Reload(3)
	layout.Compute(l.Node, 20, 10)
	if l.Count() != 3 {
		t.Fatalf("count %d", l.Count())
	}
	if len(l.VisibleIndices()) != 3 {
		t.Fatalf("visible %v", l.VisibleIndices())
	}
	if builds < 8 {
		t.Fatalf("builds %d", builds)
	}
}
