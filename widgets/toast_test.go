package widgets

import (
	"strings"
	"testing"

	"github.com/topcheer/go-opentui/core"
	"github.com/topcheer/go-opentui/layout"
)

func TestToastWrapsAndDismissesOnClick(t *testing.T) {
	dismissals := 0
	toast := NewToast(ToastOptions{
		ID:        "toast",
		Message:   "a much longer notification message that should wrap",
		MaxWidth:  20,
		OnDismiss: func() { dismissals++ },
	})
	layout.Compute(toast.Root, 20, 20)
	b := toast.Root.Bounds
	if b.W <= 0 || b.W > 20 || b.H < 4 {
		t.Fatalf("bounds %+v", b)
	}
	_, lines := renderNodeLines(toast.Root, 20, 20)
	joined := strings.Join(lines[:b.H], "\n")
	for _, want := range []string{"╭", "a much", "longer", "wrap", "╰"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("toast missing %q:\n%s", want, joined)
		}
	}
	if toast.Dismissed() {
		t.Fatal("toast dismissed before click")
	}
	ev := core.Event{Type: core.EventMouse, Mouse: core.MouseEvent{Action: core.MouseClick, Button: core.ButtonLeft}}
	if !toast.Root.EventFunc(toast.Root, &ev) {
		t.Fatal("click was not handled")
	}
	if dismissals != 1 || !toast.Dismissed() {
		t.Fatalf("dismissals %d dismissed %v", dismissals, toast.Dismissed())
	}
	// Second click/Dismiss is idempotent.
	toast.Root.EventFunc(toast.Root, &ev)
	toast.Dismiss()
	if dismissals != 1 {
		t.Fatalf("dismiss callback ran %d times", dismissals)
	}
}

func TestToastWidthDefaults(t *testing.T) {
	place := func(toast *Toast, w int) {
		wrap := core.NewNode("wrap")
		wrap.Style.Direction = core.Column
		wrap.Style.AlignItems = core.AlignStart
		wrap.AddChild(toast.Root)
		layout.Compute(wrap, w, 10)
	}
	short := NewToast(ToastOptions{ID: "short", Message: "ok"})
	place(short, 40)
	if short.Root.Bounds.W != 6 {
		t.Fatalf("short toast width %d want 6", short.Root.Bounds.W)
	}
	long := NewToast(ToastOptions{ID: "long", Message: strings.Repeat("x", 100)})
	place(long, 80)
	if long.Root.Bounds.W != 48 {
		t.Fatalf("default max width toast width %d want 48", long.Root.Bounds.W)
	}
	if long.Root.Bounds.H != 5 {
		t.Fatalf("wrapped long toast height %d want 5", long.Root.Bounds.H)
	}
}
