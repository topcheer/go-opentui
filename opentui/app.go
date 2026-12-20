package opentui

import (
	"bytes"
	"crypto/sha1"
	"fmt"
	"image"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/topcheer/go-opentui/core"
	"github.com/topcheer/go-opentui/imageproto"
	"github.com/topcheer/go-opentui/keymap"
	"github.com/topcheer/go-opentui/layout"
)

// MouseMotion selects which terminal mouse-motion reports are requested.
type MouseMotion uint8

const (
	// MouseMotionAll reports every motion event, enabling hover tracking
	// (terminal mode 1003). This is the default.
	MouseMotionAll MouseMotion = iota
	// MouseMotionCell reports button presses and drags only, without idle
	// motion events. Hover styling is not delivered in this mode.
	MouseMotionCell
)

type Options struct {
	Mouse          bool
	MouseMotion    MouseMotion
	SelectionStyle core.Style
	Title          string
	Screen         tcell.Screen
	// FrameInterval caps the interactive render rate. Scrolling can deliver
	// hundreds of wheel events per second; without a cap each one triggers a
	// full layout/draw/blit pass and burns a full core. Zero disables the cap;
	// 16ms is a good default for terminal UIs (~60fps).
	FrameInterval time.Duration
}

type mouseState struct {
	buttons     core.ButtonMask
	hovered     *core.Node
	pressTarget *core.Node
	pressX      int
	pressY      int
	pressButton core.Button
	lastTarget  *core.Node
	lastClick   time.Time
}

type App struct {
	opts        Options
	screen      tcell.Screen
	root        *core.Node
	overlay     *core.Node
	keys        *keymap.Registry
	focus       *core.Node
	focusStack  *FocusStack
	layers      []*Layer
	layerHooks  []func(*Layer)
	resizeHooks []func(w, h int)
	buf         *core.Buffer
	layoutRoot  *core.Node

	events  chan tcell.Event
	dirty   chan struct{}
	post    chan func()
	quit    chan struct{}
	quitOn  sync.Once
	ready   chan struct{}
	readyOn sync.Once
	running atomic.Bool

	animMu     sync.Mutex
	anims      map[uint64]*animTicker
	nextAnimID uint64
	animCh     chan struct{}

	toastHost *core.Node
	toasts    []*toastEntry
	toastSeq  int

	pasting bool
	mouse   mouseState
	sel     selectionState

	imageDraws     []core.ImageDraw
	imageSignature string
	imageDrawn     bool
	imageInfo      map[string]*imageState
	sixelCache     map[string][]byte
	imagePlan      *imageproto.Plan
	imageAutoPlan  *imageproto.Plan
	imagePlanUsed  imageproto.Plan
	cursorVisible  bool
	cursorX        int
	cursorY        int
	lastRender     time.Time
}

func New(opts Options) *App {
	a := &App{
		opts:   opts,
		screen: opts.Screen,
		keys:   keymap.New(),
		events: make(chan tcell.Event, 64),
		dirty:  make(chan struct{}, 1),
		post:   make(chan func(), 256),
		quit:   make(chan struct{}),
		ready:  make(chan struct{}),
		animCh: make(chan struct{}, 1),
	}
	a.focusStack = &FocusStack{app: a}
	a.root = core.NewNode("root")
	a.root.Style.Direction = core.Column
	a.root.SetNotifyDirty(a.RequestRender)
	a.overlay = core.NewNode("overlay")
	a.overlay.Style.Direction = core.Column
	a.overlay.Style.AlignItems = core.AlignStretch
	a.overlay.AcceptsMouse = false
	a.overlay.SetNotifyDirty(a.RequestRender)
	a.RequestRender()
	return a
}

func (a *App) Root() *core.Node {
	return a.root
}

func (a *App) Overlay() *core.Node {
	return a.overlay
}

func (a *App) Keymap() *keymap.Registry {
	return a.keys
}

func (a *App) SetRoot(n *core.Node) {
	if n == nil || n == a.root {
		return
	}
	if a.root != nil {
		a.root.SetNotifyDirty(nil)
	}
	a.root = n
	n.SetNotifyDirty(a.RequestRender)
	if a.focus != nil && a.focus != n {
		a.focus.Focused = false
		a.focus = nil
	}
	a.RequestRender()
}

func (a *App) Focus(n *core.Node) {
	if a.focus == n {
		return
	}
	if a.focus != nil {
		a.focus.Focused = false
		a.focus.MarkDirty()
	}
	a.focus = n
	if n != nil {
		n.Focused = true
		n.MarkDirty()
	}
	a.RequestRender()
}

func (a *App) Focused() *core.Node {
	return a.focus
}

// LinkAt returns the hyperlink metadata stored on the last rendered cell at
// (x, y), or "" when the cell has no link.
func (a *App) LinkAt(x, y int) string {
	if a.buf == nil {
		return ""
	}
	return a.buf.LinkAt(x, y)
}

func (a *App) Ready() <-chan struct{} {
	return a.ready
}

// Size reports the current terminal dimensions, or 0,0 before the screen is
// initialized.
func (a *App) Size() (int, int) {
	if a == nil {
		return 0, 0
	}
	if a.buf != nil {
		return a.buf.W, a.buf.H
	}
	if a.screen != nil {
		return a.screen.Size()
	}
	return 0, 0
}

// OnResize registers a callback invoked from the event loop after a terminal
// resize event and once the initial screen size is known. Callbacks run
// before the next render.
func (a *App) OnResize(fn func(w, h int)) {
	if a == nil || fn == nil {
		return
	}
	a.resizeHooks = append(a.resizeHooks, fn)
}

func (a *App) RequestRender() {
	select {
	case a.dirty <- struct{}{}:
	default:
	}
}

func (a *App) Post(fn func()) {
	if fn == nil {
		return
	}
	a.post <- fn
}

func (a *App) Quit() {
	a.quitOn.Do(func() {
		close(a.quit)
		if a.screen != nil && a.running.Load() {
			a.screen.PostEvent(tcell.NewEventInterrupt(nil))
		}
	})
}

func (a *App) Run() error {
	if a.running.Load() {
		return nil
	}
	if a.screen == nil {
		s, err := tcell.NewScreen()
		if err != nil {
			return err
		}
		a.screen = s
	}
	if err := a.screen.Init(); err != nil {
		return err
	}
	if len(a.resizeHooks) > 0 {
		if w, h := a.screen.Size(); w > 0 && h > 0 {
			for _, fn := range a.resizeHooks {
				fn(w, h)
			}
		}
	}
	a.running.Store(true)
	defer func() {
		a.clearImages()
		a.running.Store(false)
		a.screen.Fini()
	}()
	if a.opts.Title != "" {
		a.screen.SetTitle(a.opts.Title)
	}
	a.screen.EnablePaste()
	a.screen.EnableFocus()
	if a.opts.Mouse {
		a.screen.EnableMouse(a.mouseFlags()...)
	}
	a.render()
	a.readyOn.Do(func() { close(a.ready) })
	go a.poll()
	select {
	case <-a.quit:
		return nil
	default:
	}
	timer := time.NewTimer(time.Hour)
	if !timer.Stop() {
		select {
		case <-timer.C:
		default:
		}
	}
	defer timer.Stop()
	frameTimer := time.NewTimer(time.Hour)
	defer frameTimer.Stop()
	if !frameTimer.Stop() {
		select {
		case <-frameTimer.C:
		default:
		}
	}
	var frameTimerC <-chan time.Time
	var timerC <-chan time.Time
	armTimer := func() {
		if !timer.Stop() {
			select {
			case <-timer.C:
			default:
			}
		}
		delay, ok := a.nextAnimDelay()
		if !ok {
			timerC = nil
			return
		}
		timer.Reset(delay)
		timerC = timer.C
	}
	armTimer()
	for {
		select {
		case <-a.quit:
			return nil
		case <-a.animCh:
			armTimer()
		case fn := <-a.post:
			fn()
			a.RequestRender()
		case ev, ok := <-a.events:
			if !ok || ev == nil {
				return nil
			}
			if a.handleScreenEvent(ev) {
				return nil
			}
		case <-a.dirty:
			// Coalesce high-frequency input (mouse wheel, resize, streaming
			// updates) into at most one render per frame interval. Events are
			// still processed immediately; only the expensive full redraw is
			// delayed. The timer below re-renders with the latest state.
			if a.opts.FrameInterval > 0 {
				if delay := a.opts.FrameInterval - time.Since(a.lastRender); delay > 0 {
					if frameTimer.Stop() {
						select {
						case <-frameTimer.C:
						default:
						}
					}
					frameTimer.Reset(delay)
					frameTimerC = frameTimer.C
					break
				}
			}
			a.render()
		case <-frameTimerC:
			frameTimerC = nil
			a.render()
		case <-timerC:
			a.runDueTickers(time.Now())
			armTimer()
		}
	}
}

func (a *App) poll() {
	for {
		ev := a.screen.PollEvent()
		if ev == nil {
			close(a.events)
			return
		}
		select {
		case a.events <- ev:
		case <-a.quit:
			return
		}
	}
}

func (a *App) handleScreenEvent(ev tcell.Event) bool {
	switch ev := ev.(type) {
	case *tcell.EventResize:
		a.screen.Sync()
		a.RequestRender()
		if len(a.resizeHooks) > 0 {
			w, h := ev.Size()
			for _, fn := range a.resizeHooks {
				fn(w, h)
			}
		}
	case *tcell.EventKey:
		a.handleKey(convertKey(ev, a.pasting))
		a.RequestRender()
	case *tcell.EventPaste:
		a.pasting = ev.Start()
		a.RequestRender()
	case *tcell.EventClipboard:
		a.pasteText(string(ev.Data()))
		a.RequestRender()
	case *tcell.EventMouse:
		a.handleMouse(ev)
		a.RequestRender()
	case *tcell.EventInterrupt:
		return true
	}
	return false
}

func (a *App) overlayActive() bool {
	for _, c := range a.overlay.ChildNodes {
		if c.Visible {
			return true
		}
	}
	return false
}

// overlayInteractive reports whether the overlay hosts an interactive child
// (a layer or custom overlay node) as opposed to only passive toast cards.
// Passive toasts are visible and hit-testable, but must not steal the active
// focus scope from the base view: otherwise typing into an input is ignored
// for as long as a notification is on screen.
func (a *App) overlayInteractive() bool {
	for _, c := range a.overlay.ChildNodes {
		if c.Visible && c != a.toastHost {
			return true
		}
	}
	return false
}

func (a *App) hitTest(x, y int) *core.Node {
	if a.toastHost != nil && a.toastHost.ParentNode == a.overlay {
		if n := a.toastHost.HitTest(x, y); n != nil {
			return n
		}
	}
	if len(a.layers) > 0 {
		tracked := make(map[*core.Node]bool, len(a.layers))
		for _, l := range a.layers {
			if l.Node != nil {
				tracked[l.Node] = true
			}
		}
		for i := len(a.layers) - 1; i >= 0; i-- {
			l := a.layers[i]
			if l.Node == nil || !l.Node.Visible {
				continue
			}
			if n := l.Node.HitTest(x, y); n != nil {
				return n
			}
			if !l.PassThrough {
				return nil
			}
		}
		for i := len(a.overlay.ChildNodes) - 1; i >= 0; i-- {
			c := a.overlay.ChildNodes[i]
			if !c.Visible || tracked[c] {
				continue
			}
			if n := c.HitTest(x, y); n != nil {
				return n
			}
		}
		return a.root.HitTest(x, y)
	}
	if a.overlayActive() {
		if n := a.overlay.HitTest(x, y); n != nil {
			return n
		}
	}
	return a.root.HitTest(x, y)
}

func (a *App) mouseFlags() []tcell.MouseFlags {
	if a.opts.MouseMotion == MouseMotionCell {
		return []tcell.MouseFlags{tcell.MouseButtonEvents, tcell.MouseDragEvents}
	}
	return []tcell.MouseFlags{tcell.MouseMotionEvents}
}

// SetMouseCapture turns terminal mouse capture on or off at runtime. Turning
// capture off restores the terminal's native text selection; the application
// stops receiving mouse events until capture is enabled again.
// SetTitle sets the terminal window title. Before Run the title is applied
// when the screen starts; while running it updates the active terminal
// immediately.
func (a *App) SetTitle(title string) {
	if a == nil {
		return
	}
	a.opts.Title = title
	if a.running.Load() && a.screen != nil {
		a.screen.SetTitle(title)
	}
}

func (a *App) SetMouseCapture(enabled bool) {
	if a.screen == nil || !a.running.Load() {
		return
	}
	if enabled {
		a.screen.EnableMouse(a.mouseFlags()...)
	} else {
		a.screen.DisableMouse()
	}
}

func (a *App) handleKey(k core.KeyEvent) {
	defer a.reconcileLayers()
	if k.Key == core.KeyRune && k.Rune == 0 && k.Mods == 0 {
		return
	}
	if k.Mods&core.ModShift != 0 && isSelectionNavKey(k.Key) {
		if a.focusInActiveScope() {
			a.extendSelectionKey(k.Key)
		}
		return
	}
	if k.Key == core.KeyTab || k.Key == core.KeyBacktab {
		// Let applications bind tab/shift+tab (for example mode cycling)
		// before falling back to focus traversal. A focused widget may also
		// claim Tab (for example inline completion) by returning true.
		if a.keys.HandleKey(k) {
			return
		}
		if a.focusInActiveScope() && a.focus.HandleKey(&k) {
			return
		}
		if k.Key == core.KeyTab {
			a.cycleFocus(1)
		} else {
			a.cycleFocus(-1)
		}
		return
	}
	// Alt-modified chords are application shortcuts first (for example
	// alt+up/alt+e navigation); if unbound they fall through to the widget.
	if k.Mods&core.ModAlt != 0 && a.keys.HandleKey(k) {
		return
	}
	if a.focusInActiveScope() && a.focus.HandleKey(&k) {
		return
	}
	if a.keys.HandleKey(k) {
		return
	}
	if k.Key == core.KeyEsc && a.TopLayer() != nil {
		if a.CloseTopLayer() {
			return
		}
	}
	if k.Key == core.KeyRune && k.Mods&(core.ModCtrl|core.ModShift) == core.ModCtrl|core.ModShift && (k.Rune == 'c' || k.Rune == 'C') {
		a.CopySelection()
		return
	}
	if k.Key == core.KeyRune && k.Mods&core.ModCtrl != 0 && (k.Rune == 'v' || k.Rune == 'V') {
		a.RequestPaste()
		return
	}
	if k.Key == core.KeyRune && k.Mods&core.ModCtrl != 0 && (k.Rune == 'c' || k.Rune == 'C') {
		a.Quit()
	}
}

// CycleFocus moves focus to the next (dir > 0) or previous (dir < 0)
// focusable node in the active scope, wrapping around.
func (a *App) CycleFocus(dir int) { a.cycleFocus(dir) }

func (a *App) cycleFocus(dir int) {
	scope := a.activeScope()
	if scope == nil {
		return
	}
	var nodes []*core.Node
	collectFocusable(scope, &nodes)
	if len(nodes) == 0 {
		return
	}
	index := -1
	for i, n := range nodes {
		if n == a.focus {
			index = i
			break
		}
	}
	if index == -1 {
		if dir < 0 {
			index = 0
		} else {
			index = len(nodes) - 1
		}
	}
	index = (index + dir + len(nodes)) % len(nodes)
	a.Focus(nodes[index])
}

func collectFocusable(n *core.Node, out *[]*core.Node) {
	if n == nil || !n.Visible {
		return
	}
	if n.Focusable {
		*out = append(*out, n)
	}
	for _, c := range n.ChildNodes {
		collectFocusable(c, out)
	}
}

func (a *App) handleMouse(ev *tcell.EventMouse) {
	defer a.reconcileLayers()
	x, y := ev.Position()
	mods := core.Mods(0)
	if ev.Modifiers()&tcell.ModCtrl != 0 {
		mods |= core.ModCtrl
	}
	if ev.Modifiers()&tcell.ModAlt != 0 {
		mods |= core.ModAlt
	}
	if ev.Modifiers()&tcell.ModShift != 0 {
		mods |= core.ModShift
	}
	raw := ev.Buttons()
	mask := maskFromTcell(raw)
	if raw&tcell.WheelUp != 0 || raw&tcell.WheelDown != 0 {
		scroll := 1
		if raw&tcell.WheelUp != 0 {
			scroll = -1
		}
		target := a.hitTest(x, y)
		a.updateHover(target, x, y)
		a.sendMouse(target, core.MouseEvent{
			Action:  core.MouseScroll,
			X:       x,
			Y:       y,
			Scroll:  scroll,
			Buttons: mask,
			Mods:    mods,
		})
		return
	}
	action := core.MouseMove
	button := core.ButtonNone
	prev := a.mouse.buttons
	if mask != 0 && prev == 0 {
		action = core.MouseDown
		button = buttonFromMask(mask)
	} else if mask == 0 && prev != 0 {
		action = core.MouseUp
		button = buttonFromMask(prev)
	}
	a.mouse.buttons = mask
	target := a.hitTest(x, y)
	if action == core.MouseDown && target == nil && a.dismissModalOutside(x, y) {
		a.mouse.pressTarget = nil
		return
	}
	if action == core.MouseMove {
		if a.sel.candidate || a.sel.active {
			if mask&core.MaskLeft != 0 {
				a.dragSelection(core.CellPos{X: x, Y: y})
			}
		}
		if !a.sel.active {
			a.updateHover(target, x, y)
		}
		a.sendMouse(target, core.MouseEvent{
			Action:  core.MouseMove,
			X:       x,
			Y:       y,
			Buttons: mask,
			Mods:    mods,
		})
		return
	}
	if action == core.MouseUp {
		if target != nil {
			a.sendMouse(target, core.MouseEvent{
				Action:  core.MouseUp,
				X:       x,
				Y:       y,
				Button:  button,
				Buttons: mask,
				Mods:    mods,
			})
		}
		if a.finishSelection(button == core.ButtonLeft) {
			a.mouse.pressTarget = nil
			return
		}
		a.sel.candidate = false
		if target == nil {
			a.mouse.pressTarget = nil
			return
		}
		press := a.mouse.pressTarget
		if press == nil || press != target {
			a.mouse.pressTarget = nil
			return
		}
		dist := abs(x-a.mouse.pressX) + abs(y-a.mouse.pressY)
		if dist > 2 || button != a.mouse.pressButton {
			a.mouse.pressTarget = nil
			return
		}
		count := 1
		now := time.Now()
		if a.mouse.lastTarget == target && now.Sub(a.mouse.lastClick) < 420*time.Millisecond {
			count = 2
		}
		a.sendMouse(target, core.MouseEvent{
			Action:     core.MouseClick,
			X:          x,
			Y:          y,
			Button:     button,
			Buttons:    mask,
			Mods:       mods,
			ClickCount: count,
		})
		a.mouse.lastTarget = target
		a.mouse.lastClick = now
		a.mouse.pressTarget = nil
		return
	}
	if target == nil {
		return
	}
	if action == core.MouseDown {
		if button == core.ButtonLeft {
			a.beginSelection(core.CellPos{X: x, Y: y})
		}
		if f := target.FocusableNode(); f != nil {
			a.Focus(f)
		}
		a.mouse.pressTarget = target
		a.mouse.pressX = x
		a.mouse.pressY = y
		a.mouse.pressButton = button
		consumed := a.sendMouse(target, core.MouseEvent{
			Action:  core.MouseDown,
			X:       x,
			Y:       y,
			Button:  button,
			Buttons: mask,
			Mods:    mods,
		})
		if button == core.ButtonLeft {
			switch {
			case target != nil && target.BlockSelection:
				a.sel.candidate = false
			case !consumed || (target != nil && target.AllowsSelection()):
				a.sel.candidate = true
			}
		}
		return
	}
}

func (a *App) sendMouse(target *core.Node, m core.MouseEvent) bool {
	if target == nil {
		return false
	}
	m.Target = target
	ev := core.Event{Type: core.EventMouse, Mouse: m}
	return target.HandleEvent(&ev)
}

func (a *App) updateHover(target *core.Node, x, y int) {
	old := a.mouse.hovered
	if old == target {
		return
	}
	oldSet := make(map[*core.Node]bool)
	newSet := make(map[*core.Node]bool)
	var oldPath []*core.Node
	var newPath []*core.Node
	for p := old; p != nil; p = p.ParentNode {
		oldPath = append(oldPath, p)
		oldSet[p] = true
	}
	for p := target; p != nil; p = p.ParentNode {
		newPath = append(newPath, p)
		newSet[p] = true
	}
	for _, p := range oldPath {
		if newSet[p] {
			continue
		}
		p.Hovered = false
		sendHover(p, core.MouseLeave, x, y)
	}
	for i := len(newPath) - 1; i >= 0; i-- {
		p := newPath[i]
		if oldSet[p] {
			continue
		}
		p.Hovered = true
		sendHover(p, core.MouseEnter, x, y)
	}
	a.mouse.hovered = target
}

func sendHover(n *core.Node, action core.MouseAction, x, y int) {
	if n == nil || n.EventFunc == nil {
		return
	}
	ev := core.Event{Type: core.EventMouse, Mouse: core.MouseEvent{
		Action: action,
		X:      x,
		Y:      y,
		Target: n,
	}}
	n.EventFunc(n, &ev)
	n.MarkDirty()
}

// RenderFrame lays out and draws one frame synchronously to the configured
// screen. Run uses the same path in its event loop; tests and snapshot helpers
// call it directly to render a deterministic frame.
func (a *App) RenderFrame() {
	a.render()
}

func (a *App) render() {
	a.lastRender = time.Now()
	a.reconcileLayers()
	w, h := a.screen.Size()
	if w <= 0 || h <= 0 {
		return
	}
	sizeChanged := a.buf == nil || a.buf.W != w || a.buf.H != h
	if sizeChanged {
		a.buf = core.NewBuffer(w, h)
	} else {
		a.buf.Clear()
	}
	if sizeChanged || a.root != a.layoutRoot || a.root.DirtyFlag {
		layout.Compute(a.root, w, h)
		a.layoutRoot = a.root
	}
	a.imageDraws = a.imageDraws[:0]
	ctx := core.DrawContext{Buf: a.buf, Clip: core.Rect{X: 0, Y: 0, W: w, H: h}, Images: &a.imageDraws}
	a.root.Draw(&ctx)
	if a.overlayActive() {
		if sizeChanged || a.overlay.DirtyFlag {
			layout.Compute(a.overlay, w, h)
		}
		a.overlay.Draw(&ctx)
	}
	if a.sel.active {
		st := a.opts.SelectionStyle
		if !selectionStyleSet(st) {
			st = core.Style{Reverse: true}
		}
		a.buf.HighlightSelection(a.sel.anchor, a.sel.focus, st)
	}
	a.blit(w, h)
	a.cursorVisible = false
	if a.focus != nil {
		if x, y, ok := a.focus.Cursor(); ok && x >= 0 && y >= 0 && x < w && y < h {
			a.screen.ShowCursor(x, y)
			a.cursorVisible = true
			a.cursorX, a.cursorY = x, y
		} else {
			a.screen.HideCursor()
		}
	} else {
		a.screen.HideCursor()
	}
	a.screen.Show()
	a.flushImages()
	a.root.ClearDirty()
	a.overlay.ClearDirty()
}

// SetImagePlan overrides automatic protocol detection for image flushing.
// Call it before Run (or before the first render with images). Passing a
// HalfBlock plan forces the caller's cell fallback even on a capable TTY.
func (a *App) SetImagePlan(plan imageproto.Plan) {
	if a == nil {
		return
	}
	a.imagePlan = &plan
}

// flushImages pushes the native image draws collected during the render pass
// to the terminal after screen.Show(). Only protocols with a working encoder
// and a TTY are used; otherwise the caller's cell fallback remains in charge.
//
// A frame that only moved an image (every scrolled line moves every visible
// thumbnail) must not pay for its bytes again: the signature compares the
// payload's identity instead of hashing it, Kitty re-places an image it
// already holds by id instead of re-transmitting it, Sixel payloads are
// cached per content and size, and header sizes are read once.
func (a *App) flushImages() {
	if a == nil || a.screen == nil {
		return
	}
	tty, ok := a.screen.Tty()
	var plan imageproto.Plan
	switch {
	case a.imagePlan != nil:
		plan = *a.imagePlan
	case a.imageAutoPlan != nil:
		plan = *a.imageAutoPlan
	default:
		plan = imageproto.DetectRuntime(os.Getenv, ok)
		if ok {
			cached := plan
			a.imageAutoPlan = &cached
		}
	}
	if !ok || !plan.Protocol.Native() || len(a.imageDraws) == 0 {
		if a.imageDrawn {
			a.clearImages()
		}
		a.forgetUndrawnImages(nil)
		return
	}
	sig := a.imageDrawSignature(a.imageDraws)
	if a.imageDrawn && sig == a.imageSignature {
		return
	}
	wrap := func(out []byte) []byte {
		if plan.TmuxPassthrough {
			return imageproto.WrapTmux(out)
		}
		return out
	}
	if plan.Protocol == imageproto.Kitty && !plan.KittyPlace {
		// A partial Kitty implementation (Warp): clear and re-transmit, as
		// before; display-again and delete-by-id are not relied upon.
		_, _ = tty.Write(wrap(imageproto.DeleteAll()))
		for _, st := range a.imageInfo {
			st.loaded = false
		}
	}
	a.forgetUndrawnImages(a.imageDraws)
	cellW, cellH := 8, 16
	if ws, err := tty.WindowSize(); err == nil {
		if cw, ch := ws.CellDimensions(); cw > 0 && ch > 0 {
			cellW, cellH = cw, ch
		}
	}
	firstITerm2 := true
	for _, d := range a.imageDraws {
		if d.Bounds.W <= 0 || d.Bounds.H <= 0 || len(d.Data) == 0 {
			continue
		}
		st := a.imageInfoFor(d)
		x, y, cols, rows := d.Bounds.X, d.Bounds.Y, d.Bounds.W, d.Bounds.H
		if d.Fit != core.ImageFitFill {
			x, y, cols, rows = a.fitImageCells(st, d.Data, d.Bounds, cellW, cellH)
		}
		var payload []byte
		switch plan.Protocol {
		case imageproto.Kitty:
			id := imageproto.KittyID(d.ID)
			if st.loaded && plan.KittyPlace {
				// The terminal already holds this image id: re-place it.
				payload = imageproto.PlaceKitty(cols, rows, id)
			} else {
				payload = imageproto.EncodeKitty(d.Data, cols, rows, id)
				st.loaded = true
			}
		case imageproto.ITerm2:
			payload = imageproto.EncodeITerm2(d.Data, cols, rows, d.ID)
		case imageproto.Sixel:
			seq := a.sixelPayload(st, d.Data, cols*cellW, rows*cellH)
			if seq == nil {
				continue
			}
			payload = seq
		default:
			continue
		}
		a.screen.LockRegion(x, y, cols, rows, true)
		if plan.Protocol == imageproto.ITerm2 {
			// iTerm2 in the alternate screen can drop an inline image when
			// the cursor-position CSI and OSC 1337 arrive in the same read.
			// Send the cursor move first and let the terminal consume it
			// once per flush; the payloads that follow it are themselves
			// large writes that keep the next cursor move apart.
			_, _ = tty.Write(wrap(imageproto.MoveTo(x, y)))
			if firstITerm2 {
				time.Sleep(iTerm2ImageSettle)
				firstITerm2 = false
			}
			_, _ = tty.Write(wrap(payload))
		} else {
			var buf bytes.Buffer
			buf.Write(imageproto.MoveTo(x, y))
			buf.Write(payload)
			_, _ = tty.Write(wrap(buf.Bytes()))
		}
		a.screen.LockRegion(x, y, cols, rows, false)
	}
	a.imageDrawn = true
	a.imageSignature = sig
	a.imagePlanUsed = plan
	if a.cursorVisible {
		_, _ = tty.Write(imageproto.MoveTo(a.cursorX, a.cursorY))
	}
}

// iTerm2ImageSettle is an optional pause between the cursor move and the
// first inline image of a flush (see flushImages). iTerm2 3.7 renders a
// frame of 30 back-to-back images without it, so it defaults to zero;
// OPENTUI_ITERM2_SETTLE_MS=<ms> restores the pause on a terminal build
// that drops images when a cursor move and an image arrive in one read.
var iTerm2ImageSettle = iTerm2SettleFromEnv(os.Getenv)

func iTerm2SettleFromEnv(getenv func(string) string) time.Duration {
	ms, err := strconv.Atoi(strings.TrimSpace(getenv("OPENTUI_ITERM2_SETTLE_MS")))
	if err != nil || ms <= 0 {
		return 0
	}
	return time.Duration(ms) * time.Millisecond
}

// imageState is what flushImages remembers about one drawn image between
// frames: the identity of its payload (so a frame that only moved it does
// not hash or re-send the bytes), its pixel size from the header, and
// whether the terminal already holds it (Kitty image ids).
type imageState struct {
	ptr    *byte
	size   int
	edge   string
	hash   string
	w, h   int
	loaded bool
}

// imageInfoFor returns the state for d, recomputing the derived fields when
// the payload is a different one (identity = backing array, length, first
// and last bytes; callers set a new slice rather than editing in place).
func (a *App) imageInfoFor(d core.ImageDraw) *imageState {
	if a.imageInfo == nil {
		a.imageInfo = map[string]*imageState{}
	}
	var ptr *byte
	if len(d.Data) > 0 {
		ptr = &d.Data[0]
	}
	edge := fmt.Sprintf("%x|%x", d.Data[:min(8, len(d.Data))], d.Data[max(0, len(d.Data)-8):])
	st := a.imageInfo[d.ID]
	if st != nil && st.ptr == ptr && st.size == len(d.Data) && st.edge == edge {
		return st
	}
	if st == nil {
		st = &imageState{}
	}
	h := sha1.Sum(d.Data)
	st.ptr, st.size, st.edge = ptr, len(d.Data), edge
	st.hash = fmt.Sprintf("%x", h[:])
	st.w, st.h = 0, 0
	st.loaded = false
	a.imageInfo[d.ID] = st
	return st
}

// forgetUndrawnImages drops the state of images that are no longer drawn.
// Kitty images are deleted by id so the terminal does not keep them; the
// ids scroll back in rarely and re-transmit a small payload when they do.
func (a *App) forgetUndrawnImages(draws []core.ImageDraw) {
	if len(a.imageInfo) == 0 {
		return
	}
	drawn := map[string]bool{}
	for _, d := range draws {
		drawn[d.ID] = true
	}
	var del [][]byte
	if a.screen == nil {
		return
	}
	_, hasTTY := a.screen.Tty()
	for id, st := range a.imageInfo {
		if drawn[id] {
			continue
		}
		if st.loaded && hasTTY {
			seq := imageproto.DeleteKitty(imageproto.KittyID(id))
			if a.imagePlanUsed.TmuxPassthrough {
				seq = imageproto.WrapTmux(seq)
			}
			del = append(del, seq)
		}
		delete(a.imageInfo, id)
	}
	if len(del) > 0 {
		if tty, ok := a.screen.Tty(); ok {
			for _, seq := range del {
				_, _ = tty.Write(seq)
			}
		}
	}
}

// imageDrawSignature identifies a frame's image set without hashing the
// payloads: ids, bounds and each payload's identity.
func (a *App) imageDrawSignature(draws []core.ImageDraw) string {
	var b strings.Builder
	for _, d := range draws {
		st := a.imageInfoFor(d)
		fmt.Fprintf(&b, "%s:%d,%d,%d,%d:%p:%d:%s;", d.ID, d.Bounds.X, d.Bounds.Y, d.Bounds.W, d.Bounds.H, st.ptr, st.size, st.edge)
	}
	return b.String()
}

// fitImageCells returns the centred cell rectangle for the image inside
// bounds, reading the pixel size from the header once per payload.
func (a *App) fitImageCells(st *imageState, data []byte, bounds core.Rect, cellW, cellH int) (int, int, int, int) {
	if st.w <= 0 || st.h <= 0 {
		if cfg, _, err := image.DecodeConfig(bytes.NewReader(data)); err == nil && cfg.Width > 0 && cfg.Height > 0 {
			st.w, st.h = cfg.Width, cfg.Height
		}
	}
	if st.w <= 0 || st.h <= 0 {
		return imageproto.FitCells(data, bounds.X, bounds.Y, bounds.W, bounds.H, cellW, cellH)
	}
	return imageproto.FitCellsDims(st.w, st.h, bounds.X, bounds.Y, bounds.W, bounds.H, cellW, cellH)
}

// sixelPayload returns the Sixel encoding of data at width x height pixels,
// cached per payload content and size: encoding decodes and quantises the
// picture, which no frame should do twice for the same thumbnail.
func (a *App) sixelPayload(st *imageState, data []byte, width, height int) []byte {
	key := fmt.Sprintf("%s:%dx%d", st.hash, width, height)
	if seq, ok := a.sixelCache[key]; ok {
		return seq
	}
	seq, err := imageproto.EncodeSixel(data, width, height)
	if err != nil {
		return nil
	}
	if a.sixelCache == nil {
		a.sixelCache = map[string][]byte{}
	}
	for k := range a.sixelCache {
		if len(a.sixelCache) < sixelCacheLimit {
			break
		}
		delete(a.sixelCache, k)
	}
	a.sixelCache[key] = seq
	return seq
}

// sixelCacheLimit bounds the encoded Sixel payloads kept per app.
const sixelCacheLimit = 32

func (a *App) clearImages() {
	if a == nil || a.screen == nil || !a.imageDrawn {
		return
	}
	if tty, ok := a.screen.Tty(); ok && a.imagePlanUsed.Protocol == imageproto.Kitty {
		seq := imageproto.DeleteAll()
		if a.imagePlanUsed.TmuxPassthrough {
			seq = imageproto.WrapTmux(seq)
		}
		_, _ = tty.Write(seq)
	}
	a.imageDrawn = false
	a.imageSignature = ""
	for _, st := range a.imageInfo {
		st.loaded = false
	}
}

func (a *App) blit(w, h int) {
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := a.buf.Cells[y*w+x]
			if c.Cont || c.Width <= 0 || c.Text == "" {
				continue
			}
			a.screen.Put(x, y, c.Text, toTcellStyle(c.Style, c.Link))
		}
	}
}

func maskFromTcell(b tcell.ButtonMask) core.ButtonMask {
	var m core.ButtonMask
	if b&tcell.Button1 != 0 {
		m |= core.MaskLeft
	}
	if b&tcell.Button2 != 0 {
		m |= core.MaskRight
	}
	if b&tcell.Button3 != 0 {
		m |= core.MaskMiddle
	}
	return m
}

func buttonFromMask(m core.ButtonMask) core.Button {
	switch {
	case m&core.MaskLeft != 0:
		return core.ButtonLeft
	case m&core.MaskRight != 0:
		return core.ButtonRight
	case m&core.MaskMiddle != 0:
		return core.ButtonMiddle
	default:
		return core.ButtonNone
	}
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
