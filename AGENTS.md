# Agent guide

This repository is a pure-Go retained-mode terminal UI runtime, modeled after OpenTUI and intended as the replacement interaction layer for ggcode's Bubble Tea TUI.

Read these in order:

1. `STATUS.md` — what exists now, what is broken, what was verified.
2. `ROADMAP.md` — the ordered task list with acceptance criteria.
3. `DESIGN.md` — architecture, feasibility analysis and the ggcode migration plan.
4. `README.md` — public API sketch and component overview.

## Hard constraints

- Pure Go, no CGO. The terminal backend is `github.com/gdamore/tcell/v2`.
- Keep the retained-tree model: every interactive element is a `core.Node` with real bounds; never regress to immediate-mode string rendering.
- Mouse and keyboard must share actions through `keymap.Registry`; a clickable hint must dispatch the same command as its shortcut.
- `MarkDirty()` is called from the UI goroutine. Background goroutines must mutate state through `App.Post(func())`.
- Use `go build ./...`, `go vet ./...`, `go test -race ./...` before declaring work done.
- Update `STATUS.md` and `ROADMAP.md` when a task lands or its scope changes.

## Commands

```bash
go run ./examples/chat          # interactive demo
go test ./...                   # unit + simulation tests
go test -race ./...             # required before handoff
go vet ./...
gofmt -l .                      # must be empty
go build ./...
```

Cross-platform sanity:

```bash
for os in linux windows darwin; do
  for arch in amd64 arm64; do
    CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build ./...
  done
done
```

## Layout invariants

- `layout.Compute(root, w, h)` lays out a tree. `layout.Place(node, rect)` lays out one subtree at an explicit rectangle.
- Nodes added directly by a widget (virtual-list rows, absolutely managed children) must set `SkipLayout = true`; the parent layout will ignore them. Position and lay them out manually with `layout.Place`.
- A `VirtualList` node must get a definite height (usually `FlexGrow`) because its normal flow children are all `SkipLayout`; it measures as zero content otherwise.
- Background inheritance is contextual: always paint through `core.DrawContext.Fill` / `.Text`. A `Fill` with an explicit background updates the local draw context so text and children without a background keep the card color. Do not write directly to `ctx.Buf` unless you handle backgrounds yourself.
- Clipping is done by `Node.ClipChildren` plus the draw-context clip. Scroll containers rely on this.

## Mouse and focus invariants

- `HitTest` returns the deepest visible node under the cursor. Mouse events bubble to ancestors until a handler returns `true` or `ev.Stop()` is called.
- `MouseEnter` / `MouseLeave` are delivered directly to the affected nodes (not bubbled); hover styling belongs in `EventFunc`.
- A click is synthesized from press/release on the same node within 2 cells; a second click within 420 ms sets `ClickCount = 2`.
- Dialogs and panels open through `App.PushLayer` with `LayerOptions{Focus, Close}`. The previous focus is saved on `App.FocusStack()` and restored when the layer closes; `Dialog.Close()` detaches its root and the app reconciles the layer automatically. `Esc` unwinds the top layer even when focus is nil or unhandled. Modal layers (the default) swallow pointer events outside their node and scope key/Tab routing to the top layer; `PassThrough: true` opts out. Global `Keymap` commands still run while a modal is open. `route.Stack` tracks app-level navigation (`Home`/`Session`/`Panel`/`Dialog`). For routed apps, bind routes to views with `opentui.NewNavigator(app)` and `ViewBinding{Node, Focus, Modal, Close, ...}`: non-modal routes manage base visibility/focus, modal routes push layers, and `App.AddLayerObserver` reconciles self-detaching dialogs so `Navigator.Pop`/callbacks stay in sync.
- Mouse capture is enabled by `Options.Mouse`. `go run ./examples/chat -mouse=false` restores terminal-native text selection; `-motion=cell` requests drag-only motion (no hover). `App.SetMouseCapture(bool)` toggles at runtime.
- Drag selection is cell-buffer based: a left drag past the anchor cell activates it and suppresses click synthesis; releasing copies to clipboard; `Ctrl+Shift+C` copies again. Widgets that consume `MouseDown` (scrollbar, Input/Textarea, Dialog card) do not begin drag selection. Shift+arrows/Home/End extend a selection from the focused cursor/cell via `App.handleKey`.

## Where things live

| Path | Responsibility |
|------|----------------|
| `core/` | geometry, colors, styles, layout style, keys, events, cell buffer, renderable node |
| `layout/` | flex measure/placement, `SkipLayout`, `Place` |
| `textutil/` | grapheme width, word/char wrapping, truncation |
| `opentui/` | tcell loop, render/blit, mouse state machine, focus + focus stack, panel layers, route/view `Navigator`, keymap wiring |
| `widgets/` | Text, Box, Button, Card, ScrollBox, Input, Select, Dialog, VirtualList, Textarea, Markdown, CodeBlock, Diff, TextTable, LineNumber |
| `route/` | application-level navigation stack (`Home`, `Session`, `Panel`, `Dialog`) |
| `snapshot/` | SimulationScreen capture, serialization, golden comparison + diff |
| `keymap/` | command registry shared by keyboard and mouse actions |
| `examples/chat/` | interactive acceptance demo |
| `examples/storybook/` | component fixtures + golden snapshots |
| `*_test.go` | unit tests; `opentui/run_test.go` uses tcell's simulation screen |

## Testing patterns

- Widget tests are same-package tests (`package widgets`) and may inspect private state.
- Layout tests build nodes with fixed sizes, call `layout.Compute`, and assert `core.Rect`.
- App-level tests use `tcell.NewSimulationScreen`, `Options{Screen: sim}`, `<-App.Ready()`, then `sim.InjectMouse` / `App.handleKey`. Do not read the simulation screen before `Ready`.
- Prefer behavior tests for logic. Use golden snapshots for visual/widget-layout changes: `snapshot.Capture` renders on a `tcell.SimulationScreen` and `snapshot.Assert` compares `testdata/<name>.golden` with a line diff. Fixtures live in `examples/storybook/fixtures.go`; regenerate after intentional visual changes with `go test ./examples/storybook -update` and review the golden diff.

## Known traps

- `VirtualList` measures rows lazily and incrementally: `SetCount` append measures only new rows at the current width, width switches restore from a small per-width cache (max 4), and scrolling builds only visible rows. Call `ItemChanged(index)` when one row's content changes, `Invalidate()` for bulk changes, `Reload(n)` to replace all content. Its `HeightFor` must exactly match what the row renderer produces; otherwise rows clip or leave gaps. For Markdown bodies use `widgets.MarkdownHeight(text, bodyWidth, opts)` with the same options passed to `NewMarkdown` (layout-affecting code padding/label/line-number settings included).
- `Markdown` caches layout by text+width; after mutating style/code fields directly call `Invalidate()`. `SetText` invalidates automatically.
- `VirtualList.OnLayout` adds/removes row children, which marks the tree dirty and can cause one extra frame. This is expected today.
- `Textarea` soft-wraps at cell width (prefers the last space, breaks CJK/wide runes safely) and syncs its explicit height to visual lines when wrapping is enabled; vertical movement and clicks use visual lines. `NoWrap: true` disables wrapping and scrolls horizontally instead. `EnterSubmits` plus `Ctrl+J` is the portable newline path; Shift+Enter only works where the terminal reports it. IME committed text works, but there is no inline pre-edit UI.
- `App.PushLayer` adds the layer node to `App.Overlay()` and keeps it on top; do not add a layer node to the overlay yourself as well. `Focus: nil` intentionally clears focus so hidden layers cannot receive keys. Layer nodes that remove themselves (for example `Dialog.Close`) are reconciled on the next key/mouse event or render; focus is restored from the layer's saved entry.
- `Select` supports `MaxVisible` row windowing (keyboard selection and mouse wheel move the window) so long lists fit inside a dialog; the demo palette sets it to 8. Set `DialogOptions.ScrollBody` when building tall dialog content (it wraps `Body` in a `ScrollBox` with a scrollbar); `Body` remains the node callers add children to.
- `Diff`, `TextTable`, and `LineNumber` cache layouts/state; after mutating style/rows fields directly call `Invalidate()` (`SetText`/`SetRows`/`SetHeaders` do it for you). `Diff` wraps chars when `Wrap` is true and otherwise truncates with an ellipsis; `TextTable` treats `Gap == 0` as 2 and negative as 0; `LineNumber` height is always `Count`.
- `App.AddTicker` callbacks run on the run-loop goroutine and must not block; return value is an idempotent stop function. The loop only arms a timer for the next due tick and does not render unless a callback marks nodes dirty (`Spinner.Advance` does this). `App.ShowToast` defaults to 4s auto-dismiss, negative `Duration` is sticky, and toasts stay above layers (click hit-tests toast host first). Calling `ShowToast`/`AddTicker` from other goroutines should go through `App.Post`/`Post`.
- Clipboard paste replays runes with `Paste: true`: single-line `Input` maps newlines to spaces, `Textarea` preserves newlines. `CopySelection` and drag-copy show a short toast; when a real terminal lacks platform tools `RequestPaste` falls back to tcell `GetClipboard` (OSC52 query) whose response arrives as `EventClipboard`.
- Selection drags start when the left-button target is unconsumed or opts in via `Node.AllowSelection` (Input, Textarea, Dialog card sets it so descendants inherit). `Node.BlockSelection` is checked only on the exact target node and keeps scrollbar/empty scroll/list targets from starting a drag; do not move it to an ancestor or transcript selection inside ScrollBox/VirtualList breaks.
- Do not call `App.Quit` before `Run` without expecting `Ready` to stay closed; tests use timeouts.
- `App.RenderFrame()` is the synchronous single-frame path used by tests and `snapshot.Capture`; the run loop calls the same `render` internally.
- Snapshot style lines list only non-default spans and normalize wide-rune continuation cells, so golden text rows may have fewer Go runes than cell columns while still occupying the full width.
- The repo has milestone commits on main; no remote yet. Inspect `git status` before staging; stage only your own files.

## Definition of done

- New behavior has tests; app-level interaction changes are exercised through the demo or a simulation test.
- `gofmt -l .` empty, `go vet ./...` clean, `go test -race ./...` green.
- Demo still runs and the top journeys still work: session switch, transcript click, wheel, palette, send, multi-line composer, resize.
- `STATUS.md` updated with verification results and any new limitation.
- If a roadmap task is completed, move it to the done table in `STATUS.md` and mark it done in `ROADMAP.md`.
- Visual widget changes update `examples/storybook/testdata/*.golden` (`go test ./examples/storybook -update`) and include the regenerated goldens in the same commit.
