package opentui

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/topcheer/go-opentui/core"
)

// CopyText writes text to the clipboard (tcell SetClipboard/OSC52 plus a
// platform tool fallback on real terminals) and shows a short status toast. It
// returns false for empty text.
func (a *App) CopyText(text string) bool {
	if text == "" {
		return false
	}
	a.setClipboard(text)
	a.clipboardFeedback("Copied", text)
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

func (a *App) copyFeedback(text string) {
	a.clipboardFeedback("Copied", text)
}

func (a *App) clipboardFeedback(verb, text string) {
	n := utf8.RuneCountInString(text)
	noun := "chars"
	if n == 1 {
		noun = "char"
	}
	a.ShowToast(ToastOptions{
		Message:  fmt.Sprintf("%s %d %s", verb, n, noun),
		Duration: 2 * time.Second,
	})
}

// RequestPaste asks the clipboard for text. On a real terminal platform tools
// are tried first; otherwise tcell GetClipboard (OSC52 query) is used and the
// response arrives as a clipboard event. Clipboard text is inserted into the
// focused widget by PasteText.
func (a *App) RequestPaste() {
	if a.opts.Screen == nil {
		if text, ok := readSystemClipboard(); ok {
			a.PasteText(text)
			return
		}
	}
	if a.screen != nil {
		a.screen.GetClipboard()
	}
}

// PasteText inserts text into the focused widget by replaying it as paste key
// events (newlines become newlines in Textarea and spaces in single-line
// Input), shows a status toast, and returns true when the focus consumed text.
func (a *App) PasteText(text string) bool {
	if text == "" || a.focus == nil {
		return false
	}
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	handled := false
	for _, r := range text {
		ev := core.KeyEvent{Key: core.KeyRune, Rune: r, Paste: true}
		if a.focus.HandleKey(&ev) {
			handled = true
		}
	}
	if !handled {
		return false
	}
	a.clipboardFeedback("Pasted", text)
	a.RequestRender()
	return true
}

func (a *App) pasteText(text string) bool {
	return a.PasteText(text)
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

func readSystemClipboard() (string, bool) {
	var cmds []clipboardCommand
	switch runtime.GOOS {
	case "darwin":
		cmds = []clipboardCommand{{name: "pbpaste"}}
	case "windows":
		cmds = []clipboardCommand{{name: "powershell", args: []string{"-NoProfile", "-Command", "Get-Clipboard"}}}
	default:
		cmds = []clipboardCommand{
			{name: "wl-paste", args: []string{"--no-newline"}},
			{name: "xclip", args: []string{"-selection", "clipboard", "-o"}},
			{name: "xsel", args: []string{"--clipboard", "--output"}},
		}
	}
	for _, c := range cmds {
		path, err := exec.LookPath(c.name)
		if err != nil {
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), 400*time.Millisecond)
		cmd := exec.CommandContext(ctx, path, c.args...)
		out, err := cmd.Output()
		cancel()
		if err == nil {
			return string(out), true
		}
	}
	return "", false
}
