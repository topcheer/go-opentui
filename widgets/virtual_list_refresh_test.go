package widgets

import (
	"fmt"
	"testing"

	"github.com/topcheer/go-opentui/core"
	"github.com/topcheer/go-opentui/layout"
)

func TestVirtualListRefreshRebuildsRowAndKeepsOffset(t *testing.T) {
	heights := make([]int, 12)
	for i := range heights {
		heights[i] = 2
	}
	builds := 0
	l := NewVirtualList("list", VirtualListOptions{
		HeightFor: func(index, width int) int { return heights[index] },
		Build: func(index int) *core.Node {
			builds++
			return core.NewNode(fmt.Sprintf("row.%d", index))
		},
	})
	l.SetCount(len(heights))
	layout.Compute(l.Node, 20, 10)
	l.ScrollToIndex(5)
	layout.Compute(l.Node, 20, 10)
	offset := l.Offset()
	if offset == 0 {
		t.Fatalf("expected scrolled offset, got %d", offset)
	}
	oldRow := l.rows[5]
	if oldRow == nil {
		t.Fatal("row 5 not built")
	}
	beforeBuilds := builds

	heights[5] = 5
	l.Refresh(5)
	if _, ok := l.rows[5]; ok {
		t.Fatal("Refresh kept cached row 5")
	}
	layout.Compute(l.Node, 20, 10)
	if builds != beforeBuilds+1 {
		t.Fatalf("builds = %d want %d", builds, beforeBuilds+1)
	}
	if l.rows[5] == nil || l.rows[5] == oldRow {
		t.Fatal("row 5 was not rebuilt with a new node")
	}
	if got := l.Offset(); got != offset {
		t.Fatalf("offset changed across Refresh: got %d want %d", got, offset)
	}
	if l.prefix[6] != l.prefix[5]+5 {
		t.Fatalf("prefix not updated for new height: p5=%d p6=%d", l.prefix[5], l.prefix[6])
	}

	// Invalid indices are no-ops.
	l.Refresh(-1)
	l.Refresh(99)
	if builds != beforeBuilds+1 {
		t.Fatalf("invalid Refresh changed builds=%d", builds)
	}
}

func TestVirtualListScrollByClampsAndTogglesStickyBottom(t *testing.T) {
	l := NewVirtualList("list", VirtualListOptions{
		HeightFor:    func(int, int) int { return 3 },
		StickyBottom: true,
		Step:         1,
	})
	l.Node.Style.Width = core.Px(20)
	l.Node.Style.Height = core.Px(9)
	l.SetCount(10)
	root := core.NewNode("root")
	root.AddChild(l.Node)
	layout.Compute(root, 20, 9)
	layout.Place(root, core.Rect{X: 0, Y: 0, W: 20, H: 9})
	if l.MaxOffset() <= 0 {
		t.Fatalf("expected scrollable content, maxOffset=%d", l.MaxOffset())
	}
	l.ScrollToBottom()
	l.ScrollBy(-5)
	if l.Offset() != l.MaxOffset()-5 {
		t.Fatalf("ScrollBy(-5) offset=%d want %d", l.Offset(), l.MaxOffset()-5)
	}
	l.ScrollBy(-100000)
	if l.Offset() != 0 {
		t.Fatalf("ScrollBy clamp top offset=%d", l.Offset())
	}
	l.ScrollBy(100000)
	if l.Offset() != l.MaxOffset() {
		t.Fatalf("ScrollBy clamp bottom offset=%d want %d", l.Offset(), l.MaxOffset())
	}
	if !l.autoFollow {
		t.Fatal("sticky bottom should re-enable autoFollow at maxOffset")
	}
	l.ScrollBy(-5)
	if l.autoFollow {
		t.Fatal("autoFollow should turn off when scrolling away")
	}
}
