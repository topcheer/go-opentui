# go-opentui

A retained-mode terminal UI runtime for Go, modeled after [OpenTUI](https://github.com/sst/opentui) and the opencode TUI.

The goal is simple: make **clicking, hovering, scrolling and navigating a terminal UI as natural as a native component tree**, instead of hand-computing coordinates inside an immediate-mode `View() string`.

```
go run ./examples/chat
```

Try the sidebar, tabs, transcript rows, wheel scrolling, the scrollbar, drag-select + `Ctrl+Shift+C` to copy, `Ctrl+P`, `Ctrl+N`, `Ctrl+L`, `Tab`, `Enter` to send, `Ctrl+J` for a newline, and terminal resizing. Pass `-mouse=false` if you want the terminal's native text selection instead of mouse capture, or `-motion=cell` to request drag-only mouse reports (no hover motion).

Project docs: [STATUS.md](STATUS.md) (verified state and known gaps), [ROADMAP.md](ROADMAP.md) (ordered tasks with acceptance criteria), [AGENTS.md](AGENTS.md) (agent handoff rules), [DESIGN.md](DESIGN.md) (architecture and ggcode migration plan).

## Why

The current ggcode TUI is built with Bubble Tea + lipgloss. It renders one large string per frame, so it has no component bounds and no hit testing; mouse clicks are dropped. OpenTUI gets free click targets because its renderer owns a retained tree of renderables with real layout rectangles, and dispatch is done per node.

go-opentui reimplements that model in pure Go on top of [tcell](https://github.com/gdamore/tcell):

- Retained renderable tree with parent/child, z-order, clipping and visibility
- Flex layout engine (row/column, grow/shrink, justify, align, gap, padding/margin, min/max, percent, absolute)
- Native-grade mouse dispatch: down/up/click/double-click, hover enter/leave, wheel, drag, per-node handlers, bubbling
- Focus management, Tab traversal, cursor placement
- ScrollBox with wheel, draggable scrollbar, sticky bottom
- Text selection with mouse drag or Shift+arrows/Home/End, reverse highlight, copy on release and `Ctrl+Shift+C` (OSC52 + platform clipboard fallback)
- VirtualList with variable row heights, visible-only building, sticky bottom
- Text with word/char wrapping, CJK/emoji widths, truncation, alignment, hyperlinks
- Input, Textarea, Button, Card, Select, Dialog, Dropdown (anchored floating list), Meter and command palette building blocks
- Markdown with headings, lists, quotes, fenced code blocks, inline emphasis/code, clickable links, and `HeightFor` measurement for virtualized transcripts
- One keymap registry shared by keyboard and mouse actions
- tcell backend: truecolor, bracketed paste, focus events, CSI-u/Kitty keys, Windows/macOS/Linux, simulation screen for tests
- CGO-free

## Status

This repository is an MVP / foundation, not a finished OpenTUI port. What works today is enough to run the interactive demo and to validate the architecture:

| Area | State |
|------|-------|
| Renderable tree, hit test, clipping | done |
| Flex layout subset | done |
| Mouse dispatch + hover + click + wheel | done |
| ScrollBox + scrollbar drag + sticky bottom | done, + ScrollBy for keyboard scrolling |
| VirtualList (variable heights, visible-only rows) | done, incremental append + per-width caches + Refresh/ScrollBy |
| Textarea (multi-line, grow to max lines) | done, soft wrap + NoWrap |
| Input/select/button/card/dialog | done, focusable keyboard buttons + scrollable dialog bodies |
| Keymap + focus + Tab | done, app-bindable Tab/Shift+Tab + Alt shortcuts |
| tcell backend + simulation tests | done |
| Markdown / code rendering | done |
| Diff / table / standalone line numbers / usage meter | done |
| Rich text (styled spans, links, wrapping) | done |
| Text selection / copy | done |
| Clipboard paste / toast / spinner | done |
| Golden snapshots + storybook | done |
| IME composition polish | planned |
| Images (sixel/kitty graphics) | planned |
| Full Yoga parity | planned |
| Router / panel / focus stack | done |
| Resize observer + Size() | done |

## Architecture

```
tcell (terminal I/O, cell diff, events)
  └─ opentui.App        event loop, focus, mouse state, render loop
       ├─ core.Node     retained renderable tree, bounds, handlers
       ├─ layout        flex measurement and placement
       ├─ core.Buffer   double-buffered cell grid + wide-rune handling
       └─ widgets       Text, Box, ScrollBox, VirtualList, Textarea, Input, Select, Dialog, Dropdown...
```

A node owns a rectangle and an optional `DrawFunc` / `EventFunc` / `KeyFunc`. The app hit-tests the tree, bubbles mouse events through the hit chain, and renders dirty frames into a cell buffer before `tcell.Show()` diffs it to the terminal.

```go
app := opentui.New(opentui.Options{Mouse: true})
root := app.Root()
root.Style.Direction = core.Row

sidebar := widgets.NewCard("side", widgets.CardOptions{
    Style:   core.Style{Bg: core.Palette(236)},
    Hover:   core.Style{Bg: core.Palette(238)},
    OnClick: func() { /* navigate */ },
})
sidebar.Node.Style.Width = core.Px(24)
sidebar.Node.AddChild(widgets.NewText("side.label", widgets.TextOptions{
    Text: "Sessions",
}).Node)

root.AddChild(sidebar.Node)
app.Run()
```

## Layout supported

- `Direction`: row / column
- `Justify`: start, end, center, space-between, space-around, space-evenly
- `Align`: auto, start, end, center, stretch (cross axis, per-child override)
- `Gap`, `Padding`, `Margin`
- `Width` / `Height`: auto, points, percent
- `MinWidth` / `MinHeight` / `MaxWidth` / `MaxHeight`
- `FlexGrow` / `FlexShrink` / `FlexBasis`
- `Position`: relative / absolute with top/right/bottom/left
- overflow clipping via `ClipChildren`

Not yet: flex wrap, aspect ratio, display none, nested percentage edge cases, baseline alignment.

## Mouse model

- Events are hit-tested against the retained tree (z-order aware)
- Handlers bubble from the deepest node to the root
- `MouseEnter` / `MouseLeave` are delivered along the old/new hover paths
- A click is synthesized from press + release on the same node with < 2 cells of movement
- `ClickCount == 2` is reported for a second click within 420 ms
- Wheel events bubble, so a row can stay transparent while its ScrollBox handles scrolling
- Drag: `MouseMove` carries the pressed button mask; scrollbar drag is built in
- Cell-level selection: left-button drag selects rendered text (including wide CJK/emoji runes), copies on release, suppresses accidental clicks; Shift+arrows/Home/End extend the selection from the focused cursor; `Ctrl+Shift+C` re-copies
- `Options.MouseMotion`: `MouseMotionAll` (default, hover) or `MouseMotionCell` (drag/button events only); `App.SetMouseCapture(false)` returns to native terminal selection at runtime

## Testing

```bash
go test ./...
go vet ./...

go run ./examples/storybook             # interactive component fixture browser
go test ./examples/storybook -update    # regenerate golden snapshots after intentional visual changes
```

Widget/layout/render tests cover flex placement, clipping, wide runes, input/textarea editing, select hover/click, scroll offsets, virtual-list visible ranges and app-level hit-testing. `tcell`'s simulation screen is used for render, mouse and run-loop tests. `snapshot/` adds golden-frame tests: `examples/storybook` renders nine fixtures on a simulation screen and compares serialized text/styles against `testdata/*.golden`, printing a readable line diff on mismatch. The full check is `go test -race ./...` plus `go vet ./...`.

## Relationship to OpenTUI

OpenTUI is a Zig-native renderer with SolidJS bindings. This project borrows the **model**, not the code:

| OpenTUI | go-opentui |
|---------|------------|
| `<box>`, `<text>`, `<scrollbox>` | `core.Node`, `widgets.Text`, `widgets.ScrollBox` |
| Virtualized lists | `widgets.VirtualList` |
| `<textarea>` | `widgets.Textarea` |
| Yoga flex props | `core.LayoutStyle` + `layout` |
| `onMouseUp`, `onMouseMove`, `onMouseOver`, `onMouseOut`, `onMouseScroll`, `onMouseDrag` | `node.EventFunc` with `MouseDown/Up/Move/Enter/Leave/Scroll/Click` |
| `useMouse` renderer option | `opentui.Options.Mouse` + tcell mouse flags |
| Solid reactivity | explicit `MarkDirty()` + `App.Post()` |
| `keymap.dispatch()` | `keymap.Registry.Dispatch()` |
| Route provider / dialog stack | `opentui.Navigator` + `ViewBinding` + `App.PushLayer`/`FocusStack` |

## Migrating ggcode

See [DESIGN.md](DESIGN.md) for the analysis and migration plan, and [ROADMAP.md](ROADMAP.md) for the ordered backlog. Short version:

1. Finish the remaining shell widgets (Markdown/code/diff, selection/copy, router/focus stack, toast/spinner) and publish the module before importing it into ggcode.
2. Build a `ggcode --tui=opentui` shell in a new `internal/tui2` package, reusing the existing agent/event layer through `App.Post`.
3. Port the shell first (header, session sidebar, transcript, composer, command palette, approval dialogs), keep Bubble Tea as fallback.
4. Port panels incrementally; parity tests via tcell simulation and golden frames.
5. Switch the default only after the new shell reaches feature parity.

## License

MIT
