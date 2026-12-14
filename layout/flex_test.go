package layout

import (
	"testing"

	"github.com/topcheer/go-opentui/core"
)

func fixed(id string, w, h int) *core.Node {
	n := core.NewNode(id)
	n.Style.Width = core.Px(w)
	n.Style.Height = core.Px(h)
	return n
}

func assertRect(t *testing.T, n *core.Node, want core.Rect) {
	t.Helper()
	if n.Bounds != want {
		t.Fatalf("%s: got %+v want %+v", n.ID, n.Bounds, want)
	}
}

func TestRowGapAndPadding(t *testing.T) {
	root := core.NewNode("root")
	root.Style.Direction = core.Row
	root.Style.Padding = core.All(1)
	root.Style.Gap = 1
	a := fixed("a", 3, 2)
	b := fixed("b", 4, 2)
	root.AddChild(a)
	root.AddChild(b)
	Compute(root, 20, 10)
	assertRect(t, a, core.Rect{X: 1, Y: 1, W: 3, H: 2})
	assertRect(t, b, core.Rect{X: 5, Y: 1, W: 4, H: 2})
}

func TestColumnFlexGrow(t *testing.T) {
	root := core.NewNode("root")
	root.Style.Direction = core.Column
	root.Style.Padding = core.All(1)
	a := fixed("a", 5, 2)
	b := core.NewNode("b")
	b.Style.FlexGrow = 1
	root.AddChild(a)
	root.AddChild(b)
	Compute(root, 20, 10)
	assertRect(t, a, core.Rect{X: 1, Y: 1, W: 5, H: 2})
	assertRect(t, b, core.Rect{X: 1, Y: 3, W: 18, H: 6})
}

func TestRowJustifyCenterAndAlignCenter(t *testing.T) {
	root := core.NewNode("root")
	root.Style.Direction = core.Row
	root.Style.Justify = core.JustifyCenter
	root.Style.AlignItems = core.AlignCenter
	a := fixed("a", 4, 2)
	root.AddChild(a)
	Compute(root, 20, 10)
	assertRect(t, a, core.Rect{X: 8, Y: 4, W: 4, H: 2})
}

func TestPercentAndMinMax(t *testing.T) {
	root := core.NewNode("root")
	root.Style.Direction = core.Column
	a := fixed("a", 100, 10)
	a.Style.Width = core.Percent(50)
	a.Style.MaxHeight = core.Px(4)
	b := fixed("b", 100, 10)
	b.Style.Width = core.Percent(25)
	b.Style.MinWidth = core.Px(8)
	root.AddChild(a)
	root.AddChild(b)
	Compute(root, 20, 30)
	if a.Bounds.W != 10 || a.Bounds.H != 4 {
		t.Fatalf("a: got %+v", a.Bounds)
	}
	if b.Bounds.W != 8 {
		t.Fatalf("b: got %+v", b.Bounds)
	}
}

func TestAbsolutePosition(t *testing.T) {
	root := core.NewNode("root")
	child := fixed("child", 4, 2)
	child.Style.Position = core.PositionAbsolute
	child.Style.Right = core.Px(2)
	child.Style.Top = core.Px(1)
	root.AddChild(child)
	Compute(root, 20, 10)
	assertRect(t, child, core.Rect{X: 14, Y: 1, W: 4, H: 2})
}

func TestMargin(t *testing.T) {
	root := core.NewNode("root")
	a := fixed("a", 4, 2)
	a.Style.Margin = core.Symmetric(1, 2)
	root.AddChild(a)
	Compute(root, 20, 10)
	assertRect(t, a, core.Rect{X: 2, Y: 1, W: 4, H: 2})
}

func TestSpaceBetween(t *testing.T) {
	root := core.NewNode("root")
	root.Style.Direction = core.Row
	root.Style.Justify = core.JustifySpaceBetween
	a := fixed("a", 2, 1)
	b := fixed("b", 2, 1)
	c := fixed("c", 2, 1)
	root.AddChild(a)
	root.AddChild(b)
	root.AddChild(c)
	Compute(root, 12, 1)
	assertRect(t, a, core.Rect{X: 0, Y: 0, W: 2, H: 1})
	assertRect(t, b, core.Rect{X: 5, Y: 0, W: 2, H: 1})
	assertRect(t, c, core.Rect{X: 10, Y: 0, W: 2, H: 1})
}
