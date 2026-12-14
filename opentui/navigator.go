package opentui

import (
	"github.com/topcheer/go-opentui/core"
	"github.com/topcheer/go-opentui/route"
)

// ViewBinding associates a route with the widget tree and focus that serve it.
// Bindings for ordinary routes own a content Node; Navigator keeps only the
// topmost non-modal Node visible. Bindings with Modal set are pushed through
// App.PushLayer, so they stack over the base content and participate in layer
// focus, Esc, and z-order handling.
type ViewBinding struct {
	// Node is the screen subtree for the route. Modal bindings should supply
	// the dialog/panel root that will be passed to App.PushLayer.
	Node *core.Node
	// Focus is focused when the route becomes active. Nil clears focus for
	// non-modal views and lets App's layer focus stack handle restoration for
	// modal views.
	Focus *core.Node
	// Modal marks the binding as an overlay layer instead of base content.
	Modal bool
	// PassThrough is forwarded to App.PushLayer for modal bindings.
	PassThrough bool
	// Close dismisses a modal widget (for example Dialog.Close). It is passed
	// to App.PushLayer and called when Navigator.Pop closes the route.
	Close func()
	// OnShow runs after the route becomes active.
	OnShow func()
	// OnHide runs when the route is replaced, popped, or covered by another
	// base route.
	OnHide func()
	// OnClose runs after the route entry is removed, including when a modal
	// widget detaches its own root and App reconciles the layer stack.
	OnClose func()
}

type navEntry struct {
	route   route.Route
	binding ViewBinding
	layer   *Layer
}

// Navigator binds application routes to view nodes and keeps the corresponding
// visibility, modal layers, focus, and route stack in sync. It complements
// route.Stack with the widget/layer lifecycle that every routed app needs.
type Navigator struct {
	app      *App
	entries  []*navEntry
	bindings map[route.Route]ViewBinding
}

// NewNavigator returns a navigator attached to app. It registers a layer
// observer so modal routes removed outside the navigator (for example by
// Dialog.Close from a close button or backdrop click) are popped from the
// route stack and run their OnClose hook.
func NewNavigator(app *App) *Navigator {
	n := &Navigator{
		app:      app,
		bindings: make(map[route.Route]ViewBinding),
	}
	if app != nil {
		app.AddLayerObserver(n.layerRemoved)
	}
	return n
}

// Bind registers or replaces the binding for r. Bind routes before pushing
// them; re-binding a route is supported for dynamic dialogs recreated with the
// same route key.
func (n *Navigator) Bind(r route.Route, b ViewBinding) {
	if n == nil {
		return
	}
	n.bindings[r] = b
}

// Unbind removes the binding for r. Existing route entries are left alone and
// can still be popped; bindings are removed for future pushes.
func (n *Navigator) Unbind(r route.Route) {
	if n == nil {
		return
	}
	delete(n.bindings, r)
}

func (n *Navigator) sync() {
	if n != nil && n.app != nil {
		n.app.reconcileLayers()
	}
}

func (n *Navigator) topBaseEntry() *navEntry {
	for i := len(n.entries) - 1; i >= 0; i-- {
		if !n.entries[i].binding.Modal {
			return n.entries[i]
		}
	}
	return nil
}

func (n *Navigator) syncBaseVisibility() {
	var active *core.Node
	if e := n.topBaseEntry(); e != nil {
		active = e.binding.Node
	}
	nodes := make(map[*core.Node]bool)
	for _, b := range n.bindings {
		if !b.Modal && b.Node != nil {
			nodes[b.Node] = true
		}
	}
	for _, e := range n.entries {
		if !e.binding.Modal && e.binding.Node != nil {
			nodes[e.binding.Node] = true
		}
	}
	for node := range nodes {
		want := node == active
		if node.Visible != want {
			node.Visible = want
			node.MarkDirty()
		}
	}
	if active != nil && !active.Visible {
		active.Visible = true
		active.MarkDirty()
	}
}

func (n *Navigator) focusBase() {
	if n == nil || n.app == nil {
		return
	}
	e := n.topBaseEntry()
	if e == nil {
		return
	}
	if top := n.topEntry(); top != nil && top.binding.Modal {
		return
	}
	n.app.Focus(e.binding.Focus)
}

func (n *Navigator) topEntry() *navEntry {
	if len(n.entries) == 0 {
		return nil
	}
	return n.entries[len(n.entries)-1]
}

func (n *Navigator) removeEntryAt(i int) *navEntry {
	e := n.entries[i]
	n.entries = append(n.entries[:i], n.entries[i+1:]...)
	if e.binding.OnHide != nil {
		e.binding.OnHide()
	}
	if e.binding.OnClose != nil {
		e.binding.OnClose()
	}
	return e
}

func (n *Navigator) layerRemoved(l *Layer) {
	if n == nil || l == nil {
		return
	}
	for i, e := range n.entries {
		if e.layer == l {
			n.removeEntryAt(i)
			return
		}
	}
}

// Push activates r on top of the stack. Modal routes open a layer; an ordinary
// route becomes the visible base content and hides the previous base node.
func (n *Navigator) Push(r route.Route) bool {
	if n == nil || n.app == nil {
		return false
	}
	n.sync()
	b, ok := n.bindings[r]
	if !ok || b.Node == nil {
		return false
	}
	if b.Modal {
		if b.Node.ParentNode != nil && b.Node.ParentNode != n.app.Overlay() {
			return false
		}
		b.Node.Visible = true
		l := n.app.PushLayer(b.Node, LayerOptions{
			Focus:       b.Focus,
			Close:       b.Close,
			PassThrough: b.PassThrough,
		})
		if l == nil {
			return false
		}
		n.entries = append(n.entries, &navEntry{route: r, binding: b, layer: l})
		if b.OnShow != nil {
			b.OnShow()
		}
		return true
	}
	prev := n.topBaseEntry()
	n.entries = append(n.entries, &navEntry{route: r, binding: b})
	n.syncBaseVisibility()
	if prev != nil && prev.binding.OnHide != nil {
		prev.binding.OnHide()
	}
	if b.OnShow != nil {
		b.OnShow()
	}
	n.focusBase()
	return true
}

// Replace swaps the top route for r, keeping the stack depth. Replacing an
// active modal route closes that modal first, then activates r over the base.
func (n *Navigator) Replace(r route.Route) bool {
	if n == nil || n.app == nil {
		return false
	}
	n.sync()
	b, ok := n.bindings[r]
	if !ok || b.Node == nil {
		return false
	}
	if len(n.entries) == 0 {
		return n.Push(r)
	}
	top := n.topEntry()
	if top.binding.Modal {
		if !n.Pop() {
			return false
		}
		if b.Modal {
			return n.Push(r)
		}
		return n.Replace(r)
	}
	if top.route == r && top.binding.Node == b.Node {
		top.binding = b
		n.syncBaseVisibility()
		n.focusBase()
		return true
	}
	old := *top
	n.entries[len(n.entries)-1] = &navEntry{route: r, binding: b}
	n.syncBaseVisibility()
	if old.binding.OnHide != nil {
		old.binding.OnHide()
	}
	if old.binding.OnClose != nil {
		old.binding.OnClose()
	}
	if b.OnShow != nil {
		b.OnShow()
	}
	n.focusBase()
	return true
}

// Pop removes the top route. Modal routes are closed through their Close hook
// (or detached from the layer stack when Close is nil); ordinary routes restore
// the previous base view and call its OnShow hook when one exists.
func (n *Navigator) Pop() bool {
	if n == nil || n.app == nil {
		return false
	}
	n.sync()
	top := n.topEntry()
	if top == nil {
		return false
	}
	if top.binding.Modal {
		if top.layer != nil {
			if top.binding.Close != nil {
				top.binding.Close()
			}
			n.app.reconcileLayers()
			if n.app.layerIndex(top.layer) >= 0 {
				n.app.PopLayer(top.layer)
			}
		}
		for i, e := range n.entries {
			if e == top {
				n.removeEntryAt(i)
				break
			}
		}
		return true
	}
	n.removeEntryAt(len(n.entries) - 1)
	n.syncBaseVisibility()
	n.focusBase()
	if base := n.topBaseEntry(); base != nil && base.binding.OnShow != nil {
		base.binding.OnShow()
	}
	return true
}

// Top reconciles detached layers and returns the current route.
func (n *Navigator) Top() (route.Route, bool) {
	if n == nil {
		return route.Route{}, false
	}
	n.sync()
	if top := n.topEntry(); top != nil {
		return top.route, true
	}
	return route.Route{}, false
}

// All reconciles detached layers and returns a copy of the route stack in
// bottom-to-top order.
func (n *Navigator) All() []route.Route {
	if n == nil {
		return nil
	}
	n.sync()
	out := make([]route.Route, len(n.entries))
	for i, e := range n.entries {
		out[i] = e.route
	}
	return out
}

// Len reconciles detached layers and returns the number of routes on the stack.
func (n *Navigator) Len() int {
	if n == nil {
		return 0
	}
	n.sync()
	return len(n.entries)
}
