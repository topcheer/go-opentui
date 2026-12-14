package opentui

import "github.com/topcheer/go-opentui/core"

// FocusStack remembers previous focus targets so layers and dialogs can
// restore focus when they close. Push saves the currently focused node before
// focusing a new one; Pop restores the most recent target that is still
// attached and visible.
type FocusStack struct {
	app     *App
	entries []focusEntry
}

type focusEntry struct {
	node  *core.Node
	layer *Layer
}

// Push saves the current focus and focuses n. Passing nil saves the current
// focus and clears it.
func (fs *FocusStack) Push(n *core.Node) {
	if fs == nil || fs.app == nil {
		return
	}
	fs.entries = append(fs.entries, focusEntry{node: fs.app.focus})
	fs.app.Focus(n)
}

// Pop restores the most recently saved focus, skipping entries whose node was
// detached or hidden in the meantime. It returns the restored node (possibly
// nil) or nil when the stack is empty.
func (fs *FocusStack) Pop() *core.Node {
	if fs == nil || fs.app == nil {
		return nil
	}
	for len(fs.entries) > 0 {
		i := len(fs.entries) - 1
		e := fs.entries[i]
		fs.entries = fs.entries[:i]
		if fs.app.focusAlive(e.node) {
			fs.app.Focus(e.node)
			return e.node
		}
	}
	fs.app.Focus(nil)
	return nil
}

// Peek returns the node that Pop would restore next, without changing focus.
func (fs *FocusStack) Peek() *core.Node {
	if fs == nil || len(fs.entries) == 0 {
		return nil
	}
	return fs.entries[len(fs.entries)-1].node
}

// Depth reports how many saved focus entries are on the stack.
func (fs *FocusStack) Depth() int {
	if fs == nil {
		return 0
	}
	return len(fs.entries)
}

func (fs *FocusStack) pushLayer(l *Layer, n *core.Node) {
	fs.entries = append(fs.entries, focusEntry{node: fs.app.focus, layer: l})
	fs.app.Focus(n)
}

func (fs *FocusStack) popLayer(l *Layer) {
	if fs == nil || fs.app == nil {
		return
	}
	for i := len(fs.entries) - 1; i >= 0; i-- {
		if fs.entries[i].layer != l {
			continue
		}
		target := fs.entries[i].node
		fs.entries = append(fs.entries[:i], fs.entries[i+1:]...)
		if fs.app.focusAlive(target) {
			fs.app.Focus(target)
		} else {
			fs.app.Focus(nil)
		}
		return
	}
}

// removeLayer drops the focus entry belonging to l. Saved focus targets of
// higher layers that lived inside l fall back to the focus that preceded l.
func (fs *FocusStack) removeLayer(l *Layer) {
	if fs == nil || len(fs.entries) == 0 {
		return
	}
	idx := -1
	var saved *core.Node
	for i, e := range fs.entries {
		if e.layer == l {
			idx = i
			saved = e.node
			break
		}
	}
	if idx < 0 {
		return
	}
	fs.entries = append(fs.entries[:idx], fs.entries[idx+1:]...)
	for i := idx; i < len(fs.entries); i++ {
		if fs.entries[i].layer != nil && !fs.app.focusAlive(fs.entries[i].node) {
			fs.entries[i].node = saved
		}
	}
}

// focusAlive reports whether n can still hold focus. A nil node is valid and
// means "no focus".
func (a *App) focusAlive(n *core.Node) bool {
	if n == nil {
		return true
	}
	for cur := n; cur != nil; cur = cur.ParentNode {
		if !cur.Visible {
			return false
		}
		if cur == a.root || cur == a.overlay {
			return true
		}
	}
	return false
}

// LayerOptions configures a layer pushed onto the app's panel stack.
type LayerOptions struct {
	// Focus is focused when the layer opens. The previously focused node is
	// saved and restored when the layer closes. A nil Focus clears focus
	// while the layer is on top, so hidden layers never receive keys.
	Focus *core.Node
	// Close dismisses the layer's widget (for example Dialog.Close). It is
	// called when Esc unwinds the top layer. When nil, Esc detaches the layer
	// node directly.
	Close func()
	// PassThrough lets pointer events outside the layer node fall through to
	// lower layers and the root. The default (modal) swallows them.
	PassThrough bool
	// OnClose runs once after the app removes the layer. Widgets that manage
	// their own lifecycle (Dialog) normally use their own OnClose callback.
	OnClose func()
}

// Layer is one entry on the app's panel stack.
type Layer struct {
	Node        *core.Node
	Close       func()
	PassThrough bool
	OnClose     func()
	closed      bool
}

// FocusStack returns the app's focus history stack.
func (a *App) FocusStack() *FocusStack {
	return a.focusStack
}

// PushLayer adds node on top of the panel stack, moves focus to opts.Focus
// while saving the previous focus, and returns the layer handle.
func (a *App) PushLayer(node *core.Node, opts LayerOptions) *Layer {
	if node == nil {
		return nil
	}
	a.reconcileLayers()
	if node.ParentNode != nil && node.ParentNode != a.overlay {
		return nil
	}
	if node.ParentNode == a.overlay {
		// Move to the end so the new layer draws and hit-tests above older
		// layers.
		if n := len(a.overlay.ChildNodes); n == 0 || a.overlay.ChildNodes[n-1] != node {
			a.overlay.RemoveChild(node)
			a.overlay.AddChild(node)
		}
	} else {
		a.overlay.AddChild(node)
	}
	l := &Layer{Node: node, Close: opts.Close, PassThrough: opts.PassThrough, OnClose: opts.OnClose}
	a.layers = append(a.layers, l)
	a.focusStack.pushLayer(l, opts.Focus)
	a.raiseToastHost()
	a.RequestRender()
	return l
}

// TopLayer returns the topmost layer, or nil when none is open.
func (a *App) TopLayer() *Layer {
	if len(a.layers) == 0 {
		return nil
	}
	return a.layers[len(a.layers)-1]
}

// Layers returns a copy of the panel stack in bottom-to-top order.
func (a *App) Layers() []*Layer {
	out := make([]*Layer, len(a.layers))
	copy(out, a.layers)
	return out
}

// AddLayerObserver registers fn to run after a layer is removed from the app's
// panel stack, including layers whose node detached itself (for example
// Dialog.Close) and layers popped directly with PopLayer. Observers run before
// the layer's OnClose hook so higher-level bookkeeping such as Navigator route
// entries is already updated when widget cleanup runs.
func (a *App) AddLayerObserver(fn func(*Layer)) {
	if fn != nil {
		a.layerHooks = append(a.layerHooks, fn)
	}
}

// PopLayer removes l from the stack, detaches its node, restores focus and
// runs its OnClose hook. It does not invoke l.Close; use CloseTopLayer when
// closing through the widget's own dismiss path.
func (a *App) PopLayer(l *Layer) bool {
	if l == nil {
		return false
	}
	a.reconcileLayers()
	for i, cur := range a.layers {
		if cur == l {
			a.removeLayerAt(i)
			return true
		}
	}
	return false
}

// CloseTopLayer dismisses the top layer. If the layer has a Close callback it
// is invoked (so Dialog.Close runs its cleanup and removes its node); any
// remaining layer entry is then removed and focus restored.
func (a *App) CloseTopLayer() bool {
	a.reconcileLayers()
	top := a.TopLayer()
	if top == nil {
		return false
	}
	if top.Close != nil {
		top.Close()
		a.reconcileLayers()
		if a.layerIndex(top) >= 0 {
			a.removeLayerAt(a.layerIndex(top))
		}
		return true
	}
	return a.PopLayer(top)
}

func (a *App) layerIndex(l *Layer) int {
	for i, cur := range a.layers {
		if cur == l {
			return i
		}
	}
	return -1
}

func (a *App) removeLayerAt(i int) *Layer {
	l := a.layers[i]
	a.layers = append(a.layers[:i], a.layers[i+1:]...)
	if l.Node != nil && l.Node.ParentNode == a.overlay {
		a.overlay.RemoveChild(l.Node)
	}
	wasTop := i == len(a.layers)
	if wasTop {
		a.focusStack.popLayer(l)
	} else {
		a.focusStack.removeLayer(l)
	}
	if len(a.layerHooks) > 0 {
		hooks := make([]func(*Layer), len(a.layerHooks))
		copy(hooks, a.layerHooks)
		for _, fn := range hooks {
			fn(l)
		}
	}
	if l.OnClose != nil && !l.closed {
		l.closed = true
		l.OnClose()
	}
	a.RequestRender()
	return l
}

// reconcileLayers drops layers whose node was detached outside the app (for
// example by Dialog.Close) and restores their saved focus.
func (a *App) reconcileLayers() {
	changed := false
	for i := len(a.layers) - 1; i >= 0; i-- {
		l := a.layers[i]
		if l.Node == nil || l.Node.ParentNode != a.overlay {
			a.removeLayerAt(i)
			changed = true
		}
	}
	if changed {
		a.RequestRender()
	}
}

// activeScope is the subtree allowed to receive focus cycling and key events.
func (a *App) activeScope() *core.Node {
	if len(a.layers) > 0 {
		return a.layers[len(a.layers)-1].Node
	}
	if a.overlayInteractive() {
		return a.overlay
	}
	return a.root
}

// focusInActiveScope reports whether the focused node is attached, visible
// and inside the active layer (or root when no layer is open).
func (a *App) focusInActiveScope() bool {
	if a.focus == nil {
		return false
	}
	scope := a.activeScope()
	if scope == nil {
		return false
	}
	for cur := a.focus; cur != nil; cur = cur.ParentNode {
		if !cur.Visible {
			return false
		}
		if cur == scope {
			return true
		}
	}
	return false
}

// dismissModalOutside closes a partial modal layer when a press lands outside
// its bounds. Full-screen backdrops (such as Dialog) handle their own clicks.
func (a *App) dismissModalOutside(x, y int) bool {
	top := a.TopLayer()
	if top == nil || top.PassThrough || top.Node == nil || top.Close == nil {
		return false
	}
	if top.Node.Bounds.Contains(x, y) {
		return false
	}
	return a.CloseTopLayer()
}
