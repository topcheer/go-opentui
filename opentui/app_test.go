package opentui

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/topcheer/go-opentui/core"
	"github.com/topcheer/go-opentui/widgets"
)

func simLine(sim tcell.SimulationScreen, y int) string {
	cells, w, _ := sim.GetContents()
	out := make([]rune, 0, w)
	for x := 0; x < w; x++ {
		cell := cells[y*w+x]
		if len(cell.Bytes) == 0 {
			out = append(out, ' ')
			continue
		}
		for _, r := range string(cell.Bytes) {
			out = append(out, r)
		}
	}
	return string(out)
}

func TestRenderText(t *testing.T) {
	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	sim.SetSize(40, 6)
	defer sim.Fini()

	a := New(Options{Screen: sim})
	label := widgets.NewText("label", widgets.TextOptions{Text: "hello retained tree"})
	a.root.AddChild(label.Node)
	a.render()
	if got := simLine(sim, 0); got[:20] != "hello retained tree " {
		t.Fatalf("got %q", got)
	}
}

func TestMouseClickAndHover(t *testing.T) {
	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	sim.SetSize(40, 6)
	defer sim.Fini()

	a := New(Options{Screen: sim})
	clicks := 0
	card := widgets.NewCard("card", widgets.CardOptions{
		Style:   core.Style{Bg: core.Palette(236)},
		Hover:   core.Style{Bg: core.Palette(238)},
		OnClick: func() { clicks++ },
	})
	card.Node.Style.Height = core.Px(2)
	a.root.AddChild(card.Node)
	a.render()

	a.handleMouse(tcell.NewEventMouse(2, 1, tcell.ButtonNone, 0))
	if !card.Node.Hovered {
		t.Fatal("expected hover")
	}
	a.handleMouse(tcell.NewEventMouse(2, 1, tcell.Button1, 0))
	a.handleMouse(tcell.NewEventMouse(2, 1, tcell.ButtonNone, 0))
	if clicks != 1 {
		t.Fatalf("clicks %d", clicks)
	}
}

func TestMarkdownLinkClickThroughApp(t *testing.T) {
	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	sim.SetSize(40, 8)
	defer sim.Fini()

	a := New(Options{Screen: sim})
	opened := ""
	md := widgets.NewMarkdown("md", widgets.MarkdownOptions{
		Text:   "# Docs\n\nOpen [the docs](https://example.dev) now",
		OnLink: func(u string) { opened = u },
	})
	a.root.AddChild(md.Node)
	a.render()
	x, y := -1, -1
	for yy := 0; yy < 8 && x < 0; yy++ {
		for xx := 0; xx < 40; xx++ {
			if a.LinkAt(xx, yy) == "https://example.dev" {
				x, y = xx, yy
				break
			}
		}
	}
	if x < 0 {
		t.Fatal("rendered buffer has no link metadata")
	}
	a.handleMouse(tcell.NewEventMouse(x, y, tcell.Button1, 0))
	a.handleMouse(tcell.NewEventMouse(x, y, tcell.ButtonNone, 0))
	if opened != "https://example.dev" {
		t.Fatalf("opened %q", opened)
	}
}

func TestKeyRoutingToFocusAndKeymap(t *testing.T) {
	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	sim.SetSize(40, 6)
	defer sim.Fini()

	a := New(Options{Screen: sim})
	in := widgets.NewInput("input", widgets.InputOptions{})
	in.Node.SetBounds(core.Rect{X: 0, Y: 0, W: 20, H: 1})
	a.root.AddChild(in.Node)
	a.render()
	a.Focus(in.Node)
	a.handleKey(core.KeyEvent{Key: core.KeyRune, Rune: 'h'})
	a.handleKey(core.KeyEvent{Key: core.KeyRune, Rune: 'i'})
	if in.Value() != "hi" {
		t.Fatalf("got %q", in.Value())
	}
	hit := false
	a.keys.Bind("ctrl+p", "test")
	a.keys.On("test", func() { hit = true })
	a.handleKey(core.KeyEvent{Key: core.KeyRune, Rune: 'p', Mods: core.ModCtrl})
	if !hit {
		t.Fatal("expected keymap dispatch")
	}
}

func TestKeymapCanBindTabAndBacktab(t *testing.T) {
	a := New(Options{})
	root := core.NewNode("root")
	first := core.NewNode("first")
	second := core.NewNode("second")
	first.Focusable = true
	second.Focusable = true
	root.AddChild(first)
	root.AddChild(second)
	a.SetRoot(root)
	a.Focus(first)
	var tabHits, backtabHits int
	a.keys.Bind("tab", "test.tab")
	a.keys.On("test.tab", func() { tabHits++ })
	a.keys.Bind("shift+tab", "test.backtab")
	a.keys.On("test.backtab", func() { backtabHits++ })
	a.handleKey(core.KeyEvent{Key: core.KeyTab})
	a.handleKey(core.KeyEvent{Key: core.KeyBacktab})
	if tabHits != 1 || backtabHits != 1 {
		t.Fatalf("tab=%d backtab=%d want both 1", tabHits, backtabHits)
	}
	if a.Focused() != first {
		t.Fatalf("bound tab keys should not change focus, got %v", a.Focused())
	}
}

func TestKeymapReceivesAltShortcutsBeforeFocusedWidget(t *testing.T) {
	a := New(Options{})
	root := core.NewNode("root")
	a.SetRoot(root)
	ta := widgets.NewTextarea("ta", widgets.TextareaOptions{})
	root.AddChild(ta.Node)
	a.Focus(ta.Node)
	var hits []string
	a.keys.Bind("alt+e", "test.alt_e")
	a.keys.On("test.alt_e", func() { hits = append(hits, "e") })
	a.keys.Bind("alt+up", "test.alt_up")
	a.keys.On("test.alt_up", func() { hits = append(hits, "up") })
	a.handleKey(core.KeyEvent{Key: core.KeyRune, Rune: 'e', Mods: core.ModAlt})
	a.handleKey(core.KeyEvent{Key: core.KeyUp, Mods: core.ModAlt})
	if len(hits) != 2 || hits[0] != "e" || hits[1] != "up" {
		t.Fatalf("alt keymap hits = %v", hits)
	}
	if ta.Value() != "" {
		t.Fatalf("textarea consumed alt shortcut and got %q", ta.Value())
	}
}

func TestAppSizeAndResizeObserver(t *testing.T) {
	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	sim.SetSize(40, 6)
	defer sim.Fini()
	a := New(Options{Screen: sim})
	if w, h := a.Size(); w != 40 || h != 6 {
		t.Fatalf("Size() = %d,%d want 40,6", w, h)
	}
	var gotW, gotH int
	a.OnResize(func(w, h int) { gotW, gotH = w, h })
	sim.SetSize(77, 20)
	a.handleScreenEvent(tcell.NewEventResize(77, 20))
	if gotW != 77 || gotH != 20 {
		t.Fatalf("resize callback = %d,%d want 77,20", gotW, gotH)
	}
	a.RenderFrame()
	if w, h := a.Size(); w != 77 || h != 20 {
		t.Fatalf("Size() after resize/render = %d,%d want 77,20", w, h)
	}
}

func TestFocusedWidgetCanClaimTabBeforeFocusTraversal(t *testing.T) {
	a := New(Options{})
	root := core.NewNode("root")
	first := core.NewNode("first")
	second := core.NewNode("second")
	first.Focusable = true
	second.Focusable = true
	claimed := 0
	first.KeyFunc = func(n *core.Node, ev *core.KeyEvent) bool {
		if ev.Key == core.KeyTab {
			claimed++
			return true
		}
		return false
	}
	root.AddChild(first)
	root.AddChild(second)
	a.SetRoot(root)
	a.Focus(first)
	a.handleKey(core.KeyEvent{Key: core.KeyTab})
	if claimed != 1 || a.Focused() != first {
		t.Fatalf("claimed=%d focus=%v, want 1 and still first", claimed, a.Focused())
	}
}

func TestRunFrameIntervalCoalescesRenderRequests(t *testing.T) {
	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	defer sim.Fini()
	sim.SetSize(40, 10)

	a := New(Options{Screen: sim, FrameInterval: time.Hour})
	var draws atomic.Int32
	n := core.NewNode("counter")
	n.Style.Height = core.Px(1)
	n.DrawFunc = func(*core.Node, *core.DrawContext) { draws.Add(1) }
	a.root.AddChild(n)

	done := make(chan error, 1)
	go func() { done <- a.Run() }()
	select {
	case <-a.Ready():
	case <-time.After(2 * time.Second):
		t.Fatal("screen did not become ready")
	}
	base := draws.Load()
	for i := 0; i < 100; i++ {
		a.RequestRender()
	}
	time.Sleep(50 * time.Millisecond)
	if got := draws.Load(); got != base {
		t.Fatalf("frame interval did not coalesce dirty requests: draws went from %d to %d", base, got)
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

func TestSetTitleAppliesBeforeAndDuringRun(t *testing.T) {
	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	defer sim.Fini()
	sim.SetSize(40, 10)

	a := New(Options{Screen: sim, Title: "old title"})
	a.SetTitle("ggcode [glm-5.4]")

	done := make(chan error, 1)
	go func() { done <- a.Run() }()
	select {
	case <-a.Ready():
	case <-time.After(2 * time.Second):
		t.Fatal("screen did not become ready")
	}
	if got := sim.GetTitle(); got != "ggcode [glm-5.4]" {
		t.Fatalf("initial title = %q", got)
	}

	applied := make(chan struct{})
	a.Post(func() {
		a.SetTitle("ggcode [gpt-5.4]")
		close(applied)
	})
	select {
	case <-applied:
	case <-time.After(2 * time.Second):
		t.Fatal("title update was not applied")
	}
	if got := sim.GetTitle(); got != "ggcode [gpt-5.4]" {
		t.Fatalf("updated title = %q", got)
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
