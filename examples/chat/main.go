package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/topcheer/go-opentui/core"
	"github.com/topcheer/go-opentui/opentui"
	"github.com/topcheer/go-opentui/route"
	"github.com/topcheer/go-opentui/textutil"
	"github.com/topcheer/go-opentui/widgets"
)

type theme struct {
	bg       core.Color
	panel    core.Color
	surface  core.Color
	hover    core.Color
	border   core.Color
	text     core.Color
	muted    core.Color
	accent   core.Color
	accentBg core.Color
	green    core.Color
	yellow   core.Color
	red      core.Color
}

func darkTheme() theme {
	return theme{
		bg:       core.Palette(234),
		panel:    core.Palette(235),
		surface:  core.Palette(236),
		hover:    core.Palette(238),
		border:   core.Palette(240),
		text:     core.Palette(252),
		muted:    core.Palette(245),
		accent:   core.Palette(39),
		accentBg: core.Palette(25),
		green:    core.Palette(42),
		yellow:   core.Palette(214),
		red:      core.Palette(203),
	}
}

type message struct {
	role string
	text string
}

type session struct {
	name     string
	messages []message
}

type command struct {
	id    string
	title string
	desc  string
	run   func()
}

type demo struct {
	app *opentui.App
	th  theme

	sessions  []*session
	active    int
	activeTab int

	tabs            []*widgets.Button
	rows            []*widgets.Card
	sessionList     *core.Node
	status          *widgets.Text
	list            *widgets.VirtualList
	composer        *widgets.Textarea
	chatView        *core.Node
	placeholderWrap *core.Node
	placeholder     *widgets.Text

	palette         *widgets.Dialog
	paletteFilter   *widgets.Input
	paletteSelect   *widgets.Select
	paletteCommands []command

	detail *widgets.Dialog

	nav *opentui.Navigator
}

func main() {
	mouse := flag.Bool("mouse", true, "enable terminal mouse capture")
	motion := flag.String("motion", "all", "mouse motion mode: all (hover) or cell (drag only)")
	flag.Parse()

	d := &demo{th: darkTheme()}
	opts := opentui.Options{Mouse: *mouse, Title: "go-opentui · chat demo"}
	if *motion == "cell" {
		opts.MouseMotion = opentui.MouseMotionCell
	}
	d.app = opentui.New(opts)
	d.sessions = []*session{
		{
			name: "welcome",
			messages: []message{
				{role: "system", text: "Welcome to go-opentui. The whole screen is a retained renderable tree: hover rows, click messages, wheel the transcript, resize the terminal."},
				{role: "user", text: "So mouse clicks are first-class here?"},
				{role: "assistant", text: "## Retained rows, not strings\n\nEvery row here is a **node with real bounds**. Hover a row, click it, or wheel the transcript:\n\n- sidebar items switch sessions\n- `Ctrl+P` opens the command palette\n- transcript rows open a detail dialog\n\n> Mouse events bubble from the deepest hit node to its ancestors.\n\n```go\napp := opentui.New(opentui.Options{Mouse: true})\napp.Run()\n```\n\nRendered with `widgets.Markdown` · [OpenTUI](https://github.com/sst/opentui)"},
			},
		},
		{
			name: "layout-engine",
			messages: []message{
				{role: "system", text: "This pane is a flex column: header 1 row, virtual list grows, composer grows with the textarea, status 1 row."},
				{role: "user", text: "What happens when I make the terminal narrow?"},
				{role: "assistant", text: "Yoga-style layout recomputes on resize. Text re-wraps, the sidebar keeps its fixed width, and the scrollbox keeps the remaining space. No manual coordinate math in the widgets.\n\n1. Measure with the available width\n2. Place children in flow order\n3. Clip what overflows\n\n> Try resizing this terminal while this row is visible."},
			},
		},
		{
			name: "mouse-dispatch",
			messages: []message{
				{role: "system", text: "Mouse events bubble from the deepest hit node through its ancestors. Hover enter/leave is sent along both paths."},
				{role: "user", text: "How do dialogs stop click-through?"},
				{role: "assistant", text: "The backdrop is a full-screen node; the card consumes mouse down/up/click. Clicks on the backdrop close the dialog, clicks on the card stay inside. *Same pattern as opencode.*\n\n```text\nbackdrop click -> close\ncard click     -> consume\n```"},
			},
		},
	}

	d.build()
	d.bind()
	d.nav = opentui.NewNavigator(d.app)
	for _, s := range d.sessions {
		d.bindSessionRoute(s.name)
	}
	d.nav.Bind(route.Route{Kind: route.Panel, ID: "files"}, opentui.ViewBinding{Node: d.placeholderWrap})
	d.nav.Bind(route.Route{Kind: route.Panel, ID: "settings"}, opentui.ViewBinding{Node: d.placeholderWrap})
	d.nav.Push(route.Route{Kind: route.Session, ID: d.sessions[0].name})
	d.rebuildRows()
	d.updateTabs()
	d.reloadMessages()

	if err := d.app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func (d *demo) build() {
	root := d.app.Root()
	root.DrawFunc = func(n *core.Node, ctx *core.DrawContext) {
		ctx.Fill(n.Bounds, core.Style{Bg: d.th.bg})
	}
	root.AddChild(d.buildHeader())
	root.AddChild(d.buildBody())
	root.AddChild(d.buildStatus())
}

func (d *demo) buildHeader() *core.Node {
	h := core.NewNode("header")
	h.Style.Direction = core.Row
	h.Style.Height = core.Px(1)
	h.Style.AlignItems = core.AlignCenter
	h.Style.Padding = core.Symmetric(0, 1)
	h.Style.Gap = 1
	h.Style.FlexShrink = 0
	h.DrawFunc = func(n *core.Node, ctx *core.DrawContext) {
		ctx.Fill(n.Bounds, core.Style{Bg: d.th.panel})
	}

	brand := widgets.NewText("brand", widgets.TextOptions{
		Text:  "go-opentui",
		Style: core.Style{Fg: d.th.accent, Bold: true},
	})
	h.AddChild(brand.Node)

	tabs := core.NewNode("tabs")
	tabs.Style.Direction = core.Row
	for i, name := range []string{"Chat", "Files", "Settings"} {
		index := i
		tab := widgets.NewButton("tab."+name, widgets.ButtonOptions{
			Label:   name,
			Style:   core.Style{Bg: d.th.panel, Fg: d.th.muted},
			Hover:   core.Style{Bg: d.th.surface, Fg: d.th.text},
			Padding: core.Symmetric(0, 1),
			OnClick: func() { d.selectTab(index) },
		})
		d.tabs = append(d.tabs, tab)
		tabs.AddChild(tab.Node)
	}
	h.AddChild(tabs)

	spacer := core.NewNode("header.spacer")
	spacer.Style.FlexGrow = 1
	spacer.Style.Height = core.Px(1)
	h.AddChild(spacer)

	hint := widgets.NewText("header.hint", widgets.TextOptions{
		Text:  "click · hover · wheel",
		Style: core.Style{Fg: d.th.muted, Dim: true},
	})
	h.AddChild(hint.Node)
	return h
}

func (d *demo) buildBody() *core.Node {
	body := core.NewNode("body")
	body.Style.Direction = core.Row
	body.Style.FlexGrow = 1
	body.AddChild(d.buildSidebar())
	body.AddChild(d.buildMain())
	return body
}

func (d *demo) buildSidebar() *core.Node {
	side := core.NewNode("sidebar")
	side.Style.Width = core.Px(26)
	side.Style.Direction = core.Column
	side.Style.Padding = core.Symmetric(1, 1)
	side.DrawFunc = func(n *core.Node, ctx *core.DrawContext) {
		ctx.Fill(n.Bounds, core.Style{Bg: d.th.surface})
	}

	title := widgets.NewText("sidebar.title", widgets.TextOptions{
		Text:  "SESSIONS",
		Style: core.Style{Fg: d.th.muted, Bold: true},
	})
	title.Node.Style.Margin.Bottom = 1
	side.AddChild(title.Node)

	d.sessionList = core.NewNode("sidebar.sessions")
	d.sessionList.Style.Direction = core.Column
	d.sessionList.Style.FlexGrow = 1
	side.AddChild(d.sessionList)

	newButton := widgets.NewButton("sidebar.new", widgets.ButtonOptions{
		Label:   "＋ new session",
		Style:   core.Style{Fg: d.th.accent},
		Hover:   core.Style{Fg: d.th.bg, Bg: d.th.accent},
		Padding: core.Symmetric(0, 1),
		OnClick: d.newSession,
	})
	side.AddChild(newButton.Node)
	return side
}

func (d *demo) buildMain() *core.Node {
	main := core.NewNode("main")
	main.Style.Direction = core.Column
	main.Style.FlexGrow = 1
	main.DrawFunc = func(n *core.Node, ctx *core.DrawContext) {
		ctx.Fill(n.Bounds, core.Style{Bg: d.th.bg})
	}

	d.chatView = core.NewNode("chat")
	d.chatView.Style.Direction = core.Column
	d.chatView.Style.FlexGrow = 1

	d.list = widgets.NewVirtualList("messages", widgets.VirtualListOptions{
		Background:    core.Style{Bg: d.th.bg},
		Scrollbar:     core.Style{Fg: d.th.border},
		StickyBottom:  true,
		ShowScrollbar: true,
		HeightFor:     d.messageHeight,
		Build:         d.buildMessage,
	})
	d.list.Node.Style.FlexGrow = 1
	d.list.Node.Style.Padding = core.Symmetric(1, 1)
	d.chatView.AddChild(d.list.Node)
	d.chatView.AddChild(d.buildComposer())

	d.placeholderWrap = core.NewNode("placeholder.wrap")
	d.placeholderWrap.Style.Direction = core.Column
	d.placeholderWrap.Style.FlexGrow = 1
	d.placeholderWrap.Style.Justify = core.JustifyCenter
	d.placeholderWrap.Style.AlignItems = core.AlignCenter
	d.placeholderWrap.Visible = false
	d.placeholder = widgets.NewText("placeholder", widgets.TextOptions{
		Text:  "",
		Style: core.Style{Fg: d.th.muted},
		Wrap:  textutil.WrapWord,
		Align: widgets.AlignCenter,
	})
	d.placeholder.Node.Style.Width = core.Percent(80)
	d.placeholderWrap.AddChild(d.placeholder.Node)

	main.AddChild(d.chatView)
	main.AddChild(d.placeholderWrap)
	return main
}

func (d *demo) buildComposer() *core.Node {
	bar := core.NewNode("composer.bar")
	bar.Style.Direction = core.Row
	bar.Style.AlignItems = core.AlignStart
	bar.Style.Padding = core.Symmetric(1, 1)
	bar.Style.Gap = 1
	bar.Style.FlexShrink = 0
	bar.DrawFunc = func(n *core.Node, ctx *core.DrawContext) {
		ctx.Fill(n.Bounds, core.Style{Bg: d.th.panel})
	}

	prompt := widgets.NewText("composer.prompt", widgets.TextOptions{
		Text:  "›",
		Style: core.Style{Fg: d.th.accent, Bold: true},
	})
	bar.AddChild(prompt.Node)

	d.composer = widgets.NewTextarea("composer.input", widgets.TextareaOptions{
		Style:        core.Style{Bg: d.th.surface, Fg: d.th.text},
		FocusStyle:   core.Style{Bg: d.th.surface, Fg: d.th.text},
		CursorStyle:  core.Style{Bg: d.th.accent, Fg: d.th.bg},
		Placeholder:  "Message… (enter send · ctrl+j newline)",
		MinLines:     1,
		MaxLines:     5,
		EnterSubmits: true,
		OnSubmit:     func(s string) { d.send(s) },
	})
	d.composer.Node.Style.FlexGrow = 1
	d.composer.Node.Style.Padding = core.Symmetric(0, 1)
	bar.AddChild(d.composer.Node)

	send := widgets.NewButton("composer.send", widgets.ButtonOptions{
		Label:   "Send",
		Style:   core.Style{Bg: d.th.accentBg, Fg: d.th.accent},
		Hover:   core.Style{Bg: d.th.accent, Fg: d.th.bg},
		Padding: core.Symmetric(0, 1),
		OnClick: func() { d.send(d.composer.Value()) },
	})
	bar.AddChild(send.Node)
	return bar
}

func (d *demo) buildStatus() *core.Node {
	bar := core.NewNode("status")
	bar.Style.Direction = core.Row
	bar.Style.Height = core.Px(1)
	bar.Style.Padding = core.Symmetric(0, 1)
	bar.Style.Gap = 2
	bar.Style.FlexShrink = 0
	bar.DrawFunc = func(n *core.Node, ctx *core.DrawContext) {
		ctx.Fill(n.Bounds, core.Style{Bg: d.th.panel})
	}

	d.status = widgets.NewText("status.text", widgets.TextOptions{
		Text:     "Ready",
		Style:    core.Style{Fg: d.th.muted},
		Truncate: true,
	})
	d.status.Node.Style.FlexGrow = 1
	bar.AddChild(d.status.Node)

	bar.AddChild(d.hint("ctrl+p palette", "palette.open").Node)
	bar.AddChild(d.hint("ctrl+n new", "session.new").Node)
	bar.AddChild(d.hint("copy ctrl+shift+c", "selection.copy").Node)
	bar.AddChild(d.hint("ctrl+q quit", "app.quit").Node)
	return bar
}

func (d *demo) hint(label, command string) *widgets.Button {
	b := widgets.NewButton("hint."+command, widgets.ButtonOptions{
		Label: label,
		Style: core.Style{Fg: d.th.muted},
		Hover: core.Style{Fg: d.th.accent, Underline: true},
		OnClick: func() {
			d.app.Keymap().Dispatch(command)
		},
	})
	return b
}

func (d *demo) bind() {
	km := d.app.Keymap()
	km.Bind("ctrl+p", "palette.open")
	km.On("palette.open", d.openPalette)
	km.Bind("ctrl+n", "session.new")
	km.On("session.new", func() {
		if d.detail == nil && d.palette == nil {
			d.newSession()
		}
	})
	km.Bind("ctrl+l", "chat.clear")
	km.On("chat.clear", func() {
		if d.detail == nil && d.palette == nil {
			d.clearChat()
		}
	})
	km.Bind("ctrl+q", "app.quit")
	km.On("app.quit", d.app.Quit)
	km.Bind("ctrl+c", "app.quit")
	km.Bind("ctrl+shift+c", "selection.copy")
	km.On("selection.copy", func() {
		if d.app.CopySelection() {
			d.setStatus("copied · " + textutil.Truncate(d.app.SelectionText(), 40, "…"))
		} else {
			d.setStatus("nothing selected · drag over text to select")
		}
	})
}

func (d *demo) rebuildRows() {
	d.sessionList.ClearChildren()
	d.rows = d.rows[:0]
	for i, s := range d.sessions {
		index := i
		row := widgets.NewCard(fmt.Sprintf("session.%d", i), widgets.CardOptions{
			Style:   core.Style{Bg: d.th.surface, Fg: d.th.text},
			Hover:   core.Style{Bg: d.th.hover},
			OnClick: func() { d.switchSession(index) },
		})
		row.Node.Style.Padding = core.Symmetric(0, 1)
		label := widgets.NewText(fmt.Sprintf("session.%d.label", i), widgets.TextOptions{
			Text:  s.name,
			Style: core.Style{Fg: d.th.text},
		})
		row.Node.AddChild(label.Node)
		d.rows = append(d.rows, row)
		d.sessionList.AddChild(row.Node)
	}
	d.updateRows()
}

func (d *demo) updateRows() {
	for i, row := range d.rows {
		if i == d.active {
			row.Style = core.Style{Bg: d.th.accentBg, Fg: d.th.text}
			row.Hover = core.Style{Bg: d.th.accentBg}
		} else {
			row.Style = core.Style{Bg: d.th.surface, Fg: d.th.text}
			row.Hover = core.Style{Bg: d.th.hover}
		}
		row.Node.MarkDirty()
	}
}

func (d *demo) updateTabs() {
	for i, tab := range d.tabs {
		if i == d.activeTab {
			tab.Style = core.Style{Bg: d.th.accent, Fg: d.th.bg, Bold: true}
			tab.Hover = core.Style{Bg: d.th.accent, Fg: d.th.bg, Bold: true}
		} else {
			tab.Style = core.Style{Bg: d.th.panel, Fg: d.th.muted}
			tab.Hover = core.Style{Bg: d.th.surface, Fg: d.th.text}
		}
		tab.Node.MarkDirty()
	}
}

func (d *demo) reloadMessages() {
	d.list.Reload(len(d.sessions[d.active].messages))
}

func (d *demo) markdownOptions() widgets.MarkdownOptions {
	return widgets.MarkdownOptions{
		Style:           core.Style{Fg: d.th.text},
		HeadingStyle:    core.Style{Fg: d.th.accent, Bold: true},
		InlineCodeStyle: core.Style{Fg: d.th.yellow},
		LinkStyle:       core.Style{Fg: d.th.accent, Underline: true},
		QuoteStyle:      core.Style{Fg: d.th.muted, Italic: true},
		RuleStyle:       core.Style{Fg: d.th.border},
		BulletStyle:     core.Style{Fg: d.th.accent, Bold: true},
		Wrap:            textutil.WrapWord,
		Code: widgets.CodeBlockOptions{
			Style:           core.Style{Fg: d.th.text},
			Background:      d.th.panel,
			LabelStyle:      core.Style{Fg: d.th.muted, Dim: true},
			LineNumberStyle: core.Style{Fg: d.th.border},
			KeywordStyle:    core.Style{Fg: d.th.accent, Bold: true},
			StringStyle:     core.Style{Fg: d.th.green},
			CommentStyle:    core.Style{Fg: d.th.muted, Italic: true},
			NumberStyle:     core.Style{Fg: d.th.yellow},
			Padding:         core.Symmetric(0, 1),
		},
		OnLink: func(url string) { d.setStatus("link · " + url) },
	}
}

func (d *demo) messageHeight(index, width int) int {
	s := d.sessions[d.active]
	if index < 0 || index >= len(s.messages) {
		return 0
	}
	textWidth := max(1, width-2)
	lines := 0
	if s.messages[index].role == "assistant" {
		lines = widgets.MarkdownHeight(s.messages[index].text, textWidth, d.markdownOptions())
	} else {
		lines = len(textutil.Wrap(s.messages[index].text, textWidth, textutil.WrapWord))
	}
	return 1 + lines + 1
}

func (d *demo) buildMessage(index int) *core.Node {
	s := d.sessions[d.active]
	if index < 0 || index >= len(s.messages) {
		return core.NewNode(fmt.Sprintf("message.%d.empty", index))
	}
	msg := s.messages[index]
	wrap := core.NewNode(fmt.Sprintf("message.%d.wrap", index))
	wrap.Style.Direction = core.Column
	wrap.Style.Padding.Bottom = 1

	card := widgets.NewCard(fmt.Sprintf("message.%d", index), widgets.CardOptions{
		Style:   core.Style{Bg: d.th.surface},
		Hover:   core.Style{Bg: d.th.hover},
		OnClick: func() { d.openMessage(index) },
	})
	card.Node.Style.Padding = core.Symmetric(0, 1)

	roleColor := d.th.green
	switch msg.role {
	case "user":
		roleColor = d.th.accent
	case "system":
		roleColor = d.th.yellow
	}
	role := widgets.NewText(fmt.Sprintf("message.%d.role", index), widgets.TextOptions{
		Text:  strings.ToUpper(msg.role),
		Style: core.Style{Fg: roleColor, Bold: true},
	})
	card.Node.AddChild(role.Node)
	if msg.role == "assistant" {
		mdOpts := d.markdownOptions()
		mdOpts.Text = msg.text
		md := widgets.NewMarkdown(fmt.Sprintf("message.%d.body", index), mdOpts)
		card.Node.AddChild(md.Node)
	} else {
		body := widgets.NewText(fmt.Sprintf("message.%d.body", index), widgets.TextOptions{
			Text:  msg.text,
			Style: core.Style{Fg: d.th.text},
			Wrap:  textutil.WrapWord,
		})
		card.Node.AddChild(body.Node)
	}
	wrap.AddChild(card.Node)
	return wrap
}

func (d *demo) bindSessionRoute(name string) {
	d.nav.Bind(route.Route{Kind: route.Session, ID: name}, opentui.ViewBinding{
		Node:  d.chatView,
		Focus: d.composer.Node,
	})
}

func (d *demo) switchSession(index int) {
	if index < 0 || index >= len(d.sessions) {
		return
	}
	d.active = index
	if d.activeTab != 0 {
		d.activeTab = 0
		d.updateTabs()
	}
	d.nav.Replace(route.Route{Kind: route.Session, ID: d.sessions[index].name})
	d.updateRows()
	d.reloadMessages()
	d.setStatus("session: " + d.sessions[index].name)
}

func (d *demo) newSession() {
	name := fmt.Sprintf("session-%d", len(d.sessions)+1)
	d.sessions = append(d.sessions, &session{
		name: name,
		messages: []message{
			{role: "system", text: "New session. Type below, or press Ctrl+P for the command palette."},
		},
	})
	d.bindSessionRoute(name)
	d.rebuildRows()
	d.switchSession(len(d.sessions) - 1)
}

func (d *demo) clearChat() {
	d.sessions[d.active].messages = nil
	d.list.SetCount(0)
	d.setStatus("cleared conversation")
}

func (d *demo) send(text string) {
	text = strings.TrimSpace(text)
	if text == "" {
		return
	}
	s := d.sessions[d.active]
	s.messages = append(s.messages, message{role: "user", text: text})
	s.messages = append(s.messages, message{
		role: "assistant",
		text: "Echo from the local demo: " + strings.ReplaceAll(text, "\n", " ") + "\n\nThis row is a **retained renderable**. Hover it, click it, and it opens a dialog. The transcript scrolls with the wheel; the palette is one command away.\n\n- `widgets.Markdown` renders this body\n- links are clickable in the status bar\n\n> Try clicking a link or pressing `Ctrl+P`.",
	})
	d.composer.SetValue("")
	d.list.SetCount(len(s.messages))
	d.list.ScrollToBottom()
	d.showChat()
	d.setStatus("sent · " + textutil.Truncate(text, 48, "…"))
}

func (d *demo) selectTab(index int) {
	d.activeTab = index
	d.updateTabs()
	switch index {
	case 0:
		d.nav.Replace(route.Route{Kind: route.Session, ID: d.sessions[d.active].name})
		d.setStatus("view: chat")
	case 1:
		d.placeholder.SetText("Files view\n\nThis demo keeps the scope to the interaction model.\nEvery panel, row and dialog below is a renderable node with real bounds.")
		d.nav.Replace(route.Route{Kind: route.Panel, ID: "files"})
		d.setStatus("view: files")
	default:
		d.placeholder.SetText("Settings view\n\nHeader, sidebar, transcript, composer and status bar are all flex nodes.\nClick the sidebar to navigate, or press Ctrl+P.")
		d.nav.Replace(route.Route{Kind: route.Panel, ID: "settings"})
		d.setStatus("view: settings")
	}
}

func (d *demo) showChat() {
	if d.activeTab != 0 {
		d.activeTab = 0
		d.updateTabs()
	}
	d.nav.Replace(route.Route{Kind: route.Session, ID: d.sessions[d.active].name})
}

func (d *demo) setStatus(text string) {
	d.status.SetText(text)
}

func (d *demo) openLatest() {
	s := d.sessions[d.active]
	if len(s.messages) == 0 {
		return
	}
	d.openMessage(len(s.messages) - 1)
}

func (d *demo) openMessage(index int) {
	if d.detail != nil || d.palette != nil {
		return
	}
	s := d.sessions[d.active]
	if index < 0 || index >= len(s.messages) {
		return
	}
	msg := s.messages[index]
	cleanup := func() { d.detail = nil }
	dlg := widgets.NewDialog(widgets.DialogOptions{
		ID:          "message.detail",
		Title:       strings.ToUpper(msg.role) + " · message",
		Width:       72,
		Style:       core.Style{Bg: d.th.surface, Fg: d.th.text},
		BorderStyle: core.Style{Fg: d.th.accent},
		OnClose:     cleanup,
	})
	scroll := widgets.NewScrollBox("message.detail.scroll", widgets.ScrollBoxOptions{
		Background:    core.Style{Bg: d.th.surface},
		Scrollbar:     core.Style{Fg: d.th.border},
		ShowScrollbar: true,
		StickyBottom:  false,
	})
	scroll.Node.Style.Height = core.Px(10)
	var body *core.Node
	if msg.role == "assistant" {
		mdOpts := d.markdownOptions()
		mdOpts.Text = msg.text
		body = widgets.NewMarkdown("message.detail.body", mdOpts).Node
	} else {
		body = widgets.NewText("message.detail.body", widgets.TextOptions{
			Text:  msg.text,
			Style: core.Style{Fg: d.th.text},
			Wrap:  textutil.WrapWord,
		}).Node
	}
	scroll.Content.AddChild(body)
	dlg.Body.AddChild(scroll.Node)
	hint := widgets.NewText("message.detail.hint", widgets.TextOptions{
		Text:  "esc close · click outside · wheel scroll",
		Style: core.Style{Fg: d.th.muted},
	})
	dlg.Footer.Style.Margin.Top = 1
	dlg.Footer.AddChild(hint.Node)
	r := route.Route{Kind: route.Dialog, ID: "message.detail"}
	d.detail = dlg
	d.nav.Bind(r, opentui.ViewBinding{
		Node: dlg.Root, Focus: dlg.Root, Modal: true,
		Close: dlg.Close, OnClose: cleanup,
	})
	if !d.nav.Push(r) {
		cleanup()
		dlg.Close()
		return
	}
}

func (d *demo) commands() []command {
	return []command{
		{id: "session.new", title: "New session", desc: "Create a fresh conversation", run: func() {
			if d.detail != nil {
				d.detail.Close()
			}
			d.newSession()
		}},
		{id: "chat.clear", title: "Clear conversation", desc: "Remove messages from the current session", run: func() {
			if d.detail != nil {
				d.detail.Close()
			}
			d.clearChat()
		}},
		{id: "composer.focus", title: "Focus composer", desc: "Jump to the message input", run: func() {
			if d.detail != nil {
				d.detail.Close()
			}
			d.showChat()
			d.app.Focus(d.composer.Node)
		}},
		{id: "message.latest", title: "Open latest message", desc: "Show the last message in a dialog", run: d.openLatest},
		{id: "app.quit", title: "Quit demo", desc: "Exit the application", run: d.app.Quit},
	}
}

func (d *demo) openPalette() {
	if d.palette != nil {
		return
	}
	d.paletteCommands = d.commands()
	cleanup := func() {
		d.palette = nil
		d.paletteFilter = nil
		d.paletteSelect = nil
	}
	dlg := widgets.NewDialog(widgets.DialogOptions{
		ID:          "palette",
		Title:       "Commands",
		Width:       64,
		Style:       core.Style{Bg: d.th.surface, Fg: d.th.text},
		BorderStyle: core.Style{Fg: d.th.accent},
		OnClose:     cleanup,
	})
	filter := widgets.NewInput("palette.filter", widgets.InputOptions{
		Style:       core.Style{Bg: d.th.panel, Fg: d.th.text},
		FocusStyle:  core.Style{Bg: d.th.panel, Fg: d.th.text},
		CursorStyle: core.Style{Bg: d.th.accent, Fg: d.th.bg},
		Placeholder: "Filter commands…",
		OnChange:    d.filterPalette,
		OnSubmit:    func(string) { d.runSelectedPalette() },
		OnCancel:    func() { dlg.Close() },
	})
	sel := widgets.NewSelect("palette.list", widgets.SelectOptions{
		Style:         core.Style{Fg: d.th.text},
		SelectedStyle: core.Style{Bg: d.th.accentBg, Fg: d.th.text},
		HoverStyle:    core.Style{Bg: d.th.hover},
		Description:   core.Style{Fg: d.th.muted},
		Padding:       core.Symmetric(0, 1),
		MaxVisible:    8,
		OnSelect: func(item widgets.SelectItem, index int) {
			d.runPalette(item.ID)
		},
	})
	dlg.Body.Style.Gap = 1
	dlg.Body.AddChild(filter.Node)
	dlg.Body.AddChild(sel.Node)
	hint := widgets.NewText("palette.hint", widgets.TextOptions{
		Text:  "↑↓ move · enter run · esc close",
		Style: core.Style{Fg: d.th.muted},
	})
	dlg.Footer.Style.Margin.Top = 1
	dlg.Footer.AddChild(hint.Node)

	d.palette = dlg
	d.paletteFilter = filter
	d.paletteSelect = sel
	d.filterPalette("")
	r := route.Route{Kind: route.Dialog, ID: "palette"}
	d.nav.Bind(r, opentui.ViewBinding{
		Node: dlg.Root, Focus: filter.Node, Modal: true,
		Close: dlg.Close, OnClose: cleanup,
	})
	if !d.nav.Push(r) {
		cleanup()
		dlg.Close()
		return
	}
}

func (d *demo) filterPalette(query string) {
	if d.paletteSelect == nil {
		return
	}
	q := strings.ToLower(strings.TrimSpace(query))
	items := make([]widgets.SelectItem, 0, len(d.paletteCommands))
	for _, c := range d.paletteCommands {
		hay := strings.ToLower(c.title + " " + c.desc)
		if q != "" && !strings.Contains(hay, q) {
			continue
		}
		items = append(items, widgets.SelectItem{
			ID:          c.id,
			Label:       c.title,
			Description: c.desc,
		})
	}
	d.paletteSelect.SetItems(items)
}

func (d *demo) runSelectedPalette() {
	if d.paletteSelect == nil {
		return
	}
	item, ok := d.paletteSelect.SelectedItem()
	if !ok {
		return
	}
	d.runPalette(item.ID)
}

func (d *demo) runPalette(id string) {
	if d.palette == nil {
		return
	}
	commands := d.paletteCommands
	d.palette.Close()
	for _, c := range commands {
		if c.id == id {
			c.run()
			return
		}
	}
}
