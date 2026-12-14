package opentui

import (
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/topcheer/go-opentui/core"
	"github.com/topcheer/go-opentui/widgets"
)

func TestCopyTextWritesClipboardAndShowsFeedback(t *testing.T) {
	sim := newSim(t, 50, 10)
	a := New(Options{Screen: sim})
	if a.CopyText("") {
		t.Fatal("empty copy should return false")
	}
	if !a.CopyText("hello world") {
		t.Fatal("copy failed")
	}
	if got := string(sim.GetClipboardData()); got != "hello world" {
		t.Fatalf("clipboard %q", got)
	}
	if lastToastMessage(a) != "Copied 11 chars" {
		t.Fatalf("toast %q", lastToastMessage(a))
	}
	a.render()
	joined := strings.Join(a.buf.Lines(), "\n")
	if !strings.Contains(joined, "Copied 11 chars") {
		t.Fatalf("feedback missing from frame:\n%s", joined)
	}
	a.CopyText("x")
	if lastToastMessage(a) != "Copied 1 char" {
		t.Fatalf("singular toast %q", lastToastMessage(a))
	}
}

func TestPasteTextIntoInputAndTextarea(t *testing.T) {
	sim := newSim(t, 50, 12)
	a := New(Options{Screen: sim})
	in := widgets.NewInput("in", widgets.InputOptions{})
	in.Node.Style.Width = core.Px(20)
	a.root.AddChild(in.Node)
	a.render()
	a.Focus(in.Node)

	if !a.PasteText("hi\nthere") {
		t.Fatal("paste into input failed")
	}
	if got := in.Value(); got != "hi there" {
		t.Fatalf("input value %q", got)
	}
	if lastToastMessage(a) != "Pasted 8 chars" {
		t.Fatalf("paste toast %q", lastToastMessage(a))
	}

	ta := widgets.NewTextarea("ta", widgets.TextareaOptions{})
	ta.Node.Style.Width = core.Px(20)
	a.root.AddChild(ta.Node)
	a.render()
	a.Focus(ta.Node)
	if !a.PasteText("line1\r\nline2") {
		t.Fatal("paste into textarea failed")
	}
	if got := ta.Value(); got != "line1\nline2" {
		t.Fatalf("textarea value %q", got)
	}
	// Clipboard events (OSC52 responses) use the same insertion path.
	a.handleScreenEvent(tcell.NewEventClipboard([]byte("||")))
	if got := ta.Value(); got != "line1\nline2||" {
		t.Fatalf("textarea after clipboard event %q", got)
	}
}

func TestRequestPasteRequestsClipboardAndHandlesEvent(t *testing.T) {
	sim := newSim(t, 40, 8)
	sim.SetClipboard([]byte("from clipboard"))
	a := New(Options{Screen: sim})
	in := widgets.NewInput("in", widgets.InputOptions{})
	in.Node.Style.Width = core.Px(20)
	a.root.AddChild(in.Node)
	a.render()
	a.Focus(in.Node)

	a.RequestPaste()
	evCh := make(chan tcell.Event, 1)
	go func() { evCh <- sim.PollEvent() }()
	var clip *tcell.EventClipboard
	select {
	case ev := <-evCh:
		var ok bool
		clip, ok = ev.(*tcell.EventClipboard)
		if !ok {
			t.Fatalf("unexpected event %T", ev)
		}
	case <-time.After(time.Second):
		t.Fatal("RequestPaste did not request clipboard from screen")
	}
	a.handleScreenEvent(clip)
	if got := in.Value(); got != "from clipboard" {
		t.Fatalf("input value %q", got)
	}
	if lastToastMessage(a) != "Pasted 14 chars" {
		t.Fatalf("toast %q", lastToastMessage(a))
	}
}

func lastToastMessage(a *App) string {
	if a == nil || len(a.toasts) == 0 {
		return ""
	}
	return a.toasts[len(a.toasts)-1].toast.Message
}
