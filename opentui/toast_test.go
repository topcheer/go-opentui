package opentui

import (
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/topcheer/go-opentui/core"
)

func TestShowToastRendersClickDismissesAndStaysAboveLayers(t *testing.T) {
	sim := newSim(t, 40, 10)
	a := New(Options{Screen: sim})
	toast := a.ShowToast(ToastOptions{Message: "Saved", Duration: -1})
	if toast == nil || a.ToastCount() != 1 {
		t.Fatalf("toast=%v count=%d", toast, a.ToastCount())
	}
	// A modal layer pushed afterwards must not cover the toast host.
	layer := core.NewNode("modal")
	layer.Style.Width = core.Percent(100)
	layer.Style.Height = core.Percent(100)
	a.PushLayer(layer, LayerOptions{})
	a.render()
	if a.toastHost == nil {
		t.Fatal("toast host missing")
	}
	if n := len(a.overlay.ChildNodes); n == 0 || a.overlay.ChildNodes[n-1] != a.toastHost {
		t.Fatal("toast host is not the top overlay child")
	}
	joined := strings.Join(a.buf.Lines(), "\n")
	if !strings.Contains(joined, "Saved") {
		t.Fatalf("rendered frame missing toast:\n%s", joined)
	}
	b := toast.Root.Bounds
	if b.Empty() || b.Right() > 40 || b.Bottom() > 10 {
		t.Fatalf("toast bounds %+v", b)
	}
	cx, cy := b.X+b.W/2, b.Y+b.H/2
	a.handleMouse(tcell.NewEventMouse(cx, cy, tcell.Button1, 0))
	a.handleMouse(tcell.NewEventMouse(cx, cy, tcell.ButtonNone, 0))
	if a.ToastCount() != 0 {
		t.Fatalf("toast not dismissed by click: %d left", a.ToastCount())
	}
	a.render()
	if strings.Contains(strings.Join(a.buf.Lines(), "\n"), "Saved") {
		t.Fatal("toast still rendered after click dismiss")
	}
}

func TestToastAutoDismissRunsOnLoop(t *testing.T) {
	sim := tcell.NewSimulationScreen("UTF-8")
	a := New(Options{Screen: sim})
	if toast := a.ShowToast(ToastOptions{Message: "Bye", Duration: 25 * time.Millisecond}); toast == nil {
		t.Fatal("nil toast")
	}
	done := make(chan error, 1)
	go func() { done <- a.Run() }()
	select {
	case <-a.Ready():
	case <-time.After(2 * time.Second):
		t.Fatal("screen did not become ready")
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if toastCountPosted(t, a) == 0 {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	if n := toastCountPosted(t, a); n != 0 {
		a.Quit()
		<-done
		t.Fatalf("toast still active after auto-dismiss: %d", n)
	}
	a.Quit()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("run error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("run loop did not stop")
	}
}

func TestToastsStackAndClear(t *testing.T) {
	sim := newSim(t, 40, 14)
	a := New(Options{Screen: sim})
	first := a.ShowToast(ToastOptions{Message: "First", Duration: -1})
	second := a.ShowToast(ToastOptions{Message: "Second", Duration: -1})
	if a.ToastCount() != 2 {
		t.Fatalf("count %d", a.ToastCount())
	}
	a.render()
	if first.Root.Bounds.Empty() || second.Root.Bounds.Empty() {
		t.Fatalf("empty toast bounds %+v %+v", first.Root.Bounds, second.Root.Bounds)
	}
	if first.Root.Bounds.Y >= second.Root.Bounds.Y {
		t.Fatalf("toasts overlap/unordered: first %+v second %+v", first.Root.Bounds, second.Root.Bounds)
	}
	joined := strings.Join(a.buf.Lines(), "\n")
	if !strings.Contains(joined, "First") || !strings.Contains(joined, "Second") {
		t.Fatalf("stacked toasts missing:\n%s", joined)
	}
	a.DismissToast(first)
	if a.ToastCount() != 1 {
		t.Fatalf("count after dismiss %d", a.ToastCount())
	}
	a.ClearToasts()
	if a.ToastCount() != 0 || a.toastHost != nil {
		t.Fatalf("clear left count=%d host=%v", a.ToastCount(), a.toastHost)
	}
}

// toastCountPosted reads the count on the run-loop goroutine so -race stays
// clean while the loop may be mutating the toast list.
func toastCountPosted(t *testing.T, a *App) int {
	t.Helper()
	ch := make(chan int, 1)
	a.Post(func() { ch <- a.ToastCount() })
	select {
	case n := <-ch:
		return n
	case <-time.After(time.Second):
		t.Fatal("post timed out")
		return -1
	}
}

func TestToastDoesNotStealFocusScopeFromBaseInput(t *testing.T) {
	sim := newSim(t, 40, 8)
	a := New(Options{Screen: sim})
	var typed []rune
	input := core.NewNode("base.input")
	input.Focusable = true
	input.KeyFunc = func(n *core.Node, ev *core.KeyEvent) bool {
		if ev.Key == core.KeyRune {
			typed = append(typed, ev.Rune)
			return true
		}
		return false
	}
	a.Root().AddChild(input)
	a.render()
	a.Focus(input)
	a.ShowToast(ToastOptions{Message: "Saved", Duration: -1})
	a.handleKey(core.KeyEvent{Key: core.KeyRune, Rune: 'x'})
	if string(typed) != "x" {
		t.Fatalf("base input did not receive key while toast visible: typed=%q", string(typed))
	}
	if a.activeScope() != a.Root() {
		t.Fatal("passive toast host should not replace the base focus scope")
	}
}
