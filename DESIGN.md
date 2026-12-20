# Design: a Go OpenTUI and a migration path for ggcode

Live implementation state and verification results: [STATUS.md](STATUS.md). Ordered next tasks: [ROADMAP.md](ROADMAP.md). Agent rules: [AGENTS.md](AGENTS.md).

## 1. Verdict

Yes, this is feasible, and the MVP in this repository proves the core of it.

The important conclusion from inspecting `../opencode` is that its "free clicking" is not magic in the application layer: OpenTUI gives every renderable a real rectangle and dispatches mouse events per node. opencode then attaches one-line handlers and reuses the same keymap actions from both mouse and keyboard.

Our current Bubble Tea TUI has the opposite shape: it produces a single string per frame, keeps no widget rectangles, and explicitly discards every mouse message except the wheel (`internal/tui/model_update.go:48`, `internal/tui/model_update_dispatch.go:61`, `internal/tui/update_lifecycle.go:22`). Adding clicks there means hand-maintaining a parallel hit-region map for every panel.

A Go reimplementation of the OpenTUI model is the right structural fix. It does not require CGO, Zig, or a JS runtime. `tcell` provides a mature terminal backend: cell buffer/diff, mouse press/release/motion/wheel, bracketed paste, focus events, CSI-u/Kitty keys, truecolor, Windows/macOS/Linux and a simulation screen for tests. Everything above it (tree, layout, dispatch, focus, widgets) is ours.

## 2. What opencode actually relies on

OpenTUI is a Zig-native terminal renderer with SolidJS bindings. The application sees JSX components with per-node handlers:

- `onMouseDown`, `onMouseUp`, `onMouseMove`, `onMouseOver`, `onMouseOut`, `onMouseScroll`, `onMouseDrag`
- `renderer.useMouse`
- `ScrollBoxRenderable` with built-in wheel/scrollbar behavior
- text selection, link lookup (`renderer.getLinkAt`), copy-on-select

Examples in `../opencode/packages/tui/src`:

- `ui/dialog-select.tsx:803-817` — hover selects a row, click activates it
- `ui/dialog.tsx:79-110` — backdrop closes, card stops propagation
- `routes/session/index.tsx:1837-1888` — scrollbox with sticky bottom and wheel handler
- `ui/pane-resize.ts:49-74` — drag-resize panes
- `feature-plugins/home/footer.tsx:24` — a mouse click dispatches the same `mcp.list` keymap command as the keyboard
- `context/route.tsx` — explicit `navigate()` route state
- `ui/link.tsx` — click opens a URL, backed by cell-level link metadata

Two properties matter: **per-node geometry** and **a shared action layer**. Without either, clicks cannot scale beyond a few hard-coded buttons.

## 3. Why the current ggcode TUI cannot click

- Rendering is immediate-mode: `internal/tui/view.go` builds one string with `lipgloss.JoinVertical/JoinHorizontal`; no component rectangles survive the frame.
- Mouse capture is enabled (`view.go:169`), but clicks are dropped (`internal/tui/model_update.go:47-50`). Only `MouseWheelMsg` has a handler (`internal/tui/model_update_dispatch.go:61`).
- A test pins the current behavior: `internal/tui/layout_test.go:1007` asserts mouse clicks do nothing.
- Panels are mutually exclusive fields (`modelPanel`, `mcpPanel`, ...) selected by an if/else chain in `internal/tui/view_panels.go:15+`. There is no focus stack, z-order, or route abstraction to attach a click to.
- Consequently there is no place to map `(x, y)` to "row 4 of the session list", no hover state, no click-to-focus, and no drag.

This is an architectural gap, not a missing handler.

## 4. Feasibility of a Go OpenTUI

### 4.1 Backend choice

| Option | Verdict |
|--------|---------|
| **tcell v2** | Chosen. Pure Go, stable terminal capabilities, mouse motion/wheel, paste, focus, CSI-u, simulation screen, cell diffing. |
| Bubble Tea as backend | Rejected. It owns the event loop and a string-based `View`; building a retained renderer on top fights the framework. |
| CGO binding to OpenTUI's Zig core | Rejected. Requires CGO + Zig artifacts, and the SolidJS layer is not reusable from Go. |
| tview/tcell widgets | tview has a box model and mouse handlers, but its layout is primitive (grid/forms), styling and lazy lists are limited, and we would still fight its global screen assumptions. Useful as a reference, not as the base. |

### 4.2 Required subsystems

| Subsystem | Difficulty | State in this repo |
|-----------|------------|--------------------|
| Terminal I/O + cell diff | low (tcell) | done |
| Retained tree + clipping + z-order | medium | done |
| Flex layout | high (Yoga subset) | done for the common subset |
| Mouse hit test, bubbling, hover, click synthesis | medium | done |
| Focus + Tab + cursor | low | done |
| Scroll container + scrollbar drag + sticky bottom | medium | done |
| Text measurement/wrapping (CJK, emoji) | medium | done via uniseg |
| Input editing | medium | done (single line) |
| Multi-line Textarea | medium | done (hard newlines, no soft wrap yet) |
| Dialogs/overlays + backdrop semantics | low | done |
| Anchored floating dropdown (menu/picker) | low | done (`widgets.Dropdown`, `App.ShowDropdown`) |
| Keymap shared by mouse/keyboard | low | done |
| Virtualized lists | medium | done (variable heights, visible-only rows; incremental append pending) |
| Markdown/code/diff rendering | medium/high | planned |
| Text selection/copy | medium | planned |
| IME composition | medium/hard | terminal-dependent; mostly committed text today |
| Images (sixel/kitty) | medium | planned |
| Full Yoga parity (wrap, aspect ratio, baseline) | high | not planned for v1 |

Nothing in the list is a research problem. The risk is breadth, not feasibility.

### 4.3 Reactivity model

Go has no SolidJS. Two viable models:

1. **Explicit invalidation (chosen):** widgets mutate state and call `MarkDirty()`; `App` coalesces dirty signals and renders. Thread-crossing updates go through `App.Post(fn)`.
2. Signals/effects: a small reactive package could reduce manual invalidation, but it adds complexity and hides the render loop. Not worth it before the widget set is stable.

Layout currently recomputes on every render. That is fine for the demo and for shells of this size. `VirtualList` already avoids building offscreen transcript rows, but it still recomputes all row heights on width/count changes; incremental measurement and dirty-subtree layout are the next performance tasks.

### 4.4 Scope estimate

- Core renderer/tree/layout/mouse/focus/widgets: **done, ~5k LOC including tests and demo**
- Shell parity for ggcode (header, sidebar, transcript, composer, palette, approval dialogs): **~3-5k LOC**
- Long tail (markdown/code blocks, diff viewer, terminal panes, image preview, selection, search, router/focus stack): **the bulk of the work**
- Migration of 400+ existing TUI files: not a rewrite of business logic; UI panels are ported incrementally while the agent/event layer stays intact.

## 5. Architecture in this repo

```
core/       Rect/Insets/Color/Style, LayoutStyle, Buffer, Node, events, keys
layout/     flex measurement + placement
textutil/   grapheme width, word/char wrapping, truncation
widgets/    Text, Box, Button, Card, ScrollBox, Input, Select, Dialog, Dropdown
keymap/     keyboard command registry shared by mouse handlers
opentui/    App (tcell loop), mouse state machine, focus, blit, conversions
examples/chat  interactive proof: sidebar navigation, transcript, palette, dialogs
```

### 5.1 Rendering

`App.render()`:

1. size buffers to the terminal
2. run flex layout over the active trees (`root`; `overlay` when a dialog exists)
3. draw into a `core.Buffer` with inherited foreground/background
4. blit cells to tcell
5. place the terminal cursor from the focused node
6. `tcell.Show()` (tcell diffs against the physical screen)

Background inheritance is contextual: a `Fill` updates the draw context's background so children and text without an explicit background keep the card color. This avoids the classic "black holes inside colored panels" bug.

### 5.2 Event model

- Hit test returns the deepest visible node containing the point, respecting z-order.
- Mouse events bubble from target to root until a handler returns true or `ev.Stop()`.
- Hover compares old and new ancestor paths and emits `MouseLeave`/`MouseEnter` for the symmetric difference.
- Click = press + release on the same node, movement <= 2 cells, matching button. Second click within 420 ms sets `ClickCount = 2`.
- Keys go to the focused node chain first, then the keymap registry, then app defaults (Ctrl+C quit).
- Tab/Shift+Tab traverse focusables in the active layer (overlay takes priority).

### 5.3 Widgets are nodes with hooks

There is no deep class hierarchy. A widget is a `*core.Node` plus closures:

```go
node.DrawFunc = func(n *core.Node, ctx *core.DrawContext) { ... }
node.EventFunc = func(n *core.Node, ev *core.Event) bool { ... }
node.KeyFunc = func(n *core.Node, ev *core.KeyEvent) bool { ... }
```

This is close to OpenTUI's renderable model while staying idiomatic Go. Custom widgets need no interface boilerplate.

## 6. Test strategy

- Pure unit tests for layout placement, buffer/wide runes, wrapping, input editing, select clicks, scroll offsets.
- `tcell.SimulationScreen` for app-level render and mouse/key routing tests.
- Next: golden frame snapshots for the shell; event scripts (open palette, filter, activate, close) similar to opencode's simulation tests.
- ggcode migration needs parity tests per screen, not just compile success.

## 7. Risks

1. **Terminal diversity:** mouse motion reporting, modifier bits and CSI-u support vary. tcell normalizes much of it; provide `-mouse=false` fallback.
2. **Text selection:** enabling all-motion mouse capture breaks native selection. Long-term: implement in-app selection + OSC52 copy, or only capture motion when needed.
3. **IME/CJK input:** terminals commit composed text; in-app composition UIs are out of scope for v1.
4. **Performance:** recomputing layout every dirty frame is O(tree). Mitigate with dirty-subtree layout, viewport culling and virtual lists before porting long transcripts.
5. **Layout parity:** our flex subset will not match Yoga in every edge case. Keep layouts simple and add golden tests rather than aiming for full parity.
6. **Migration drag:** porting panels one by one can stall. Gate progress on the shell and top user journeys first; keep Bubble Tea available behind a flag.

## 8. Migration plan for ggcode

### Phase 0 — library foundation (this repo)

- Core tree/layout/render/mouse/focus, demo, tests.
- Acceptance met: demo supports click navigation, hover, wheel, dialogs, typing, multi-line composer and resize without panics.

### Phase 1 — shell parity widgets (in progress)

- Done: `VirtualList` transcript viewport, multi-line `Textarea` composer.
- Next: Markdown/code block renderer, split panes, toast, spinner, diff/file-tree primitives, permission/approval dialogs, selection/copy.
- Keymap compatibility layer: map existing ggcode command IDs to human key strings; mouse handlers dispatch the same IDs.

### Phase 2 — `internal/tui2` shell

- New package in ggcode implementing `ggcode --tui=opentui`.
- Reuse the agent/session/event layer; bridge stream events with `app.Post`.
- Implement: header/status, session sidebar, transcript, composer, command palette, approval dialog, usage/context bars.
- Keep `internal/tui` (Bubble Tea) as the default until parity.

### Phase 3 — panels and navigation

- Add a proper route/panel stack (home/session/panel/dialog) instead of exclusive struct fields.
- Port panels in order of usage: model/provider, MCP, skills, usage/stats, IM connectors, hooks, sessions/history.
- Golden-frame tests per panel; event-script tests for mouse/keyboard equivalence.

### Phase 4 — default switch

- Opt-in via config/flag, then default after a release cycle.
- Keep Bubble Tea fallback for small terminals, no-mouse sessions, and regressions.
- Remove the old TUI only when all panels have ports and parity tests pass.

## 9. Open questions

- Router: implement a small `Route` stack in the library, or keep navigation in ggcode application state?
- Virtual list API: variable heights are implemented; the remaining decision is the incremental height-cache layout and how item mutation is signalled.
- Selection: cell-based selection in the buffer vs. per-node text selection?
- Clipboard: OSC52 only, or tcell's clipboard events plus platform helpers?
- Image protocols: prioritize Kitty graphics vs. sixel, or leave to a plugin?

These are implementation choices, not blockers. The core bet — retained tree + per-node mouse dispatch + shared keymap commands — is validated by the demo and the tests in this repository.
