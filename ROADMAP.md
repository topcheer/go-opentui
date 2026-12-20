# Roadmap

This is the working plan for turning the MVP into the interaction layer for ggcode. `STATUS.md` records what is already done and verified; this file records what to do next, in order.

## Phase 0 — foundation (done)

- Retained renderable tree, flex layout subset, mouse/keyboard dispatch, focus, keymap, tcell backend, demo, tests.
- `VirtualList` and `Textarea` are done (Phase 1 start).
- Acceptance met: demo runs, unit + simulation tests pass, race detector clean, cross-platform builds pass.

## Phase 1 — library parity for the shell

### P1-1 Markdown and code blocks (done)

Goal: assistant messages and tool output stop being plain text.

Scope:

- `widgets.Markdown`: block parser for headings, paragraphs, bullet/ordered lists, blockquotes, fenced code blocks, horizontal rules.
- Inline spans: `**bold**`, `*italic*`, `` `code` ``, http(s) links (clickable via `Buffer.LinkAt` / node click).
- `widgets.CodeBlock`: language label, background, line handling; optional simple token coloring (keywords/strings/comments) without a full parser.
- Height measurement must be exposed to `VirtualList.HeightFor`; avoid measuring by building all nodes.
- Demo: render assistant message bodies with Markdown; keep user/system plain or lightly styled.

Acceptance:

- Markdown unit tests for block + inline parsing, CJK wrapping, code fences, links.
- Demo transcript uses Markdown for assistant messages; clicking a link dispatches a status action or opens a URL hook.
- `VirtualList` heights match rendered heights at multiple widths.
- `go test -race ./...`, `go vet ./...`, race, demo smoke.

Likely files: `widgets/markdown.go`, `widgets/codeblock.go`, `widgets/markdown_test.go`, `examples/chat/main.go`, `textutil/`.

Status: done. `widgets.Markdown`, `widgets.CodeBlock`, `widgets.MarkdownHeight`, shared rich-line layout and link click routing are implemented; demo assistant messages render Markdown and clicking a link updates the status bar.

### P1-2 Selection and clipboard (done)

Goal: drag-select transcript text and copy it, without breaking normal clicks.

Scope:

- Cell-level selection anchored in the buffer: start/end cells, visual highlight, extracted text (wide rune aware).
- Mouse drag selection: press + move + release; click handling must not fire while a selection gesture is active.
- Keyboard selection (Shift+arrows/Home/End) for the focused scroll/list/input where feasible.
- Copy on release or `Ctrl+Shift+C`; use tcell `SetClipboard` (OSC52) plus a local fallback.
- `Options.Mouse` should allow `cell-motion` vs `all-motion`; provide a way to bypass capture for native terminal selection.
- Tests for selection extraction, wide runes, reverse ranges, no accidental click after drag.

Acceptance:

- Drag over two lines copies exactly the expected text; clicking a message row still opens the detail dialog.
- Works with CJK and emoji widths.
- Documented shortcut in README and demo footer.

Likely files: `core/buffer.go`, `opentui/app.go`, `widgets/virtual_list.go`, `widgets/scrollbox.go`, tests.

Status: done. Cell-level selection lives in `core.Buffer` (`ExtractSelection`, `HighlightSelection`, wide-rune aware), mouse drag + keyboard Shift navigation + copy-on-release + `Ctrl+Shift+C` live in `opentui` (`selection.go`), clipboard uses tcell OSC52 plus platform fallback, and `Options.MouseMotion` / `App.SetMouseCapture` cover drag-only reports and native-selection bypass.

### P1-3 VirtualList incremental heights (done)

Goal: long session histories (thousands of rows) without O(n) work on every append or resize.

Scope:

- Maintain heights/prefix sums incrementally on append; only remeasure the new row when width is unchanged.
- Separate `SetCount` from `Invalidate`; add `ItemChanged(index)` for a single row.
- Height cache keyed by width; avoid rebuilding visible rows that did not move.
- Add a benchmark or test with 10k fixed/variable rows; assert only visible rows are built.
- Consider a small LRU/measure cache for offscreen variable-height rows.

Acceptance:

- Appending one item does not iterate all items (verify with a counter in a test).
- Scrolling 10k rows stays responsive in the demo/benchmark.
- Existing sticky-bottom, scrollbar, and `ScrollToIndex` tests still pass.

Likely files: `widgets/virtual_list.go`, `widgets/virtual_list_test.go`.

Status: done. `SetCount` append measures only new rows, width switches restore from a bounded per-width cache, `ItemChanged(index)` re-measures one row and updates prefix sums, `Refresh(index)` rebuilds one row node in place, `ScrollBy(delta)` pages the viewport, and `Invalidate()` keeps the bulk path. Tests assert measure counts; `BenchmarkVirtualListScroll10k` runs ~1us/scroll-op.

### P1-4 Textarea soft wrap and IME notes (done)

Goal: composer behaves like a normal multi-line editor for long lines.

Scope:

- Soft-wrap logical lines at the available width; map cursor index to visual line/column.
- Up/down move across visual lines, preserving the preferred column.
- Vertical scrolling based on visual lines; horizontal scroll only when wrapping is disabled.
- Keep `EnterSubmits` / `Ctrl+J` behavior; document terminal limitations for Shift+Enter.
- IME: ensure committed text and paste paths are correct; add a documented limitation if an in-app pre-edit cannot be supported.

Acceptance:

- Typing a long CJK line wraps, cursor stays visible, up/down move visually.
- Existing Textarea tests pass; add wrap/cursor tests.
- Demo composer wraps and still grows to `MaxLines`.

Likely files: `widgets/textarea.go`, `widgets/textarea_test.go`, `textutil/`.

Status: done. `Textarea` soft-wraps at the available cell width (prefers the last space, breaks CJK/wide runes safely), tracks cursor index to visual line/cell, moves up/down across visual lines preserving the preferred column, scrolls vertically by visual lines, and syncs its explicit height to wrapped lines while typing up to `MaxLines`. `NoWrap` keeps horizontal scrolling. Tests cover CJK wrap/cursor, typing growth, scroll visibility, space-preferred wrap, click mapping, and `NoWrap`; the chat demo composer wraps and grows live. IME committed text/paste works; inline pre-edit is documented as a limitation.

### P1-5 Router, panel stack, focus stack (done)

Goal: replace ggcode's exclusive panel fields and manual focus restoration.

Scope:

- A minimal route model (`home`, `session`, `panel`, `dialog`) at the application level, not hard-coded in the library; recommended package `route/`.
- `FocusStack` in `opentui`: push/pop focus when a dialog/panel opens/closes; Esc unwinds.
- Panel stack with z-order, backdrop semantics, and shared command IDs.
- Dialog uses the focus stack automatically; demo no longer stores/restores focus manually.
- Tests for nested dialogs, Esc unwind, focus restoration, key routing to the top layer.

Acceptance:

- Opening palette from a message dialog and closing it returns focus to the dialog, then to the composer.
- Key events never reach hidden layers.
- Demo can switch session/panel without ad-hoc focus bookkeeping.

Likely files: `opentui/app.go`, `widgets/dialog.go`, new `route/` package, demo.

Status: done. `opentui/layers.go` adds `FocusStack` plus a modal/PassThrough `Layer` stack (`PushLayer`, `PopLayer`, `CloseTopLayer`, `TopLayer`, `Layers`, `AddLayerObserver`) with z-order, outside-click dismissal for partial modals, top-layer key/Tab scoping, and automatic reconciliation when a dialog removes its own root. `Dialog` now participates by pushing its root with `Close: dlg.Close`; the demo no longer stores/restores focus manually and supports opening the palette over a message dialog. `route/route.go` adds a zero-value `route.Stack` (`Home`, `Session`, `Panel`, `Dialog`), and `opentui.Navigator` binds routes to view nodes/layers (`ViewBinding{Node, Focus, Modal, Close, ...}`), enforces base visibility/focus, and reconciles self-closing modal routes through the layer observer. Tests cover `FocusStack` push/pop/skip-hidden, nested dialogs + Esc unwind + focus restoration, hidden-layer key isolation (including global keymap while modal), Tab scoping, modal hit testing/backdrop dismissal, and Navigator base/modal/replace/unbind lifecycles.

### P1-6 Golden frames and storybook (done)

Goal: catch visual regressions while porting many panels.

Scope:

- A small snapshot helper using `tcell.SimulationScreen`: render a tree, serialize cells/styles, compare to golden files.
- Add `examples/storybook` with component fixtures (text, select, dialog, virtual list, textarea, markdown).
- CI-friendly update mode (`-update`).

Acceptance:

- At least 5 golden fixtures; failures show a readable diff.
- No flakiness in CI.

Status: done. `snapshot/` captures a tree via `App.RenderFrame` on a `tcell.SimulationScreen` (`Capture`), serializes text rows plus compact non-default style spans with wide-rune continuation handling (`Serialize`), compares `testdata/<name>.golden` (`Assert`), and reports a line-level LCS diff (`Diff`). `examples/storybook` provides nine fixtures — text, select, dialog, virtual list, textarea, markdown, diff, text_table, line_numbers — with nine golden files at 72x24; it also runs interactively (`go run ./examples/storybook`, `ctrl+n/p`, `1-9`, `tab`, `ctrl+q`). Regenerate goldens with `go test ./examples/storybook -update`.

### P1-7 Diff, code, table, line numbers (done)

Goal: parity widgets for tool output and file views.

- `Diff`: unified/side-by-side later; start with unified diff coloring and hunk headers.
- `TextTable`: simple column alignment with wrapping.
- `LineNumber` gutter for code blocks.
- All widgets must expose line counts/heights for virtualization.

Status: done. Added `widgets.Diff` (unified diff text: metadata/file headers bold, hunk headers accent bold, additions green, deletions red, optional char wrapping or ellipsis truncation, `HeightFor`), `widgets.TextTable` (headers, per-column align, wrapping cells, natural-width-preserving column shrink, `HeightFor` matching draw), and `widgets.LineNumber` (standalone right-aligned gutter with `Start`/`Count`/`Current`/`Separator`, `HeightFor` = count). Tests cover coloring/wrapping/truncation, alignment/wrapping/CJK-width height parity, SetRows cache invalidation, and gutter rendering/highlighting. Storybook gained `diff`, `text_table`, and `line_numbers` fixtures (9 goldens total).

### P1-8 Clipboard, toast, spinner, notifications (done)

- Toast/notification overlay with auto-dismiss and click-to-dismiss.
- Spinner/animation loop hook in `App` (dirty/ticker) without rendering every frame unconditionally.
- Clipboard helpers around tcell + OSC52; copy/paste status feedback.

Status: done. Added `widgets.Toast` (bordered, wrapping, click-to-dismiss, idempotent `Dismiss`), `opentui.App.ShowToast/DismissToast/ClearToasts/ToastCount` (top-right stacked overlay above layers, click hit-test priority, auto-dismiss via ticker, sticky with negative Duration), `widgets.Spinner` (passive frame advance + `HeightFor`), and `App.AddTicker(interval, fn)` with a timer-armed run loop that only renders when callbacks mark nodes dirty. Clipboard moved to `opentui/clipboard.go` with `App.CopyText` (tcell OSC52 + platform fallback + status toast), `App.PasteText` (replays runes as paste events; Input maps newlines to spaces, Textarea preserves them), `App.RequestPaste` (platform read first, tcell OSC52 query fallback), clipboard-event handling, and `Ctrl+V` paste shortcut. Tests cover overlays/click/stacking/auto-dismiss, ticker stop/spinner advance, and copy/paste feedback including the simulation clipboard path.

### P1-9 Rich text, table cell styles, JSON highlighting (done)

- Styled spans on one line for transcript rows (muted label + coloured value, links).
- Per-cell table styles for status colouring in list renders.
- JSON syntax family and an offset line-number gutter for file-read rows.

Status: done. Added `widgets.RichText` (`Span{Text, Style, Link}` runs laid out with the shared `richLine` wrapper, `\n` paragraph breaks, word/char wrap or ellipsis truncation, `HeightFor(width)` matching draw, `LinkAt`), `widgets.TextTable.CellStyles`/`SetCellStyles` (row/column styles applied over `Style`, zero value falls back, layout unchanged), and `CodeBlock` additions (`LineNumberStart`, `json` language family with object keys in keyword style). Tests cover span styling across wrapping/CJK widths, height parity, truncation, cache invalidation and link hit-testing; cell style fallback/apply/cache; JSON key/number/URL-in-string handling and gutter start. Storybook gained a `rich_text` fixture (10 goldens).

### P1-10 Anchored floating dropdown (done)

- One generic dropdown for every "trigger opens a list" surface (sidebar history, status-bar pickers, row menus) instead of per-surface inline lists or centered dialogs.
- Anchored to the trigger, keyboard/mouse parity with `Select`, modal layer semantics shared with `Dialog`.

Status: done. Added `widgets.Dropdown` (`DropdownOptions{Items, Width, MinWidth, MaxVisible, Align, SelectedIndex, styles, OnSelect, OnClose}`): a transparent layer root that catches outside clicks plus an absolutely positioned bordered panel hosting a `Select`; `Open(anchor, screenW, screenH)` positions it from the anchor's bounds (below, flip above, shrink rows, clamp), `Root.OnLayoutFunc` re-places the panel on every layout pass so it tracks resizes, `Close` is idempotent and runs `OnClose` once; Esc/Tab close through `rootKey`. `opentui.App.ShowDropdown(d, anchor)` opens and pushes it with `LayerOptions{Focus: Select.Node, Close: d.Close}`. `Select.VisibleRows()` exposes the window size. Tests: placement below/flip/shrink/clamp/right-align, re-anchor on resize, pick/outside/Esc/Tab close with focus restoration through the app layer stack. Storybook gained a `dropdown` fixture (11 goldens).

## Phase 2 — ggcode `internal/tui2` shell spike

### P2-1 Flag and shell

Preconditions: publish go-opentui (git remote + version tag) and add it to ggcode via `require github.com/topcheer/go-opentui <tag>`; do not commit a local `replace`. Implement on a ggcode worktree/branch (not the shared main tree).

- Spike handoff (2026-12-14): worktree `/Volumes/new/ggai/ggcode/.ggcode/worktrees/opentui-tui2-shell` on branch `feat/opentui-tui2-shell` at base `10e5ca7a8` (local replace remains uncommitted). Commits `5f61488aa` and `c091b6c54` implement the shell (header/status, session sidebar, VirtualList transcript with Markdown/tool/reasoning rows, Textarea composer, command palette with filtering + session switching, approval modal, context/usage Meter, `AgentBackend` + session persistence) and wire it into `cmd/ggcode` behind `--tui=opentui`; `go test -tags goolm ./internal/tui2`, `-race`, and `./cmd/ggcode` pass; Linux/Windows CGO-free cross-builds pass. `go.mod` has an **uncommitted, spike-only** `replace github.com/topcheer/go-opentui => /Volumes/new/ggai/go-opentui` (plus `go.sum` changes). Never commit the `replace`; rewrite it as a published `require` once a remote/tag exists.

- Add `--tui=opentui` (or config) to ggcode; default remains Bubble Tea.
- New package `internal/tui2`; do not rewrite the agent/session/event layer.
- Bridge stream/session events through `app.Post`; reuse existing command IDs and settings.
- Build the shell: header/status, session sidebar, transcript (`VirtualList` + Markdown), composer (`Textarea`), command palette, approval/permission dialog, context/usage bars.
- Acceptance: top journeys work with mouse and keyboard; no goroutine races; Bubble Tea fallback still builds/runs.

### P2-2 Interaction parity tests

- Scripted sessions: send a message, receive streamed chunks, open palette, switch sessions, approve a tool, resize.
- Compare key actions vs mouse actions (same command IDs).
- Verify long transcript performance (1000+ messages) and memory.

### P2-3 Packaging and CI

- Ensure cross-platform builds, static binary, no CGO.
- Add integration tests to ggcode CI behind a flag; keep runtime overhead low.

## Phase 3 — panel migration

Port panels in usage order, each with a golden frame and an interaction script:

1. model/provider + endpoint picker
2. sessions/history/resume
3. MCP and skills
4. usage/stats/context
5. approval/permission and ask-user flows
6. hooks, instructions, memory
7. IM connectors (Telegram, QQ, Discord, Slack, Feishu, WeChat, …)
8. debug/inspector/stream panels
9. terminal panes / diff viewer / file browser

Each panel: replace exclusive struct fields with route/panel entries, reuse shared command actions, add mouse targets for list rows and buttons, add tests.

## Phase 4 — default switch

- Make opentui the default after shell + top panels reach parity.
- Keep Bubble Tea fallback for one release; collect crash/regression reports.
- Remove the old TUI only after all panels are ported and parity tests pass.

## Non-goals for v1

- Full Yoga parity (wrap, aspect ratio, baseline, nested percentage edge cases).
- Video/audio/3D and SSH serving (OpenTUI has these; we do not need them for ggcode).
- Plugin runtime/JS bindings.
- A public stable API before the shell port stabilizes.

## How to pick up a task

1. Read `AGENTS.md`, `STATUS.md`, and the task above.
2. Write a failing test first (widget unit test or simulation test).
3. Implement; keep the demo working.
4. Run `gofmt -l .`, `go vet ./...`, `go test -race ./...`, cross-build if platform-sensitive.
5. Update `STATUS.md` (done table + gaps) and mark the task done here.
6. For ggcode-facing work, do not modify the ggcode repo until P2-1 is explicitly started.

## Definition of done (per task)

- Behavior covered by tests; no race detector failures.
- Demo updated if user-visible.
- Docs updated (`STATUS.md`, this file, README if public API changed).
- No regression in the top journeys: palette, session switch, transcript click, wheel, send, multiline composer, resize, quit.
- No new CGO dependency.
