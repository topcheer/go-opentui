package opentui

import (
	"testing"

	"github.com/topcheer/go-opentui/core"
	"github.com/topcheer/go-opentui/route"
)

func navTestNode(app *App, id string) *core.Node {
	n := core.NewNode(id)
	n.Style.Width = core.Percent(100)
	n.Style.Height = core.Percent(100)
	n.Focusable = true
	app.Root().AddChild(n)
	return n
}

func TestNavigatorBaseVisibilityFocusAndCallbacks(t *testing.T) {
	sim := newSim(t, 30, 8)
	app := New(Options{Screen: sim})
	nav := NewNavigator(app)
	a := navTestNode(app, "a")
	b := navTestNode(app, "b")

	shows, hides, closes := map[string]int{}, map[string]int{}, map[string]int{}
	sessionRoute := route.Route{Kind: route.Session, ID: "a"}
	filesRoute := route.Route{Kind: route.Panel, ID: "files"}
	nav.Bind(sessionRoute, ViewBinding{
		Node: a, Focus: a,
		OnShow:  func() { shows["a"]++ },
		OnHide:  func() { hides["a"]++ },
		OnClose: func() { closes["a"]++ },
	})
	nav.Bind(filesRoute, ViewBinding{
		Node: b, Focus: b,
		OnShow:  func() { shows["b"]++ },
		OnHide:  func() { hides["b"]++ },
		OnClose: func() { closes["b"]++ },
	})

	if !nav.Push(sessionRoute) {
		t.Fatal("push session failed")
	}
	if !a.Visible || b.Visible {
		t.Fatalf("visibility after session push: a=%v b=%v", a.Visible, b.Visible)
	}
	if app.Focused() != a {
		t.Fatalf("focus after session push = %v want a", app.Focused())
	}
	if shows["a"] != 1 || nav.Len() != 1 {
		t.Fatalf("show a=%d len=%d", shows["a"], nav.Len())
	}

	if !nav.Push(filesRoute) {
		t.Fatal("push files failed")
	}
	if a.Visible || !b.Visible {
		t.Fatalf("visibility after files push: a=%v b=%v", a.Visible, b.Visible)
	}
	if app.Focused() != b {
		t.Fatalf("focus after files push = %v want b", app.Focused())
	}
	if hides["a"] != 1 || shows["b"] != 1 {
		t.Fatalf("callbacks hides[a]=%d shows[b]=%d", hides["a"], shows["b"])
	}

	if !nav.Pop() {
		t.Fatal("pop files failed")
	}
	if !a.Visible || b.Visible {
		t.Fatalf("visibility after pop: a=%v b=%v", a.Visible, b.Visible)
	}
	if app.Focused() != a {
		t.Fatalf("focus after pop = %v want a", app.Focused())
	}
	if hides["b"] != 1 || closes["b"] != 1 || shows["a"] != 2 {
		t.Fatalf("callbacks hides[b]=%d closes[b]=%d shows[a]=%d", hides["b"], closes["b"], shows["a"])
	}

	if !nav.Replace(filesRoute) {
		t.Fatal("replace with files failed")
	}
	if a.Visible || !b.Visible {
		t.Fatalf("visibility after replace: a=%v b=%v", a.Visible, b.Visible)
	}
	if closes["a"] != 1 || shows["b"] != 2 || nav.Len() != 1 {
		t.Fatalf("replace callbacks closes[a]=%d shows[b]=%d len=%d", closes["a"], shows["b"], nav.Len())
	}
	top, ok := nav.Top()
	if !ok || top != filesRoute {
		t.Fatalf("top = %v ok=%v want %v", top, ok, filesRoute)
	}
}

func TestNavigatorModalLayersAndExternalClose(t *testing.T) {
	sim := newSim(t, 30, 8)
	app := New(Options{Screen: sim})
	nav := NewNavigator(app)
	base := navTestNode(app, "base")
	modal1 := core.NewNode("modal1")
	modal1.Style.Width = core.Percent(100)
	modal1.Style.Height = core.Percent(100)
	modal2 := core.NewNode("modal2")
	modal2.Style.Width = core.Percent(100)
	modal2.Style.Height = core.Percent(100)

	baseRoute := route.Route{Kind: route.Session, ID: "base"}
	modalRoute1 := route.Route{Kind: route.Dialog, ID: "one"}
	modalRoute2 := route.Route{Kind: route.Dialog, ID: "two"}
	closes, hides := map[string]int{}, map[string]int{}
	nav.Bind(baseRoute, ViewBinding{Node: base, Focus: base})
	nav.Bind(modalRoute1, ViewBinding{
		Node: modal1, Focus: base, Modal: true,
		OnShow:  func() { hides["show1"]++ },
		OnHide:  func() { hides["hide1"]++ },
		OnClose: func() { closes["one"]++ },
	})
	nav.Bind(modalRoute2, ViewBinding{
		Node: modal2, Focus: base, Modal: true,
		OnClose: func() { closes["two"]++ },
	})
	if !nav.Push(baseRoute) || !nav.Push(modalRoute1) {
		t.Fatal("push base/modal failed")
	}
	if base.Visible != true {
		t.Fatal("base hidden by modal")
	}
	if len(app.Layers()) != 1 || app.TopLayer().Node != modal1 {
		t.Fatalf("layers=%d top=%v", len(app.Layers()), app.TopLayer())
	}
	if hides["show1"] != 1 {
		t.Fatalf("modal OnShow=%d", hides["show1"])
	}
	if !nav.Pop() {
		t.Fatal("pop modal failed")
	}
	if len(app.Layers()) != 0 || closes["one"] != 1 || hides["hide1"] != 1 {
		t.Fatalf("after modal pop layers=%d closes=%d hides=%d", len(app.Layers()), closes["one"], hides["hide1"])
	}
	if app.Focused() != base {
		t.Fatalf("focus after modal pop = %v want base", app.Focused())
	}
	top, ok := nav.Top()
	if !ok || top != baseRoute {
		t.Fatalf("top after modal pop = %v ok=%v", top, ok)
	}

	// A modal that detaches its own node is popped once App reconciles layers.
	if !nav.Push(modalRoute1) {
		t.Fatal("re-push modal1 failed")
	}
	modal1.ParentNode.RemoveChild(modal1)
	top, ok = nav.Top()
	if !ok || top != baseRoute {
		t.Fatalf("top after external detach = %v ok=%v", top, ok)
	}
	if closes["one"] != 2 || len(app.Layers()) != 0 {
		t.Fatalf("external detach closes=%d layers=%d", closes["one"], len(app.Layers()))
	}

	// Replacing a modal closes it and opens the new modal over the base.
	if !nav.Push(modalRoute1) || !nav.Replace(modalRoute2) {
		t.Fatal("push/replace modal failed")
	}
	if closes["one"] != 3 || closes["two"] != 0 {
		t.Fatalf("modal replace closes one=%d two=%d", closes["one"], closes["two"])
	}
	if len(app.Layers()) != 1 || app.TopLayer().Node != modal2 {
		t.Fatalf("modal replace layers=%d top=%v", len(app.Layers()), app.TopLayer())
	}
	if !nav.Pop() || closes["two"] != 1 {
		t.Fatalf("pop modal2 closes=%d", closes["two"])
	}
}

func TestNavigatorPopModalWithoutDetachAndUnbind(t *testing.T) {
	sim := newSim(t, 30, 8)
	app := New(Options{Screen: sim})
	nav := NewNavigator(app)
	modal := core.NewNode("modal")
	modal.Style.Width = core.Percent(100)
	modal.Style.Height = core.Percent(100)
	closeCalls, closeHooks := 0, 0
	r := route.Route{Kind: route.Dialog, ID: "d"}
	nav.Bind(r, ViewBinding{
		Node: modal, Modal: true,
		Close:   func() { closeCalls++ },
		OnClose: func() { closeHooks++ },
	})
	if !nav.Push(r) {
		t.Fatal("push modal failed")
	}
	if !nav.Pop() {
		t.Fatal("pop modal failed")
	}
	if closeCalls != 1 || closeHooks != 1 {
		t.Fatalf("closeCalls=%d closeHooks=%d", closeCalls, closeHooks)
	}
	missing := route.Route{Kind: route.Panel, ID: "missing"}
	if nav.Push(missing) {
		t.Fatal("push missing route succeeded")
	}
	nav.Unbind(r)
	if nav.Push(r) {
		t.Fatal("push after unbind succeeded")
	}
}
