package opentui

import (
	"context"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/topcheer/go-opentui/core"
)

type selectionState struct {
	active    bool
	candidate bool // left-button press landed on selectable content
	anchor    core.CellPos
	focus     core.CellPos
}

func selectionStyleSet(s core.Style) bool {
	return !s.Bg.IsDefault() || !s.Fg.IsDefault() || s.Bold || s.Dim || s.Italic || s.Underline || s.Reverse
}

// SelectionActive reports whether a cell selection is currently highlighted.
func (a *App) SelectionActive() bool {
	return a.sel.active
}

// SelectionText returns the text currently covered by the selection, or "".
func (a *App) SelectionText() string {
	if a.buf == nil || !a.sel.active {
		return ""
	}
	return a.buf.ExtractSelection(a.sel.anchor, a.sel.focus)
}

// ClearSelection removes the active selection.
func (a *App) ClearSelection() {
	if !a.sel.active && !a.sel.candidate {
		return
	}
	a.sel.active = false
	a.sel.candidate = false
	a.RequestRender()
}

// CopySelection copies the active selection to the clipboard (OSC52 through
// tcell plus a platform tool fallback on real terminals). It returns true when
// there was text to copy.
func (a *App) CopySelection() bool {
	text := a.SelectionText()
	if text == "" {
		return false
	}
	a.setClipboard(text)
	return true
}

func (a *App) setClipboard(text string) {
	if a.screen != nil {
		a.screen.SetClipboard([]byte(text))
	}
	// Simulation screens (or custom screens passed in tests) are handled by the
	// screen itself; only touch the host clipboard for a real terminal.
	if a.opts.Screen == nil {
		writeSystemClipboard(text)
	}
}

type clipboardCommand struct {
	name string
	args []string
}

func writeSystemClipboard(text string) {
	var cmds []clipboardCommand
	switch runtime.GOOS {
	case "darwin":
		cmds = []clipboardCommand{{name: "pbcopy"}}
	case "windows":
		cmds = []clipboardCommand{{name: "clip"}}
	default:
		cmds = []clipboardCommand{
			{name: "wl-copy"},
			{name: "xclip", args: []string{"-selection", "clipboard"}},
			{name: "xsel", args: []string{"--clipboard", "--input"}},
		}
	}
	for _, c := range cmds {
		path, err := exec.LookPath(c.name)
		if err != nil {
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), 400*time.Millisecond)
		cmd := exec.CommandContext(ctx, path, c.args...)
		cmd.Stdin = strings.NewReader(text)
		err = cmd.Run()
		cancel()
		if err == nil {
			return
		}
	}
}

func (a *App) beginSelection(pos core.CellPos) {
	a.sel.active = false
	a.sel.candidate = false
	a.sel.anchor = pos
	a.sel.focus = pos
}

func (a *App) dragSelection(pos core.CellPos) {
	if a.sel.active {
		if pos == a.sel.focus {
			return
		}
		a.sel.focus = pos
		a.RequestRender()
		return
	}
	if pos == a.sel.anchor {
		return
	}
	a.sel.active = true
	a.sel.focus = pos
	a.RequestRender()
}

// finishSelection completes a mouse release. It returns true when a drag
// selection gesture was active, which suppresses click synthesis and, by
// default, copies the selected text.
func (a *App) finishSelection(copyOnRelease bool) bool {
	if !a.sel.active {
		return false
	}
	a.sel.candidate = false
	if copyOnRelease {
		if text := a.SelectionText(); text != "" {
			a.setClipboard(text)
		}
	}
	a.RequestRender()
	return true
}

func isSelectionNavKey(k core.Key) bool {
	switch k {
	case core.KeyLeft, core.KeyRight, core.KeyUp, core.KeyDown, core.KeyHome, core.KeyEnd:
		return true
	}
	return false
}

func (a *App) selectionAnchor() core.CellPos {
	if a.focus != nil {
		if x, y, ok := a.focus.Cursor(); ok {
			return core.CellPos{X: x, Y: y}
		}
		b := a.focus.Bounds
		if !b.Empty() {
			return core.CellPos{X: b.X + b.W/2, Y: b.Y + b.H/2}
		}
	}
	return core.CellPos{}
}

func (a *App) extendSelectionKey(k core.Key) {
	if a.buf == nil || a.buf.W <= 0 || a.buf.H <= 0 {
		return
	}
	if !a.sel.active {
		a.sel.anchor = a.selectionAnchor()
		a.sel.focus = a.sel.anchor
		a.sel.candidate = false
		a.sel.active = true
	}
	p := a.sel.focus
	switch k {
	case core.KeyLeft:
		p.X--
	case core.KeyRight:
		p.X++
	case core.KeyUp:
		p.Y--
	case core.KeyDown:
		p.Y++
	case core.KeyHome:
		p.X = 0
	case core.KeyEnd:
		p.X = a.buf.W - 1
	}
	p.X = max(0, min(a.buf.W-1, p.X))
	p.Y = max(0, min(a.buf.H-1, p.Y))
	a.sel.focus = p
	a.RequestRender()
}
