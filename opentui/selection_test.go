package opentui

import (
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/topcheer/go-opentui/core"
	"github.com/topcheer/go-opentui/textutil"
	"github.com/topcheer/go-opentui/widgets"
)

func newSim(t *testing.T, w, h int) tcell.SimulationScreen {
	t.Helper()
	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	sim.SetSize(w, h)
	t.Cleanup(sim.Fini)
	return sim
}

func TestDragSelectionCopiesAndSuppressesClick(t *testing.T) {
	sim := newSim(t, 30, 6)
	a := New(Options{Screen: sim, Mouse: true})
	clicks := 0
	card := widgets.NewCard("card", widgets.CardOptions{
		Style:   core.Style{Bg: core.Palette(236)},
		OnClick: func() { clicks++ },
	})
	card.Node.Style.Width = core.Px(30)
	card.Node.Style.Height = core.Px(3)
	text := widgets.NewText("text", widgets.TextOptions{
		Text: "first line\nsecond line",
		Wrap: textutil.NoWrap,
	})
	card.Node.AddChild(text.Node)
	a.root.AddChild(card.Node)
	a.render()

	a.handleMouse(tcell.NewEventMouse(0, 0, tcell.Button1, 0))
	a.handleMouse(tcell.NewEventMouse(3, 0, tcell.Button1, 0))
	a.handleMouse(tcell.NewEventMouse(5, 1, tcell.Button1, 0))
	a.handleMouse(tcell.NewEventMouse(5, 1, tcell.ButtonNone, 0))

	if clicks != 0 {
		t.Fatalf("click fired during selection drag: %d", clicks)
	}
	if !a.SelectionActive() {
		t.Fatal("selection not active after drag")
	}
	want := "first line\nsecond"
	if got := a.SelectionText(); got != want {
		t.Fatalf("selection text %q want %q", got, want)
	}
	if got := string(sim.GetClipboardData()); got != want {
		t.Fatalf("clipboard %q want %q", got, want)
	}
	a.render()
	cell, _ := a.buf.CellAt(0, 0)
	if !cell.Style.Reverse {
		t.Fatal("selection highlight missing")
	}
	if c2, _ := a.buf.CellAt(10, 1); c2.Style.Reverse {
		t.Fatal("cell outside selection highlighted")
	}

	// A normal click afterwards clears the selection and still opens the row.
	a.handleMouse(tcell.NewEventMouse(1, 1, tcell.Button1, 0))
	a.handleMouse(tcell.NewEventMouse(1, 1, tcell.ButtonNone, 0))
	if clicks != 1 {
		t.Fatalf("click after selection: %d", clicks)
	}
	if a.SelectionActive() {
		t.Fatal("selection should clear on a new press")
	}
}

func TestDragWithinOneCellStillSuppressesClick(t *testing.T) {
	sim := newSim(t, 20, 4)
	a := New(Options{Screen: sim})
	clicks := 0
	card := widgets.NewCard("card", widgets.CardOptions{OnClick: func() { clicks++ }})
	card.Node.Style.Width = core.Px(20)
	card.Node.Style.Height = core.Px(2)
	card.Node.AddChild(widgets.NewText("t", widgets.TextOptions{Text: "abcdef"}).Node)
	a.root.AddChild(card.Node)
	a.render()

	a.handleMouse(tcell.NewEventMouse(0, 0, tcell.Button1, 0))
	a.handleMouse(tcell.NewEventMouse(1, 0, tcell.Button1, 0))
	a.handleMouse(tcell.NewEventMouse(1, 0, tcell.ButtonNone, 0))
	if clicks != 0 {
		t.Fatal("small drag must not synthesize a click")
	}
	if !a.SelectionActive() || a.SelectionText() != "ab" {
		t.Fatalf("selection %v %q", a.SelectionActive(), a.SelectionText())
	}
}

func TestScrollbarDragDoesNotSelect(t *testing.T) {
	sim := newSim(t, 20, 6)
	a := New(Options{Screen: sim})
	list := widgets.NewVirtualList("list", widgets.VirtualListOptions{
		FixedItemHeight: 1,
		ShowScrollbar:   true,
		Build:           func(index int) *core.Node { return core.NewNode("row") },
	})
	list.Node.Style.Width = core.Px(20)
	list.Node.Style.Height = core.Px(5)
	list.SetCount(20)
	a.root.AddChild(list.Node)
	a.render()

	a.handleMouse(tcell.NewEventMouse(19, 0, tcell.Button1, 0))
	a.handleMouse(tcell.NewEventMouse(19, 3, tcell.Button1, 0))
	a.handleMouse(tcell.NewEventMouse(19, 3, tcell.ButtonNone, 0))
	if a.SelectionActive() {
		t.Fatal("scrollbar drag must not start a text selection")
	}
	if list.Offset() == 0 {
		t.Fatal("scrollbar drag did not scroll")
	}
}

func TestKeyboardSelectionAndCopyShortcut(t *testing.T) {
	sim := newSim(t, 20, 3)
	a := New(Options{Screen: sim})
	in := widgets.NewInput("input", widgets.InputOptions{Value: "abc"})
	in.Node.Style.Width = core.Px(10)
	a.root.AddChild(in.Node)
	a.render()
	a.Focus(in.Node)

	a.handleKey(core.KeyEvent{Key: core.KeyLeft, Mods: core.ModShift})
	a.handleKey(core.KeyEvent{Key: core.KeyLeft, Mods: core.ModShift})
	if !a.SelectionActive() {
		t.Fatal("keyboard selection did not activate")
	}
	if got := a.SelectionText(); got != "bc" {
		t.Fatalf("keyboard selection %q", got)
	}
	a.handleKey(core.KeyEvent{Key: core.KeyRune, Rune: 'c', Mods: core.ModCtrl | core.ModShift})
	if got := string(sim.GetClipboardData()); got != "bc" {
		t.Fatalf("Ctrl+Shift+C copied %q", got)
	}
}

func dragCells(a *App, x1, y1, x2, y2 int) {
	a.handleMouse(tcell.NewEventMouse(x1, y1, tcell.Button1, 0))
	a.handleMouse(tcell.NewEventMouse(x2, y2, tcell.Button1, 0))
	a.handleMouse(tcell.NewEventMouse(x2, y2, tcell.ButtonNone, 0))
}

func TestDragSelectsInsideInputAndTextarea(t *testing.T) {
	sim := newSim(t, 30, 10)
	a := New(Options{Screen: sim, Mouse: true})
	in := widgets.NewInput("in", widgets.InputOptions{Value: "abcdef"})
	in.Node.Style.Width = core.Px(10)
	a.root.AddChild(in.Node)
	a.render()
	dragCells(a, 1, 0, 3, 0)
	if !a.SelectionActive() || a.SelectionText() != "bcd" {
		t.Fatalf("input selection active=%v text=%q", a.SelectionActive(), a.SelectionText())
	}
	if got := string(sim.GetClipboardData()); got != "bcd" {
		t.Fatalf("input clipboard %q", got)
	}

	a.ClearSelection()
	ta := widgets.NewTextarea("ta", widgets.TextareaOptions{Value: "line1\nline2"})
	ta.Node.Style.Width = core.Px(10)
	a.root.AddChild(ta.Node)
	a.render()
	y := ta.Node.Bounds.Y
	dragCells(a, 0, y, 3, y)
	if !a.SelectionActive() || a.SelectionText() != "line" {
		t.Fatalf("textarea selection active=%v text=%q", a.SelectionActive(), a.SelectionText())
	}
}

func TestDragSelectsInsideDialogContent(t *testing.T) {
	sim := newSim(t, 40, 14)
	a := New(Options{Screen: sim, Mouse: true})
	dlg := widgets.NewDialog(widgets.DialogOptions{ID: "detail", Title: "Detail"})
	body := widgets.NewText("body", widgets.TextOptions{Text: "dialog body text", Wrap: textutil.NoWrap})
	dlg.Body.AddChild(body.Node)
	a.PushLayer(dlg.Root, LayerOptions{})
	a.render()
	b := body.Node.Bounds
	if b.Empty() {
		t.Fatal("dialog body has empty bounds")
	}
	dragCells(a, b.X, b.Y, b.X+4, b.Y)
	if !a.SelectionActive() || a.SelectionText() != "dialo" {
		t.Fatalf("dialog selection active=%v text=%q", a.SelectionActive(), a.SelectionText())
	}
	if got := string(sim.GetClipboardData()); got != "dialo" {
		t.Fatalf("dialog clipboard %q", got)
	}
}

func TestMouseMotionFlags(t *testing.T) {
	all := New(Options{MouseMotion: MouseMotionAll})
	if fl := all.mouseFlags(); len(fl) != 1 || fl[0] != tcell.MouseMotionEvents {
		t.Fatalf("all flags %v", fl)
	}
	cell := New(Options{MouseMotion: MouseMotionCell})
	fl := cell.mouseFlags()
	if len(fl) != 2 || fl[0] != tcell.MouseButtonEvents || fl[1] != tcell.MouseDragEvents {
		t.Fatalf("cell flags %v", fl)
	}
}
