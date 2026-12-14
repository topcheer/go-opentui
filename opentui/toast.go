package opentui

import (
	"fmt"
	"time"

	"github.com/topcheer/go-opentui/core"
	"github.com/topcheer/go-opentui/widgets"
)

// ToastOptions configures a notification shown by App.ShowToast. Duration == 0
// uses the default 4s auto-dismiss; a negative Duration keeps the toast sticky
// until clicked or dismissed explicitly. Style/BorderStyle/MaxWidth are passed
// to widgets.NewToast.
type ToastOptions struct {
	Message     string
	Duration    time.Duration
	Style       core.Style
	BorderStyle core.Style
	MaxWidth    int
}

const defaultToastDuration = 4 * time.Second

type toastEntry struct {
	toast *widgets.Toast
	stop  func()
}

func (a *App) ensureToastHost() *core.Node {
	if a.toastHost != nil && a.toastHost.ParentNode == a.overlay {
		return a.toastHost
	}
	host := core.NewNode("app.toasts")
	host.Style.Direction = core.Column
	host.Style.AlignItems = core.AlignEnd
	host.Style.Gap = 1
	host.Style.Position = core.PositionAbsolute
	host.Style.Right = core.Px(1)
	host.Style.Top = core.Px(1)
	host.AcceptsMouse = false
	a.toastHost = host
	a.overlay.AddChild(host)
	return host
}

// raiseToastHost keeps toasts drawable/hit-testable above dialogs and layers.
func (a *App) raiseToastHost() {
	if a.toastHost == nil || a.toastHost.ParentNode != a.overlay {
		return
	}
	n := len(a.overlay.ChildNodes)
	if n == 0 || a.overlay.ChildNodes[n-1] != a.toastHost {
		a.overlay.RemoveChild(a.toastHost)
		a.overlay.AddChild(a.toastHost)
	}
}

// ShowToast adds a notification card at the top-right overlay stack. A positive
// Duration auto-dismisses it via App.AddTicker; a negative Duration is sticky.
// Clicking the toast dismisses it immediately. Call from the run-loop goroutine
// (or before Run; from other goroutines use Post).
func (a *App) ShowToast(opts ToastOptions) *widgets.Toast {
	if opts.Message == "" {
		return nil
	}
	host := a.ensureToastHost()
	a.raiseToastHost()
	duration := opts.Duration
	if duration == 0 {
		duration = defaultToastDuration
	}
	a.toastSeq++
	var toast *widgets.Toast
	toast = widgets.NewToast(widgets.ToastOptions{
		ID:          fmt.Sprintf("app.toast.%d", a.toastSeq),
		Message:     opts.Message,
		Style:       opts.Style,
		BorderStyle: opts.BorderStyle,
		MaxWidth:    opts.MaxWidth,
		OnDismiss:   func() { a.removeToast(toast) },
	})
	entry := &toastEntry{toast: toast}
	if duration > 0 {
		entry.stop = a.AddTicker(duration, func(time.Time) {
			a.DismissToast(toast)
		})
	}
	a.toasts = append(a.toasts, entry)
	host.AddChild(toast.Root)
	a.RequestRender()
	return toast
}

// DismissToast hides and removes a toast, stopping its auto-dismiss timer.
func (a *App) DismissToast(t *widgets.Toast) {
	if t == nil {
		return
	}
	for _, e := range a.toasts {
		if e.toast == t {
			t.Dismiss()
			return
		}
	}
}

func (a *App) removeToast(t *widgets.Toast) {
	idx := -1
	for i, e := range a.toasts {
		if e.toast == t {
			idx = i
			break
		}
	}
	if idx < 0 {
		return
	}
	e := a.toasts[idx]
	a.toasts = append(a.toasts[:idx], a.toasts[idx+1:]...)
	if e.stop != nil {
		e.stop()
	}
	if e.toast != nil && e.toast.Root != nil && e.toast.Root.ParentNode != nil {
		e.toast.Root.ParentNode.RemoveChild(e.toast.Root)
	}
	if len(a.toasts) == 0 && a.toastHost != nil {
		if a.toastHost.ParentNode != nil {
			a.toastHost.ParentNode.RemoveChild(a.toastHost)
		}
		a.toastHost = nil
	}
	a.RequestRender()
}

// ClearToasts removes every active toast.
func (a *App) ClearToasts() {
	entries := append([]*toastEntry(nil), a.toasts...)
	for _, e := range entries {
		if e.toast != nil {
			e.toast.Dismiss()
		}
	}
}

// ToastCount reports how many toasts are currently active.
func (a *App) ToastCount() int {
	return len(a.toasts)
}
