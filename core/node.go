package core

type DrawContext struct {
	Buf  *Buffer
	Clip Rect
	Bg   Color
	// Images, when non-nil, collects native image draws made during this
	// render pass.
	Images *[]ImageDraw
}

func (c *DrawContext) Fill(r Rect, st Style) {
	if c.Buf == nil {
		return
	}
	if st.Bg.IsDefault() {
		st.Bg = c.Bg
	}
	if st.Bg.IsDefault() {
		return
	}
	c.Bg = st.Bg
	c.Buf.FillClip(r.Intersect(c.Clip), st)
}

func (c DrawContext) Text(x, y int, s string, st Style, link string) int {
	if c.Buf == nil {
		return x
	}
	if st.Bg.IsDefault() {
		st.Bg = c.Bg
	}
	return c.Buf.TextClip(c.Clip, x, y, s, st, link)
}

// TextGlyph draws one grapheme cluster whose display width is already known.
// Rich-text renderers (Markdown, code blocks, tables) have measured every
// glyph during layout, so re-segmenting it on every frame is wasted work and
// was a major allocation source while scrolling long transcripts.
func (c DrawContext) TextGlyph(x, y int, s string, width int, st Style, link string) int {
	if c.Buf == nil {
		return x
	}
	if st.Bg.IsDefault() {
		st.Bg = c.Bg
	}
	return c.Buf.TextClipGlyph(c.Clip, x, y, s, width, st, link)
}

func (c DrawContext) WithClip(clip Rect) DrawContext {
	return DrawContext{Buf: c.Buf, Clip: clip, Bg: c.Bg}
}

type Node struct {
	ID           string
	Style        LayoutStyle
	Bounds       Rect
	ParentNode   *Node
	ChildNodes   []*Node
	Visible      bool
	Z            int
	ClipChildren bool
	AcceptsMouse bool
	SkipLayout   bool
	Focusable    bool
	Focused      bool
	Hovered      bool
	DirtyFlag    bool
	Data         any

	// AllowSelection lets a left-button drag that starts on this node (or a
	// descendant) begin a text selection even when the node consumes the
	// MouseDown event (Input, Textarea, Dialog content).
	AllowSelection bool
	// BlockSelection applies to this node itself (not descendants): a
	// left-button press hitting it directly is ignored for text selection, as
	// with scrollbar drag targets.
	BlockSelection bool

	DrawFunc     func(n *Node, ctx *DrawContext)
	EventFunc    func(n *Node, ev *Event) bool
	KeyFunc      func(n *Node, ev *KeyEvent) bool
	MeasureFunc  func(n *Node, availW int) (int, int)
	OnLayoutFunc func(n *Node)
	CursorFunc   func(n *Node) (x, y int, visible bool)

	notifyDirty func()
}

func NewNode(id string) *Node {
	return &Node{
		ID:           id,
		Style:        DefaultLayoutStyle(),
		Visible:      true,
		ClipChildren: true,
		AcceptsMouse: true,
		DirtyFlag:    true,
	}
}

func (n *Node) AddChild(child *Node) {
	if child == nil || child == n {
		return
	}
	if child.ParentNode != nil {
		child.ParentNode.RemoveChild(child)
	}
	child.ParentNode = n
	n.ChildNodes = append(n.ChildNodes, child)
	n.MarkDirty()
}

func (n *Node) RemoveChild(child *Node) {
	for i, c := range n.ChildNodes {
		if c == child {
			n.ChildNodes = append(n.ChildNodes[:i], n.ChildNodes[i+1:]...)
			child.ParentNode = nil
			n.MarkDirty()
			return
		}
	}
}

func (n *Node) ClearChildren() {
	for _, c := range n.ChildNodes {
		c.ParentNode = nil
	}
	n.ChildNodes = nil
	n.MarkDirty()
}

func (n *Node) SetBounds(r Rect) {
	n.Bounds = r
}

func (n *Node) SetNotifyDirty(fn func()) {
	n.notifyDirty = fn
	for _, c := range n.ChildNodes {
		c.SetNotifyDirty(fn)
	}
}

func (n *Node) MarkDirty() {
	n.DirtyFlag = true
	root := n
	for root.ParentNode != nil {
		root.DirtyFlag = true
		root = root.ParentNode
	}
	root.DirtyFlag = true
	if root.notifyDirty != nil {
		root.notifyDirty()
	}
}

func (n *Node) ClearDirty() {
	n.DirtyFlag = false
	for _, c := range n.ChildNodes {
		c.ClearDirty()
	}
}

// AllowsSelection reports whether n or an ancestor opted into text selection
// via AllowSelection.
func (n *Node) AllowsSelection() bool {
	for cur := n; cur != nil; cur = cur.ParentNode {
		if cur.AllowSelection {
			return true
		}
	}
	return false
}

func (n *Node) HitTest(x, y int) *Node {
	if !n.Visible || n.Bounds.Empty() || !n.Bounds.Contains(x, y) {
		return nil
	}
	var best *Node
	bestZ := -1 << 30
	for _, c := range n.ChildNodes {
		h := c.HitTest(x, y)
		if h == nil {
			continue
		}
		if h.Z >= bestZ || best == nil {
			best = h
			bestZ = h.Z
		}
	}
	if best != nil {
		return best
	}
	if n.AcceptsMouse {
		return n
	}
	return nil
}

func (n *Node) Draw(ctx *DrawContext) {
	if !n.Visible || n.Bounds.Empty() || ctx == nil {
		return
	}
	local := *ctx
	if n.DrawFunc != nil {
		n.DrawFunc(n, &local)
	}
	clip := ctx.Clip
	if n.ClipChildren {
		clip = clip.Intersect(n.Bounds)
	}
	childCtx := &DrawContext{Buf: local.Buf, Clip: clip, Bg: local.Bg, Images: local.Images}
	for _, c := range n.ChildNodes {
		c.Draw(childCtx)
	}
}

func (n *Node) HandleEvent(ev *Event) bool {
	for cur := n; cur != nil; cur = cur.ParentNode {
		if ev.Stopped() {
			return true
		}
		if cur.EventFunc != nil && cur.EventFunc(cur, ev) {
			return true
		}
	}
	return false
}

func (n *Node) HandleKey(ev *KeyEvent) bool {
	for cur := n; cur != nil; cur = cur.ParentNode {
		if !cur.Visible {
			return false
		}
	}
	for cur := n; cur != nil; cur = cur.ParentNode {
		if cur.KeyFunc != nil && cur.KeyFunc(cur, ev) {
			return true
		}
	}
	return false
}

func (n *Node) Cursor() (int, int, bool) {
	if !n.Focused || n.CursorFunc == nil {
		return 0, 0, false
	}
	for p := n; p != nil; p = p.ParentNode {
		if !p.Visible {
			return 0, 0, false
		}
	}
	return n.CursorFunc(n)
}

func (n *Node) FocusableNode() *Node {
	for cur := n; cur != nil; cur = cur.ParentNode {
		if cur.Focusable {
			return cur
		}
	}
	return nil
}

func (n *Node) OnLayout() {
	if n.OnLayoutFunc != nil {
		n.OnLayoutFunc(n)
	}
}
