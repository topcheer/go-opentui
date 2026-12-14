package opentui

import (
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/topcheer/go-opentui/core"
	"github.com/topcheer/go-opentui/widgets"
)

func TestFocusStackPushPop(t *testing.T) {
	a := New(Options{})
	root := core.NewNode("root")
	a.SetRoot(root)
	in1 := widgets.NewInput("in1", widgets.InputOptions{})
	in2 := widgets.NewInput("in2", widgets.InputOptions{})
	root.AddChild(in1.Node)
	root.AddChild(in2.Node)
	a.Focus(in1.Node)

	fs := a.FocusStack()
	fs.Push(in2.Node)
	if a.Focused() != in2.Node {
		t.Fatal("push did not focus new node")
	}
	if fs.Depth() != 1 || fs.Peek() != in1.Node {
		t.Fatalf("depth %d peek %v", fs.Depth(), fs.Peek())
	}
	if got := fs.Pop(); got != in1.Node || a.Focused() != in1.Node {
		t.Fatalf("pop restored %v focused %v", got, a.Focused())
	}
	if fs.Depth() != 0 {
		t.Fatalf("depth after pop %d", fs.Depth())
	}
	// A hidden saved target is skipped rather than restoring focus to it.
	fs.Push(in2.Node)
	in1.Node.Visible = false
	if got := fs.Pop(); got != nil || a.Focused() != nil {
		t.Fatalf("expected hidden target skipped, got %v focused %v", got, a.Focused())
	}
}

func TestNestedDialogsEscUnwindRestoresFocus(t *testing.T) {
	a := New(Options{})
	root := core.NewNode("root")
	a.SetRoot(root)
	composer := widgets.NewInput("composer", widgets.InputOptions{})
	root.AddChild(composer.Node)
	a.Focus(composer.Node)

	detail := widgets.NewDialog(widgets.DialogOptions{ID: "detail", Title: "Detail"})
	field1 := widgets.NewInput("detail.field", widgets.InputOptions{})
	detail.Body.AddChild(field1.Node)
	a.PushLayer(detail.Root, LayerOptions{Focus: field1.Node, Close: detail.Close})

	palette := widgets.NewDialog(widgets.DialogOptions{ID: "palette", Title: "Palette"})
	field2 := widgets.NewInput("palette.field", widgets.InputOptions{})
	palette.Body.AddChild(field2.Node)
	l2 := a.PushLayer(palette.Root, LayerOptions{Focus: field2.Node, Close: palette.Close})
	if a.Focused() != field2.Node {
		t.Fatal("palette did not take focus")
	}
	if len(a.Layers()) != 2 {
		t.Fatalf("layers %d", len(a.Layers()))
	}
	// Typing must only reach the top layer.
	a.handleKey(core.KeyEvent{Key: core.KeyRune, Rune: 'x'})
	if field2.Value() != "x" || field1.Value() != "" || composer.Value() != "" {
		t.Fatalf("values %q %q %q", field2.Value(), field1.Value(), composer.Value())
	}
	// Esc closes the palette and returns focus to the detail dialog.
	a.handleKey(core.KeyEvent{Key: core.KeyEsc})
	if palette.Root.ParentNode != nil {
		t.Fatal("palette root still attached")
	}
	if len(a.Layers()) != 1 {
		t.Fatalf("layers after palette close %d", len(a.Layers()))
	}
	if a.Focused() != field1.Node {
		t.Fatalf("focus after palette close %v", a.Focused())
	}
	if a.PopLayer(l2) {
		t.Fatal("closed layer still poppable")
	}
	// Esc closes the detail dialog and restores the composer focus.
	a.handleKey(core.KeyEvent{Key: core.KeyEsc})
	if detail.Root.ParentNode != nil || len(a.Layers()) != 0 {
		t.Fatalf("detail still open: layers %d", len(a.Layers()))
	}
	if a.Focused() != composer.Node {
		t.Fatalf("focus after detail close %v", a.Focused())
	}
}

func TestHiddenLayerNeverReceivesKeys(t *testing.T) {
	a := New(Options{})
	root := core.NewNode("root")
	a.SetRoot(root)
	base := widgets.NewInput("base", widgets.InputOptions{})
	root.AddChild(base.Node)
	a.Focus(base.Node)

	dlg := widgets.NewDialog(widgets.DialogOptions{ID: "dlg", Title: "Dialog"})
	field := widgets.NewInput("field", widgets.InputOptions{})
	dlg.Body.AddChild(field.Node)
	a.PushLayer(dlg.Root, LayerOptions{Focus: field.Node, Close: dlg.Close})

	// Global keymap commands stay active while a dialog is open.
	hit := 0
	a.Keymap().Bind("ctrl+p", "test.palette")
	a.Keymap().On("test.palette", func() { hit++ })
	a.handleKey(core.KeyEvent{Key: core.KeyRune, Rune: 'p', Mods: core.ModCtrl})
	if hit != 1 || base.Value() != "" || field.Value() != "" {
		t.Fatalf("keymap hit %d base %q field %q", hit, base.Value(), field.Value())
	}

	// A layer with no focus clears focus; keys must not fall through to the
	// hidden root input.
	dlg2 := widgets.NewDialog(widgets.DialogOptions{ID: "dlg2", Title: "Dialog 2"})
	field2 := widgets.NewInput("field2", widgets.InputOptions{})
	dlg2.Body.AddChild(field2.Node)
	a.PushLayer(dlg2.Root, LayerOptions{Close: dlg2.Close})
	if a.Focused() != nil {
		t.Fatalf("expected nil focus, got %v", a.Focused())
	}
	a.handleKey(core.KeyEvent{Key: core.KeyRune, Rune: 'z'})
	if base.Value() != "" || field.Value() != "" || field2.Value() != "" {
		t.Fatalf("hidden inputs received keys: %q %q %q", base.Value(), field.Value(), field2.Value())
	}
	// Tab cycles inside the top layer only (the dialog close button is
	// focusable too, so walk the cycle until the input is reached).
	sawField := false
	for i := 0; i < 6; i++ {
		a.handleKey(core.KeyEvent{Key: core.KeyTab})
		if a.Focused() == base.Node || a.Focused() == field.Node {
			t.Fatalf("tab escaped top layer to %v", a.Focused())
		}
		if a.Focused() == field2.Node {
			sawField = true
			break
		}
	}
	if !sawField {
		t.Fatalf("tab never focused top-layer input, last focus %v", a.Focused())
	}
	// Esc with nil focus unwinds the top layer through its Close callback.
	a.handleKey(core.KeyEvent{Key: core.KeyEsc})
	if dlg2.Root.ParentNode != nil {
		t.Fatal("top layer was not closed by Esc")
	}
	if len(a.Layers()) != 1 || a.Focused() != field.Node {
		t.Fatalf("layers %d focus %v", len(a.Layers()), a.Focused())
	}
}

func TestModalLayerHitTestingAndBackdropDismiss(t *testing.T) {
	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	sim.SetSize(40, 12)
	defer sim.Fini()

	a := New(Options{Screen: sim})
	baseClicks := 0
	base := widgets.NewCard("base", widgets.CardOptions{OnClick: func() { baseClicks++ }})
	base.Node.Style.Width = core.Percent(100)
	base.Node.Style.Height = core.Percent(100)
	a.root.AddChild(base.Node)

	panel := core.NewNode("panel")
	panel.AcceptsMouse = true
	panel.Style.Width = core.Px(12)
	panel.Style.Height = core.Px(4)
	closed := 0
	a.PushLayer(panel, LayerOptions{Close: func() { closed++ }})
	a.render()
	if got := a.hitTest(1, 1); got != panel {
		t.Fatalf("inside layer hit %v", got)
	}
	if got := a.hitTest(30, 10); got != nil {
		t.Fatalf("modal miss hit %v", got)
	}
	// Pressing outside a partial modal layer dismisses it and does not click
	// through to the hidden root.
	a.handleMouse(tcell.NewEventMouse(30, 10, tcell.Button1, 0))
	a.handleMouse(tcell.NewEventMouse(30, 10, tcell.ButtonNone, 0))
	if closed != 1 || len(a.Layers()) != 0 {
		t.Fatalf("closed %d layers %d", closed, len(a.Layers()))
	}
	if baseClicks != 0 {
		t.Fatalf("hidden root clicked %d times", baseClicks)
	}
}
