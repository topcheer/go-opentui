# Status

Snapshot: 2026-12-21
Repository: `/Volumes/new/ggai/go-opentui`
Module: `github.com/topcheer/go-opentui`
Go directive: `1.24.0` (toolchain used: Go 1.27.4)
Backend: `github.com/gdamore/tcell/v2 v2.13.10`
Git: initialized; milestone commits on `main` (no remote yet).

## TL;DR

- Feasibility is validated: a retained renderable tree on tcell reproduces the opencode/OpenTUI interaction model (per-node hit testing, hover, clicks, wheel, dialogs, shared keyboard/mouse commands).
- The library MVP and an interactive demo exist and pass the test suite.
- Phase 1 is complete: `VirtualList`, `Textarea`, `Markdown` + `CodeBlock`, `Diff`/`TextTable`/`LineNumber`, `Meter`, cell-level selection/copy, focus/panel/route stacks, `opentui.Navigator` route/view binding, golden snapshots, and clipboard/toast/spinner helpers are implemented and wired into the demo.
- Next blockers for ggcode parity: IME composition polish and the Phase 2 shell spike. P2-1 requires publishing go-opentui with a git remote/tag so ggcode can import it via `require` (never commit a local `replace`); work must happen on a ggcode worktree/branch. See `ROADMAP.md`.

## Verification (current tree)

Commands and observed results:

```text
gofmt -l .                          -> empty
go vet ./...                        -> pass
go test ./...                       -> pass (core, layout, keymap, opentui, textutil, widgets)
go test -race ./...                 -> pass
go build ./...                      -> pass
CGO_ENABLED=0 cross-build           -> pass for linux/windows/darwin on amd64+arm64
```

Interactive smoke test (tmux, 100x30 and 70x22):

- session switch works
- command palette opens, filters, activates
- message detail dialog opens and closes with Esc/backdrop
- `Ctrl+J` inserts a newline and the composer grows
- `Enter` sends and the virtual list appends + sticks to bottom
- terminal resize re-flows the layout
- a long CJK composer line soft-wraps, grows up to `MaxLines`, and reflows on resize
- opening the palette over a message dialog and pressing Esc returns focus to the dialog, then to the composer
- quit is clean, no panic

Run it:

```bash
cd /Volumes/new/ggai/go-opentui
go run ./examples/chat
```

Keys in the demo: `Ctrl+P` palette, `Ctrl+N` new session, `Ctrl+L` clear, `Ctrl+Q`/`Ctrl+C` quit, `Tab` focus, `Enter` send, `Ctrl+J` newline. Mouse: click/hover/wheel/drag scrollbar. `-mouse=false` disables capture for native text selection.

## Implemented

### Core (`core/`)

- `Node`: retained tree, parent/child, visibility, z-order, clipping, focusable flag, `SkipLayout`, event/key/draw/measure/cursor hooks, dirty propagation.
- `DrawContext`: clip + inherited background; `Fill` updates the background context so children and default-background text keep the card color.
- `Buffer`: cell grid, wide rune + continuation cells, clipping, text draw, hyperlink metadata, line snapshots.
- Geometry/insets/colors/styles, layout style dimensions/enums, key events, mouse events, dirty invalidation.

### Layout (`layout/`)

- Flex subset: row/column, justify start/end/center/space-between/around/evenly, align auto/start/end/center/stretch, gap, padding, margin, width/height auto/points/percent, min/max, flex grow/shrink/basis, absolute positioning.
- `Compute(root,w,h)` and `Place(node,rect)`.
- `SkipLayout` children are excluded from flow and absolute placement; widgets such as `VirtualList` position them manually.

### Runtime (`opentui/`)

- tcell init, alt screen, resize, paste, focus, mouse motion, truecolor, hyperlinks.
- Dirty-driven render loop; initial render; `App.Ready()` for tests.
- Rendering: layout → draw buffer → blit → cursor → `tcell.Show()`.
- Mouse state machine: down/up/click, double-click count, hover enter/leave along old/new paths, wheel, drag button state, scrollbar drag support via widgets.
- Focus/Tab traversal, cursor placement, overlay layer, per-application keymap.
- Focus stack and panel/layer stack (`opentui/layers.go`): `FocusStack.Push/Pop`, `PushLayer/PopLayer/CloseTopLayer/TopLayer/Layers`, modal vs `PassThrough` hit testing, z-order (newest layer draws and hits first), Esc unwinds the top layer, and detached dialog roots reconcile automatically with focus restoration. Key and Tab routing are scoped to the active top layer; global keymap commands still fire while a modal is open. `App.AddLayerObserver(fn)` reports layer removals (including self-detached dialogs) before the layer's `OnClose`. `route.Stack` provides a small app-level navigation stack.
- Route/view binding (`opentui/navigator.go`): `NewNavigator(app)` binds `route.Route` keys to `opentui.ViewBinding{Node, Focus, Modal, PassThrough, Close, OnShow, OnHide, OnClose}`. Non-modal routes show only the top base node and manage focus; modal routes push layers and reconcile self-closing dialogs through the layer observer. `Push`, `Replace`, `Pop`, `Top`, `All`, `Len`, `Bind`, and `Unbind` are covered by tests; the chat demo now uses `Navigator` instead of manual view visibility/focus/route bookkeeping.
- `App.Post` for UI-thread mutations; `RequestRender` coalescing.
- `App.LinkAt(x, y)` returns hyperlink metadata from the last rendered cell buffer.
- Cell-level selection state in `App`: drag-select with left button, reverse/selection highlight applied after root+overlay draw, copy on release, `Ctrl+Shift+C` copy, Shift+arrows/Home/End keyboard extension from the focused cursor, `App.SelectionActive/SelectionText/ClearSelection/CopySelection`. Drag selection suppresses click synthesis (including <=2-cell drags) while normal clicks still work. Drags also select over `Input`, `Textarea`, and `Dialog` content via `Node.AllowSelection`; scrollbar/empty list targets set `Node.BlockSelection` so scrollbar drags never select.
- Clipboard: tcell `SetClipboard`/`GetClipboard` (OSC52) plus platform tool fallback (`pbcopy`/`pbpaste`, `clip`/`powershell`, `wl-copy`/`wl-paste`, `xclip`, `xsel`) on a real screen. `App.CopyText`, `App.CopySelection`, `App.PasteText`, and `App.RequestPaste` cover copy/paste; pasted runes use the paste key path (Input turns newlines into spaces, Textarea preserves them) and clipboard events are handled by the run loop. `Ctrl+Shift+C` copies the selection and `Ctrl+V` requests a paste, with a short "Copied/Pasted N chars" toast.
- Toasts and animation: `App.ShowToast` stacks bordered `widgets.Toast` cards top-right above layers/dialogs (click to dismiss; `DismissToast/ClearToasts/ToastCount`), auto-dismissing via `App.AddTicker` (default 4s, negative `Duration` sticky). `App.AddTicker(interval, fn)` runs callbacks on the run loop with a timer armed only for the next due tick; callbacks render only by marking nodes dirty. `widgets.Spinner` advances frames and pairs with `AddTicker` (see `DefaultSpinnerInterval`).
- `Options.MouseMotion` (`MouseMotionAll` default, `MouseMotionCell` for drag-only reports) and `App.SetMouseCapture(bool)` runtime toggle for native terminal selection.
- Terminal title: `Options.Title` sets the initial title before the screen starts, and `App.SetTitle(string)` updates it immediately while running (for model/session context changes).
- Native images (`widgets.Image`, `App.flushImages`, `imageproto`): after `screen.Show()` the recorded `ImageDraw`s are flushed through Kitty / iTerm2 OSC 1337 / Sixel (`Plan` from `DetectRuntime` or `SetImagePlan`; tmux passthrough wraps each sequence). A frame that only moved an image (every scrolled line) no longer pays for its bytes: the frame signature compares each payload's identity instead of hashing it, header sizes are read once per payload, Sixel payloads are cached per content and size (32 entries), and on terminals with the full Kitty protocol (`Plan.KittyPlace`: kitty, Ghostty, WezTerm, also through tmux) an image is transmitted once under its id and then re-placed with `a=p`; images that left the frame are deleted with `d=i`. Partial Kitty implementations (Warp gets a plan without `KittyPlace`) keep the previous contract: `d=A` plus `a=T` on every changed frame. iTerm2 no longer sleeps 20 ms per image per frame (iTerm2 3.7 renders 30 back-to-back images without it); `OPENTUI_ITERM2_SETTLE_MS=<ms>` restores a pause before the first image of a flush for a terminal build that drops images. `ProbeTmux` also reads the window-scope `allow-passthrough` value, which tmux 3.8 does not print for `-pv`. Tests: `TestAppFlushKittyReplacesInsteadOfResending`, `TestAppFlushKittyForgetsImagesThatLeft`, `TestAppFlushPartialKittyRetransmitsAndDeletesAll`, `TestAppFlushSixelCachesPayload`, `TestAppFlushITerm2SettlesOncePerFlush`, `TestImageDrawSignatureTracksPayloadIdentity`, `TestKittyPlaceOnlyForFullKittyTerminals`. Verified in real kitty 0.51 (transmit once, `a=p` moves the placement, `d=i` removes the images that left) and iTerm2 3.7.11 (30 back-to-back images, no settle).

### Widgets (`widgets/`)

- `Text`: wrap none/word/char, CJK/emoji widths, truncation, alignment, links.
- `RichText`: styled `Span`s flowing on one line (muted label + coloured value, links), `\n` paragraph breaks, word/char wrapping or ellipsis truncation, `SetSpans/SetStyle/SetWrap/SetTruncate/Invalidate`, `HeightFor(width)` matching draw and `LinkAt` hit-testing — the primitive for transcript rows that mix colours on one line.
- `Box`: background and rounded border.
- `Button`: label, hover style, click.
- `Card`: hover/click container.
- `ScrollBox`: wheel, draggable scrollbar, sticky bottom, translated content, clipping.
- `Input`: single-line editor, cursor, horizontal scroll, paste, Ctrl+A/E/U/K/W, submit/cancel.
- `Select`: keyboard + mouse, hover selects, disabled items, descriptions; `MaxVisible` windows rows around the selection (keyboard and mouse wheel move it) so long command lists fit inside dialogs.
- `Dialog`: full-screen backdrop, centered card, close button, Esc/backdrop close, footer/header/body; `ScrollBody: true` wraps `Body` in a `ScrollBox` with scrollbar so tall content scrolls instead of clipping.
- `Dropdown`: a true floating list anchored to a node: bordered `Select` panel opened below the anchor, flipped above when the screen bottom is close, shrunk to the rows that fit when neither side has room, clamped horizontally (`Align` left/right, explicit or anchor width, `MinWidth`), re-anchored on every layout pass so it follows resizes; pushed as a modal layer through `App.ShowDropdown(d, anchor)` (list focused, Esc/Tab/outside click close, pick closes then `OnSelect`, `OnClose` once).
- `VirtualList`: variable-height items, only visible rows built, sticky bottom, wheel, draggable scrollbar, `ScrollToIndex`, `Reload` for content replacement, incremental append measurement, per-width height caches (bounded), `ItemChanged(index)` single-row re-measure, `Refresh(index)` to rebuild one streaming/expanded row without resetting scroll offset, and `ScrollBy(delta)` for keyboard paging.
- `Textarea`: multi-line editor, min/max visible lines, soft wrap (space-preferred + CJK char breaks) with visual-line up/down navigation and vertical scrolling, `NoWrap` horizontal scroll mode, dynamic height sync while typing, click mapping, Enter policy (`EnterSubmits`), `Ctrl+J` newline, submit/cancel.
- `Markdown`: block parser (headings, paragraphs, bullet/ordered lists, blockquotes, fenced code blocks, horizontal rules), inline spans (`**bold**`, `*italic*`, `` `code` ``, links, autolinks, bare URLs, escapes), CJK word/char wrapping, `HeightFor(width)` / `MarkdownHeight` for virtualization, clickable links through `OnLink` + buffer link metadata.
- `CodeBlock`: language label, background fill, optional line numbers (`LineNumberStart` for an offset gutter), tabs expansion, char wrapping or truncation, simple keyword/string/comment/number token coloring (plus a `json` family: object keys in keyword style, `true/false/null` keywords), `HeightFor(width)`.
- `Diff`: unified-diff viewer with file/meta/hunk/add/del/context styling, optional char wrapping or ellipsis truncation, padding, `SetText`, `Invalidate`, and `HeightFor(width)` for virtualization.
- `TextTable`: aligned columns with headers, per-column alignment, word/CJK wrapping, widest-column shrinking, optional per-cell styles (`CellStyles` / `SetCellStyles`, zero value falls back to `Style`, layout unaffected), `SetHeaders/SetRows/Invalidate`, and `HeightFor(width)` matching draw.
- `LineNumber`: standalone right-aligned gutter (`Start`, `Count`, `Current` highlight, custom `Separator`) with `HeightFor(width)` returning the line count.
- `Spinner`: one-line frame + optional label, braille frames by default, wrapping `SetFrame`, `Advance`, `HeightFor(width)` = 1; passive (drive it with `App.AddTicker`).
- `Meter`: one-line progress/usage bar (`Value` clamped 0..1, `Label`, `Text`/`ShowPercent`, custom fill/empty runes, fill/track styles), CJK/truncation aware, `HeightFor(width)` = 1, `SetValue/SetLabel/SetText` in-place updates.
- `Toast`: bordered notification card with wrapped text, width capped by `MaxWidth`, whole-card click-to-dismiss, idempotent `Dismiss`; App places/stacks/auto-dismisses it.

- Demo (`examples/chat/`) renders assistant messages with `Markdown` and a shared `markdownOptions` theme; `messageHeight` uses `MarkdownHeight` so virtual rows match rendered heights. Clicking a link sets the status bar.

### Demo (`examples/chat/`)

- Header with clickable tabs, session sidebar, virtualized transcript with clickable messages, message detail dialog, command palette, multi-line composer, status bar with clickable command hints, resize handling.
- The transcript now uses `VirtualList`; `messageHeight` mirrors the card's text wrapping so only visible rows are built.
- The composer now uses `Textarea` and grows up to 5 lines.

### Snapshot and storybook (`snapshot/`, `examples/storybook/`)

- `snapshot.Capture` renders a tree on a `tcell.SimulationScreen` (via `App.RenderFrame`) and returns a deterministic golden format: a size header, text rows with row prefixes, and compact non-default style spans (`fg`/`bg`/attributes) that skip wide-rune continuation cells. `snapshot.Assert` compares against `testdata/<name>.golden` and supports `-update`; `snapshot.Diff` prints a readable line diff.
- `examples/storybook` is an interactive fixture browser (`ctrl+n/ctrl+p` next/prev, `1-9` jump, `tab` focus, `ctrl+q` quit) with nine fixtures: text, select, dialog, virtual list, textarea (soft-wrap CJK), markdown, diff, text table, and line numbers. `go test ./examples/storybook -update` regenerates `examples/storybook/testdata/*.golden`.

### Tests

- `core`: hit testing/z-order, bubbling, dirty propagation, hidden-node key isolation, buffer wide runes/clipping/links/resize, selection extraction (reverse ranges, trailing trim, CJK/emoji) and highlight toggling.
- `layout`: row/column, grow, justify/align, percent/min/max, absolute, margin, space-between.
- `textutil`: widths, word/char wrapping, truncation.
- `keymap`: binding/dispatch and key string normalization.
- `widgets`: input editing, select hover/click/disabled/MaxVisible window+wheel, scrollbox offsets/sticky/clamp, virtual list visible ranges/sticky/reload/incremental append/width cache/ItemChanged/10k scroll bounds, textarea editing/submit/vertical movement/height clamp/soft wrap CJK/word wrap/click mapping/NoWrap horizontal scroll, markdown block/inline parsing/CJK wrapping/links/height parity, codeblock label/numbers/wrapping/highlight/truncate, diff coloring/wrap/truncate/height, texttable alignment/wrapping/CJK/height parity/cache invalidation, linenumber gutter/defaults/highlight, spinner frames/advance/narrow truncation/height, toast wrapping/width/click dismiss/idempotence.
- `opentui`: mouse run loop, focus/layers, Navigator route/view binding (base visibility/focus/callbacks, modal layers, external dialog detach reconciliation, replace, unbind), selection and clipboard feedback (including drag selection over Input/Textarea/Dialog content and scrollbar opt-out), toast overlay click/stacking/auto-dismiss, ticker/spinner start-stop, clipboard simulation event path, render-frame snapshots.
- `opentui`: render text, mouse click+hover, drag selection copy + click suppression, scrollbar drag non-selection, keyboard selection + Ctrl+Shift+C, mouse motion flags, key routing/focus/keymap, markdown link click through the app with buffer link metadata, focus stack push/pop, nested dialogs/Esc unwind/focus restoration, hidden-layer key isolation, modal layer hit testing/backdrop dismiss, full run loop with a simulation screen.
- `route`: stack push/pop/replace/top/len/all-copy/clear.
- `snapshot`: serialization of styles/wide runes, tree capture, line diff.
- `examples/storybook`: nine golden fixtures compared against `testdata/*.golden` (no flakiness across runs).

## Known gaps

### Priority 1 — blocks ggcode shell parity

1. **Advanced diff/table features are still missing.** `Diff` renders unified diff text (no side-by-side or diff computation), `TextTable` is plain text (no borders/spans), and `LineNumber` is a fixed-count gutter.
2. **Text selection is cell-level and not yet wired into every widget.** Drag selection works on transcript/content nodes, `Input`, `Textarea`, and `Dialog` content; scrollbar and empty scroll/list targets block drags, and other widgets that consume `MouseDown` without opting in (`Node.AllowSelection`) do not start a selection yet. `Node.BlockSelection` opts a target node out. Keyboard selection extends from the focused cursor/cell. Workaround for arbitrary text: `-mouse=false` (or `SetMouseCapture(false)`) for native terminal selection.
3. **VirtualList still measures every row on width change.** Append is now incremental and past widths are cached (bounded to a few layouts), so scrolling and growing a long session avoid O(n) work; switching to a never-seen width still measures all rows once. `ItemChanged(index)` re-measures one row and updates prefix sums in O(n - index); `Refresh(index)` also drops the cached row node so streaming/expanded rows rebuild cleanly without moving the scroll offset; bulk changes should use `Invalidate()`.
4. **No IME composition UI.** Committed text and paste work (including soft-wrapped CJK input), but an inline pre-edit/composition view is not implemented.
5. **Layout is whole-tree on dirty frames.** `App` skips layout when the tree is clean and the size is unchanged, but any dirty node still recomputes the whole tree; there is no dirty-subtree cache or viewport culling above VirtualList.
6. **Dialog content can clip unless opted in.** Cards are clamped to the screen (`MaxWidth/MaxHeight = 100%`); `DialogOptions.ScrollBody` wraps the body in a scrolling `ScrollBox` (wheel + scrollbar), but non-scrolling bodies still cut tall content.
7. **Media is images only.** Kitty graphics, iTerm2 inline images and Sixel are implemented (`widgets.Image`, see Runtime); video, audio, frame buffer, and 3D are not. iTerm2 keeps an image's pixels until a later frame draws over them, so a moved image can leave a one-frame ghost when the cell grid did not change (the app's `stickyImageScreen` in ggcode covers its transcript).
8. **No stable API/version tag or git remote.** Everything is pre-1.0 and may move; publish the module (`git remote` + `v0.x.y` tag) before ggcode can add a clean `require` dependency for Phase 2.

### Priority 2 — paper cuts / follow-ups

- `VirtualList` rows are built only for the visible window; `SetCount` append is incremental, `ItemChanged(index)` updates one row, `Refresh(index)` rebuilds one row node in place (streaming/expanded rows), `ScrollBy(delta)` pages the viewport and re-arms sticky-bottom auto-follow at the end, `Invalidate()` or `Reload(n)` drops all caches. Width switches restore from a small per-width cache (max 4 widths).
- The demo's `messageHeight` duplicates the text-wrap calculation used by `Text`; these must stay in sync or rows clip/gap.
- `Select` supports `MaxVisible` row windowing, so long lists fit inside dialogs; the demo palette sets it to 8.
- Selection coordinates are screen cells; scrolling the underlying content does not move an existing selection. A new press clears it.
- `Textarea.SetValue` does not call `OnChange`.
- `App` supports `MouseMotionAll` / `MouseMotionCell` and runtime `SetMouseCapture(bool)`.
- Keymap bindings for `tab` / `shift+tab` run before focus traversal, so apps can assign those keys without losing Tab focus cycling when unbound.
- Alt-modified keymap bindings are dispatched before the focused widget, letting `alt+up`, `alt+e`, etc. act as global shortcuts even when a Textarea is focused; unbound alt chords still reach the widget.
- `App.Size()` and `App.OnResize(func(w,h int))` expose terminal dimensions and a pre-render resize hook for responsive layouts.
- `Button` widgets are focusable (`Tab`/`Shift+Tab`), show their hover style when focused, and activate on Enter or Space for keyboard-only dialogs.
- `ScrollBox.ScrollBy(delta)` scrolls programmatically with clamping and sticky-bottom re-arm, useful for keyboard scrolling in long dialogs.
- A focused widget can claim `Tab` (for example inline completion) by returning true from its key handler; otherwise Tab still falls back to focus traversal.
- `Input` and `Textarea` support Ctrl/Alt+Backspace (delete previous word) and Ctrl/Alt+Delete (delete next word) in addition to Ctrl+A/E/U/K/W.
- Double-click is exposed as `ClickCount == 2`, not a separate `MouseDoubleClick` action.
- Programmatic `App.Focus` can still point at a hidden or inactive-layer node; key and Tab routing ignore it, and `PushLayer` saves/restores focus through `FocusStack`.
- Background inheritance depends on drawing through `DrawContext.Fill`/`.Text`; direct buffer writes bypass it.
- Golden snapshots cover nine component fixtures at a single 72x24 size; there is no multi-size/theme matrix or semantic diff beyond line-level text/style comparison.
- `Dialog.Close` is idempotent; `DialogOptions.OnClose` runs after removal for application cleanup, while focus restoration is handled by the layer's saved `FocusStack` entry on the next event/render.

### Phase 2 handoff

- P2-1 spike worktree: `/Volumes/new/ggai/ggcode/.ggcode/worktrees/opentui-tui2-shell` on branch `feat/opentui-tui2-shell`, based on `10e5ca7a8` (local replace remains uncommitted). The shell in `internal/tui2/` is wired into `cmd/ggcode` behind `--tui=opentui`: streaming transcript with friendly tool labels/structured results and queued follow-up prompts, command palette, scrollable responsive session sidebar (+ New session row, rename/delete/switch, Alt+Up/Down cycling), interactive ask_user questionnaire, permission approval modal with friendly tool summaries and diff/content previews for edit/write tools, Shift+Tab permission-mode cycling, Alt+M model picker with live config/provider reload + per-session provider restore, Ctrl+G reasoning effort, Ctrl+F transcript search (friendly labels, highlight/jump), Ctrl+R prompt history, inline slash-command completion bar (Tab/arrows/Esc), local slash commands (/help /info /model /mode /effort /rename /title /delete /find /history /copy /export /edit /retry /expand /sidebar /new /clear /quit), Help & Session info dialogs with keyboard scrolling, transcript Markdown export, session pin/unpin, /compact context summarization, approval diff previews for multi-edit/apply_patch, robust tool-call rendering (chunk/Done/result), live subagent/teammate stream entries with /agents panel, searchable MCP/IM/skills/tools/files/sessions/instructions/diff panels, Ctrl+C panel-close/double-confirm semantics, prompt-history Up/Down, checkpoint undo/revert/redo, debug log, task-board/todo panel with task tools, cron scheduler panel/tools, plan-mode tools, plugins/hooks panels, agent-aware export/search/info, and clickable mouse footer actions across searchable panels. Durable goal graph: full replacement-grade opentui master TUI. Latest commit: `ff6fd4fe3`.
- Verification: `go test -race -tags goolm ./internal/tui2`, `go test -tags goolm ./internal/tui2`, full `go test -tags goolm ./cmd/ggcode`, `go vet`, and `go test -race ./...` for go-opentui all pass; 1000-message benchmarks: ~22ms build, ~0.45ms streaming refresh. `go.mod` still has an **uncommitted, spike-only** `replace github.com/topcheer/go-opentui => /Volumes/new/ggai/go-opentui` (plus `go.sum` changes). Never commit that `replace`; replace it with a published module `require` once a remote/tag exists.

## Repository state / handoff notes

- `git init` was run and the MVP baseline is committed (`ea52218 chore: import go-opentui MVP baseline`). There is no remote yet; the module path `github.com/topcheer/go-opentui` is still an assumption to confirm before publishing.
- The repo was created beside `ggcode`: `/Volumes/new/ggai/go-opentui`. The shared ggcode main tree remains untouched; the isolated P2-1 spike worktree is recorded under Phase 2 handoff above.
- tcell is the only third-party runtime dependency (plus `rivo/uniseg` for widths). Keep it CGO-free.

## Immediate next actions

1. Publish go-opentui once a git remote is configured (`git push` + `v0.x.y` tag), then replace the spike worktree's uncommitted local `replace` with `require github.com/topcheer/go-opentui <tag>` and wire the started `internal/tui2` shell into `cmd/ggcode`.

Detailed task scopes, acceptance criteria and ordering are in `ROADMAP.md`.
