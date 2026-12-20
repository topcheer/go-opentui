package main

import (
	"fmt"
	"strconv"

	"github.com/topcheer/go-opentui/core"
	"github.com/topcheer/go-opentui/opentui"
	"github.com/topcheer/go-opentui/textutil"
	"github.com/topcheer/go-opentui/widgets"
)

type storyTheme struct {
	bg       core.Color
	panel    core.Color
	surface  core.Color
	border   core.Color
	text     core.Color
	muted    core.Color
	accent   core.Color
	accentBg core.Color
	green    core.Color
	yellow   core.Color
	red      core.Color
}

func defaultStoryTheme() storyTheme {
	return storyTheme{
		bg:       core.Palette(234),
		panel:    core.Palette(235),
		surface:  core.Palette(236),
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

type fixture struct {
	ID    string
	Title string
	Build func(th storyTheme) *core.Node
	Focus func(app *opentui.App)
}

// newFixtures constructs fresh component fixtures. Each fixture owns its
// widgets so the storybook can rebuild the current view at any time.
func newFixtures() []fixture {
	th := defaultStoryTheme()
	return []fixture{
		textFixture(th),
		selectFixture(th),
		dialogFixture(th),
		dropdownFixture(th),
		virtualListFixture(th),
		textareaFixture(th),
		markdownFixture(th),
		diffFixture(th),
		tableFixture(th),
		richTextFixture(th),
		lineNumbersFixture(th),
	}
}

func textFixture(th storyTheme) fixture {
	body := core.NewNode("fixture.text")
	body.Style.Direction = core.Column
	body.Style.Gap = 1
	body.AddChild(widgets.NewText("text.paragraph", widgets.TextOptions{
		Text:  "A wrapped paragraph of plain text with CJK 宽度计算 and emoji 🌈 so the snapshot covers multi-cell graphemes as well as ordinary words.",
		Style: core.Style{Fg: th.text},
		Wrap:  textutil.WrapWord,
	}).Node)
	body.AddChild(widgets.NewText("text.styled", widgets.TextOptions{
		Text:  "BOLD · dim · italic · underline",
		Style: core.Style{Fg: th.accent, Bold: true},
	}).Node)
	body.AddChild(widgets.NewText("text.muted", widgets.TextOptions{
		Text:  "Centered label",
		Style: core.Style{Fg: th.muted, Underline: true},
		Align: widgets.AlignCenter,
	}).Node)
	return fixture{
		ID:    "text",
		Title: "Text wrapping and styles",
		Build: func(storyTheme) *core.Node { return body },
	}
}

func selectFixture(th storyTheme) fixture {
	sel := widgets.NewSelect("fixture.select", widgets.SelectOptions{
		Items: []widgets.SelectItem{
			{ID: "sessions", Label: "Sessions", Description: "Browse and resume conversations"},
			{ID: "models", Label: "Models", Description: "Pick a provider and model"},
			{ID: "mcp", Label: "MCP servers", Description: "Connected tool servers"},
			{ID: "disabled", Label: "Disabled entry", Description: "Not selectable", Disabled: true},
			{ID: "usage", Label: "Usage", Description: "Tokens and context stats"},
		},
		Style:         core.Style{Fg: th.text},
		SelectedStyle: core.Style{Bg: th.accentBg, Fg: th.text},
		HoverStyle:    core.Style{Bg: th.surface},
		Description:   core.Style{Fg: th.muted},
		Padding:       core.Symmetric(0, 1),
	})
	sel.SetSelected(1)
	return fixture{
		ID:    "select",
		Title: "Select with descriptions and a disabled row",
		Build: func(storyTheme) *core.Node { return sel.Node },
		Focus: func(app *opentui.App) { app.Focus(sel.Node) },
	}
}

func dialogFixture(th storyTheme) fixture {
	dlg := widgets.NewDialog(widgets.DialogOptions{
		ID:          "fixture.dialog",
		Title:       "Confirm action",
		Width:       50,
		Style:       core.Style{Bg: th.surface, Fg: th.text},
		BorderStyle: core.Style{Fg: th.accent},
	})
	dlg.Body.Style.Gap = 1
	dlg.Body.AddChild(widgets.NewText("dialog.body", widgets.TextOptions{
		Text:  "This dialog is a retained tree centered in the story body. It uses the same widget as the chat demo.",
		Style: core.Style{Fg: th.text},
		Wrap:  textutil.WrapWord,
	}).Node)
	dlg.Footer.Style.Margin.Top = 1
	dlg.Footer.AddChild(widgets.NewText("dialog.hint", widgets.TextOptions{
		Text:  "esc close · click outside",
		Style: core.Style{Fg: th.muted},
	}).Node)
	return fixture{
		ID:    "dialog",
		Title: "Dialog card",
		Build: func(storyTheme) *core.Node { return dlg.Root },
	}
}

func dropdownFixture(th storyTheme) fixture {
	stage := core.NewNode("fixture.dropdown.stage")
	stage.Style.Direction = core.Column
	stage.Style.Width = core.Percent(100)
	stage.Style.Height = core.Px(12)
	stage.ClipChildren = true
	trigger := widgets.NewButton("fixture.dropdown.trigger", widgets.ButtonOptions{
		Label: " History ▾ ",
		Style: core.Style{Fg: th.text, Bg: th.panel},
		Hover: core.Style{Fg: th.accent, Bg: th.panel},
	})
	trigger.Node.Style.Margin.Left = 2
	trigger.Node.Style.Margin.Top = 1
	stage.AddChild(trigger.Node)
	d := widgets.NewDropdown(widgets.DropdownOptions{
		ID:    "fixture.dropdown",
		Width: 44,
		Items: []widgets.SelectItem{
			{ID: "s1", Label: "tui2 tool rendering", Description: "today · glm-5.3"},
			{ID: "s2", Label: "opentui dropdown widget", Description: "today · glm-5.3"},
			{ID: "s3", Label: "CI flake triage", Description: "yesterday · glm-5.2"},
			{ID: "s4", Label: "release v0.4.8", Description: "Dec 18 · glm-5.2", Disabled: true},
		},
		Style:         core.Style{Bg: th.surface, Fg: th.text},
		BorderStyle:   core.Style{Fg: th.accent},
		SelectedStyle: core.Style{Bg: th.accentBg, Fg: th.text},
		HoverStyle:    core.Style{Bg: th.panel},
		Description:   core.Style{Fg: th.muted},
	})
	d.Root.Style.Position = core.PositionAbsolute
	stage.AddChild(d.Root)
	// The panel anchors itself on the first layout pass, once the trigger
	// has bounds.
	d.Open(trigger.Node, 0, 0)
	return fixture{
		ID:    "dropdown",
		Title: "Dropdown anchored under its trigger",
		Build: func(storyTheme) *core.Node { return stage },
		Focus: func(app *opentui.App) { app.Focus(d.Select.Node) },
	}
}

func virtualListFixture(th storyTheme) fixture {
	list := widgets.NewVirtualList("fixture.list", widgets.VirtualListOptions{
		Background:      core.Style{Bg: th.surface},
		Scrollbar:       core.Style{Fg: th.accent},
		ShowScrollbar:   true,
		FixedItemHeight: 1,
		Build: func(index int) *core.Node {
			style := core.Style{Fg: th.text}
			if index%2 == 0 {
				style = core.Style{Fg: th.muted}
			}
			return widgets.NewText(fmt.Sprintf("list.row.%d", index), widgets.TextOptions{
				Text:  fmt.Sprintf("%02d  VirtualList row · visible-only build", index+1),
				Style: style,
			}).Node
		},
	})
	list.Node.Style.Height = core.Px(14)
	list.SetCount(40)
	return fixture{
		ID:    "virtual_list",
		Title: "Virtual list with scrollbar",
		Build: func(storyTheme) *core.Node { return list.Node },
	}
}

func textareaFixture(th storyTheme) fixture {
	ta := widgets.NewTextarea("fixture.textarea", widgets.TextareaOptions{
		Value:        "Soft wrap keeps the composer readable even when a line is much longer than the available width, and the cursor stays visible.\n这是一段中文输入用来验证软换行是否会把文字在可用宽度内折行并且光标始终可见同时组件高度会随着行数增长直到最大行数限制为止",
		Style:        core.Style{Bg: th.surface, Fg: th.text},
		FocusStyle:   core.Style{Bg: th.surface, Fg: th.text},
		CursorStyle:  core.Style{Bg: th.accent, Fg: th.bg},
		Placeholder:  "Message…",
		MinLines:     4,
		MaxLines:     6,
		EnterSubmits: true,
	})
	ta.Node.Style.Width = core.Percent(100)
	return fixture{
		ID:    "textarea",
		Title: "Textarea soft wrap with CJK",
		Build: func(storyTheme) *core.Node { return ta.Node },
		Focus: func(app *opentui.App) { app.Focus(ta.Node) },
	}
}

func markdownFixture(th storyTheme) fixture {
	md := widgets.NewMarkdown("fixture.markdown", widgets.MarkdownOptions{
		Text:            "# Storybook Markdown\n\nA **bold** paragraph with *italic*, `inline code`, and a [link](https://example.dev).\n\n- first bullet with CJK 中文换行\n- second bullet\n\n> quoted line with a muted quote style\n\n```go\nfunc hello() string { return \"world\" }\n```\n\n---\nRendered with widgets.Markdown.",
		Style:           core.Style{Fg: th.text},
		HeadingStyle:    core.Style{Fg: th.accent, Bold: true},
		InlineCodeStyle: core.Style{Fg: th.yellow, Bg: th.surface},
		LinkStyle:       core.Style{Fg: th.accent, Underline: true},
		QuoteStyle:      core.Style{Fg: th.muted, Italic: true},
		RuleStyle:       core.Style{Fg: th.border},
		BulletStyle:     core.Style{Fg: th.accent},
		Wrap:            textutil.WrapWord,
		Code: widgets.CodeBlockOptions{
			Style:        core.Style{Bg: th.surface, Fg: th.text},
			LabelStyle:   core.Style{Fg: th.muted},
			KeywordStyle: core.Style{Fg: th.accent, Bold: true},
			StringStyle:  core.Style{Fg: th.green},
			CommentStyle: core.Style{Fg: th.muted, Italic: true},
			NumberStyle:  core.Style{Fg: th.yellow},
		},
	})
	return fixture{
		ID:    "markdown",
		Title: "Markdown blocks, links, and code",
		Build: func(storyTheme) *core.Node { return md.Node },
	}
}

func diffFixture(th storyTheme) fixture {
	diff := widgets.NewDiff("fixture.diff", widgets.DiffOptions{
		Text: "diff --git a/hello.go b/hello.go\n" +
			"index 1a2b3c4..5d6e7f8 100644\n" +
			"--- a/hello.go\n" +
			"+++ b/hello.go\n" +
			"@@ -1,4 +1,5 @@\n" +
			" package main\n" +
			" \n" +
			"+// added comment\n" +
			" func main() {\n" +
			"-    println(\"old\")\n" +
			"+    println(\"new\")\n" +
			" }\n",
		Style:     core.Style{Fg: th.text},
		AddStyle:  core.Style{Fg: th.green},
		DelStyle:  core.Style{Fg: th.red},
		HunkStyle: core.Style{Fg: th.accent, Bold: true},
		FileStyle: core.Style{Fg: th.text, Bold: true},
	})
	diff.Node.Style.Width = core.Percent(100)
	return fixture{
		ID:    "diff",
		Title: "Unified diff coloring and hunks",
		Build: func(storyTheme) *core.Node { return diff.Node },
	}
}

func tableFixture(th storyTheme) fixture {
	table := widgets.NewTextTable("fixture.table", widgets.TextTableOptions{
		Headers: []string{"Session", "Turns", "Model", "Notes"},
		Rows: [][]string{
			{"welcome", "12", "gpt-5", "short note"},
			{"layout-engine", "8", "claude", "longer note that wraps inside its column when space is tight"},
			{"mouse-dispatch", "5", "本地模型", "中文说明与 emoji 🌈"},
		},
		Style:       core.Style{Fg: th.text},
		HeaderStyle: core.Style{Fg: th.accent, Bold: true},
		Align:       []widgets.TextAlign{widgets.AlignLeft, widgets.AlignRight, widgets.AlignLeft, widgets.AlignLeft},
	})
	table.Node.Style.Width = core.Percent(100)
	return fixture{
		ID:    "text_table",
		Title: "TextTable alignment and wrapping",
		Build: func(storyTheme) *core.Node { return table.Node },
	}
}

func richTextFixture(th storyTheme) fixture {
	rich := widgets.NewRichText("fixture.richtext", widgets.RichTextOptions{
		Style: core.Style{Fg: th.text},
		Spans: []widgets.Span{
			{Text: "Status ", Style: core.Style{Fg: th.muted}},
			{Text: "running", Style: core.Style{Fg: th.accent, Bold: true}},
			{Text: " \u00b7 ", Style: core.Style{Fg: th.muted}},
			{Text: "7m45s", Style: core.Style{Fg: th.muted}},
			{Text: "\n"},
			{Text: "29f71375", Style: core.Style{Fg: th.accent}},
			{Text: " release(ios): 1.0.162 (2026120703) \u2014 explicit-modules-off build"},
			{Text: "\n"},
			{Text: "docs: ", Style: core.Style{Fg: th.muted}},
			{Text: "https://opentui.dev", Style: core.Style{Fg: th.accent, Underline: true}, Link: "https://opentui.dev"},
			{Text: " \u4e2d\u6587\u8bf4\u660e\u4e0e emoji \U0001F308 that wraps when the storybook frame is narrow"},
		},
		Wrap: textutil.WrapWord,
	})
	rich.Node.Style.Width = core.Percent(100)
	return fixture{
		ID:    "rich_text",
		Title: "RichText styled spans, links and wrapping",
		Build: func(storyTheme) *core.Node { return rich.Node },
	}
}

func lineNumbersFixture(th storyTheme) fixture {
	row := core.NewNode("fixture.linenumbers")
	row.Style.Direction = core.Row
	gutter := widgets.NewLineNumber("fixture.linegutter", widgets.LineNumberOptions{
		Start:        10,
		Count:        6,
		Current:      12,
		Style:        core.Style{Fg: th.muted},
		CurrentStyle: core.Style{Fg: th.accent, Bold: true},
		Separator:    " │ ",
	})
	code := widgets.NewCodeBlock("fixture.linecode", widgets.CodeBlockOptions{
		Code:         "func greet(name string) string {\n    return \"hello \" + name\n}\n\n// gutter + code block\nfmt.Println(greet(\"opentui\"))",
		Language:     "go",
		HideLabel:    true,
		Style:        core.Style{Bg: th.surface, Fg: th.text},
		KeywordStyle: core.Style{Fg: th.accent, Bold: true},
		StringStyle:  core.Style{Fg: th.green},
		Padding:      core.Symmetric(0, 1),
	})
	code.Node.Style.FlexGrow = 1
	row.AddChild(gutter.Node)
	row.AddChild(code.Node)
	return fixture{
		ID:    "line_numbers",
		Title: "LineNumber gutter beside a code block",
		Build: func(storyTheme) *core.Node { return row },
	}
}

// storyRoot builds the complete storybook frame: header, body with the chosen
// fixture, and footer with key hints.
func storyRoot(f fixture, index, total int) *core.Node {
	th := defaultStoryTheme()
	root := core.NewNode("story.root")
	root.Style.Direction = core.Column
	root.Style.Width = core.Percent(100)
	root.Style.Height = core.Percent(100)
	root.DrawFunc = func(n *core.Node, ctx *core.DrawContext) {
		ctx.Fill(n.Bounds, core.Style{Bg: th.bg})
	}

	header := core.NewNode("story.header")
	header.Style.Direction = core.Row
	header.Style.Height = core.Px(1)
	header.Style.Padding = core.Symmetric(0, 1)
	header.Style.Gap = 2
	header.DrawFunc = func(n *core.Node, ctx *core.DrawContext) {
		ctx.Fill(n.Bounds, core.Style{Bg: th.panel})
	}
	title := widgets.NewText("story.title", widgets.TextOptions{
		Text:  "go-opentui storybook",
		Style: core.Style{Fg: th.accent, Bold: true},
	})
	title.Node.Style.FlexGrow = 1
	header.AddChild(title.Node)
	header.AddChild(widgets.NewText("story.fixture", widgets.TextOptions{
		Text:  fmt.Sprintf("%s · %s", strconv.Itoa(index+1), f.Title),
		Style: core.Style{Fg: th.text},
	}).Node)

	body := core.NewNode("story.body")
	body.Style.Direction = core.Column
	body.Style.FlexGrow = 1
	body.Style.Padding = core.Symmetric(1, 2)
	body.AddChild(f.Build(th))

	footer := core.NewNode("story.footer")
	footer.Style.Direction = core.Row
	footer.Style.Height = core.Px(1)
	footer.Style.Padding = core.Symmetric(0, 1)
	footer.DrawFunc = func(n *core.Node, ctx *core.DrawContext) {
		ctx.Fill(n.Bounds, core.Style{Bg: th.panel})
	}
	footer.AddChild(widgets.NewText("story.hints", widgets.TextOptions{
		Text:  fmt.Sprintf("ctrl+n/p next/prev · 1-%d jump · tab focus · ctrl+q quit", total),
		Style: core.Style{Fg: th.muted},
	}).Node)

	root.AddChild(header)
	root.AddChild(body)
	root.AddChild(footer)
	return root
}

// buildStory installs the fixture at index as the app root and applies its
// focus.
func buildStory(app *opentui.App, index int) {
	fixtures := newFixtures()
	if index < 0 || index >= len(fixtures) {
		return
	}
	f := fixtures[index]
	app.SetRoot(storyRoot(f, index, len(fixtures)))
	if f.Focus != nil {
		f.Focus(app)
	}
}
