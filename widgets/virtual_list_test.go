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

func TestVirtualListAppendMeasuresOnlyNewRows(t *testing.T) {
	calls := 0
	l := NewVirtualList("list", VirtualListOptions{
		HeightFor: func(index, width int) int {
			calls++
			return 1 + index%3
		},
		Build: func(index int) *core.Node { return core.NewNode("row") },
	})
	l.SetCount(1000)
	layout.Compute(l.Node, 30, 10)
	if calls != 1000 {
		t.Fatalf("initial measures %d", calls)
	}
	calls = 0
	l.SetCount(1001)
	layout.Compute(l.Node, 30, 10)
	if calls != 1 {
		t.Fatalf("append measured %d rows, want 1", calls)
	}
	calls = 0
	l.SetCount(500)
	layout.Compute(l.Node, 30, 10)
	if calls != 0 {
		t.Fatalf("shrink measured %d rows, want 0", calls)
	}
	calls = 0
	l.SetCount(510)
	layout.Compute(l.Node, 30, 10)
	if calls != 10 {
		t.Fatalf("regrow measured %d rows, want 10", calls)
	}
}

func TestVirtualListWidthCache(t *testing.T) {
	calls := 0
	l := NewVirtualList("list", VirtualListOptions{
		HeightFor: func(index, width int) int {
			calls++
			return max(1, width/10) + index%2
		},
		Build: func(index int) *core.Node { return core.NewNode("row") },
	})
	l.SetCount(100)
	layout.Compute(l.Node, 20, 10)
	if calls != 100 {
		t.Fatalf("initial %d", calls)
	}
	calls = 0
	layout.Compute(l.Node, 30, 10)
	if calls != 100 {
		t.Fatalf("new width measured %d", calls)
	}
	calls = 0
	layout.Compute(l.Node, 20, 10)
	if calls != 0 {
		t.Fatalf("cached width re-measured %d rows", calls)
	}
}

func TestVirtualListItemChanged(t *testing.T) {
	sizes := []int{2, 2, 2, 2, 2}
	calls := 0
	l := NewVirtualList("list", VirtualListOptions{
		HeightFor: func(index, width int) int {
			calls++
			return sizes[index]
		},
		Build: func(index int) *core.Node { return core.NewNode("row") },
	})
	l.SetCount(5)
	layout.Compute(l.Node, 10, 6)
	if l.MaxOffset() != 4 {
		t.Fatalf("max offset %d", l.MaxOffset())
	}
	sizes[2] = 6
	calls = 0
	l.ItemChanged(2)
	layout.Compute(l.Node, 10, 6)
	if calls != 1 {
		t.Fatalf("item changed measured %d rows, want 1", calls)
	}
	if l.MaxOffset() != 8 {
		t.Fatalf("max offset after change %d", l.MaxOffset())
	}
}

func TestVirtualListScroll10kBounded(t *testing.T) {
	heightCalls := 0
	builds := 0
	l := NewVirtualList("list", VirtualListOptions{
		HeightFor: func(index, width int) int {
			heightCalls++
			return 1 + index%4
		},
		Build: func(index int) *core.Node {
			builds++
			return core.NewNode(fmt.Sprintf("row.%d", index))
		},
	})
	l.SetCount(10000)
	layout.Compute(l.Node, 40, 20)
	heightCalls = 0
	for i := 0; i < 100; i++ {
		l.Node.EventFunc(l.Node, &core.Event{
			Type:  core.EventMouse,
			Mouse: core.MouseEvent{Action: core.MouseScroll, Scroll: 1},
		})
		layout.Compute(l.Node, 40, 20)
		if len(l.VisibleIndices()) > 20 {
			t.Fatalf("too many visible rows: %d", len(l.VisibleIndices()))
		}
	}
	if heightCalls != 0 {
		t.Fatalf("scrolling re-measured %d heights", heightCalls)
	}
	l.ScrollToIndex(9999)
	layout.Compute(l.Node, 40, 20)
	visible := l.VisibleIndices()
	if len(visible) == 0 || visible[len(visible)-1] != 9999 {
		t.Fatalf("visible after ScrollToIndex %v", visible)
	}
	if heightCalls != 0 {
		t.Fatalf("ScrollToIndex re-measured %d heights", heightCalls)
	}
	if builds > 2500 {
		t.Fatalf("built %d rows for 10k list", builds)
	}
}

func BenchmarkVirtualListScroll10k(b *testing.B) {
	l := NewVirtualList("list", VirtualListOptions{
		HeightFor: func(index, width int) int { return 1 + index%4 },
		Build:     func(index int) *core.Node { return core.NewNode("row") },
	})
	l.SetCount(10000)
	layout.Compute(l.Node, 80, 30)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		scroll := 1
		if (i/50)%2 == 1 {
			scroll = -1
		}
		l.Node.EventFunc(l.Node, &core.Event{
			Type:  core.EventMouse,
			Mouse: core.MouseEvent{Action: core.MouseScroll, Scroll: scroll},
		})
		layout.Compute(l.Node, 80, 30)
	}
}
