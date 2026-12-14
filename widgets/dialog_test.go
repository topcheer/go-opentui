package widgets

import (
	"fmt"
	"testing"

	"github.com/topcheer/go-opentui/core"
	"github.com/topcheer/go-opentui/layout"
	"github.com/topcheer/go-opentui/textutil"
)

func TestDialogScrollBodyWheelScrolls(t *testing.T) {
	dlg := NewDialog(DialogOptions{ID: "dlg", Title: "Tall", Width: 30, ScrollBody: true})
	if dlg.Scroll == nil {
		t.Fatal("ScrollBody did not create a ScrollBox")
	}
	for i := 0; i < 20; i++ {
		dlg.Body.AddChild(NewText(fmt.Sprintf("line.%02d", i), TextOptions{
			Text: fmt.Sprintf("line %02d", i),
			Wrap: textutil.NoWrap,
		}).Node)
	}
	layout.Place(dlg.Root, core.Rect{X: 0, Y: 0, W: 40, H: 12})
	card := dlg.Card.Bounds
	if card.Y < 0 || card.Bottom() > 12 {
		t.Fatalf("card overflows screen: %+v", card)
	}
	scroll := dlg.Scroll
	scrollH := scroll.Node.Bounds.H
	if scrollH <= 0 || scrollH >= 20 {
		t.Fatalf("scroll viewport height %d not constrained", scrollH)
	}
	if scroll.MaxOffset() == 0 {
		t.Fatalf("expected scrollable overflow, contentH=%d viewport=%d", scroll.Content.Bounds.H, scrollH)
	}
	x := scroll.Node.Bounds.X + 1
	y := scroll.Node.Bounds.Y + 1
	target := dlg.Root.HitTest(x, y)
	if target == nil {
		t.Fatal("no hit target inside dialog body")
	}
	before := dlg.Body.Bounds.Y
	ev := core.Event{Type: core.EventMouse, Mouse: core.MouseEvent{Action: core.MouseScroll, Scroll: 1, X: x, Y: y}}
	if !target.HandleEvent(&ev) {
		t.Fatal("wheel event was not handled")
	}
	if scroll.Offset() == 0 {
		t.Fatal("wheel did not scroll body")
	}
	if dlg.Body.Bounds.Y >= before {
		t.Fatalf("body did not translate up: before %d after %d", before, dlg.Body.Bounds.Y)
	}
	// Re-layout keeps the card clamped to the screen and scroll offset valid.
	layout.Place(dlg.Root, core.Rect{X: 0, Y: 0, W: 40, H: 12})
	if dlg.Card.Bounds.Bottom() > 12 {
		t.Fatalf("card overflow after relayout: %+v", dlg.Card.Bounds)
	}
	if scroll.Offset() > scroll.MaxOffset() {
		t.Fatalf("offset %d > max %d", scroll.Offset(), scroll.MaxOffset())
	}
}
