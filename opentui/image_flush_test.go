package opentui

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/topcheer/go-opentui/core"
	"github.com/topcheer/go-opentui/imageproto"
	"github.com/topcheer/go-opentui/widgets"
)

type fakeImageTTY struct {
	buf bytes.Buffer
}

func (f *fakeImageTTY) Start() error        { return nil }
func (f *fakeImageTTY) Stop() error         { return nil }
func (f *fakeImageTTY) Drain() error        { return nil }
func (f *fakeImageTTY) NotifyResize(func()) {}
func (f *fakeImageTTY) WindowSize() (tcell.WindowSize, error) {
	return tcell.WindowSize{}, nil
}
func (f *fakeImageTTY) Read([]byte) (int, error) { return 0, io.EOF }
func (f *fakeImageTTY) Write(p []byte) (int, error) {
	return f.buf.Write(p)
}
func (f *fakeImageTTY) Close() error { return nil }

type fakeImageScreen struct {
	tcell.Screen
	tty   *fakeImageTTY
	locks []string
}

func (f *fakeImageScreen) Tty() (tcell.Tty, bool) { return f.tty, true }
func (f *fakeImageScreen) LockRegion(x, y, w, h int, lock bool) {
	f.locks = append(f.locks, fmt.Sprintf("%d,%d,%d,%d:%v", x, y, w, h, lock))
}

func newImageFlushApp(t *testing.T, env map[string]string) (*App, *fakeImageScreen) {
	t.Helper()
	for k, v := range env {
		t.Setenv(k, v)
	}
	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	sim.SetSize(40, 10)
	t.Cleanup(sim.Fini)
	tty := &fakeImageTTY{}
	fs := &fakeImageScreen{Screen: sim, tty: tty}
	a := New(Options{Screen: fs})
	return a, fs
}

func TestAppFlushKittyImageAndCleanup(t *testing.T) {
	a, fs := newImageFlushApp(t, map[string]string{
		"TERM": "xterm-kitty", "KITTY_WINDOW_ID": "1", "TMUX": "",
	})
	img := widgets.NewImage("img.one", widgets.ImageOptions{Data: []byte("png-bytes")})
	img.Node.Style.Width = core.Px(10)
	img.Node.Style.Height = core.Px(4)
	a.root.AddChild(img.Node)

	a.render()
	first := fs.tty.buf.String()
	if !strings.Contains(first, "\x1b[1;1H") {
		t.Fatalf("missing cursor move: %q", first)
	}
	if !strings.Contains(first, "\x1b_Ga=T,f=100,t=d,c=10,r=4,i=") {
		t.Fatalf("missing kitty APC: %q", first)
	}
	if len(fs.locks) < 2 || !strings.HasSuffix(fs.locks[0], ":true") || !strings.HasSuffix(fs.locks[1], ":false") {
		t.Fatalf("locks = %v, want lock then unlock", fs.locks)
	}
	// A second identical render must not re-emit the image.
	before := fs.tty.buf.Len()
	a.render()
	if fs.tty.buf.Len() != before {
		t.Fatalf("identical render re-emitted image: %d -> %d", before, fs.tty.buf.Len())
	}
	// Removing the node clears previously drawn native images.
	a.root.RemoveChild(img.Node)
	a.render()
	if !strings.Contains(fs.tty.buf.String(), "\x1b_Ga=d,d=A\x1b\\") {
		t.Fatalf("missing delete-all cleanup: %q", fs.tty.buf.String())
	}
}

func TestAppFlushSkipsNativeWhenNoTTYProtocol(t *testing.T) {
	a, fs := newImageFlushApp(t, map[string]string{
		"TERM": "xterm-256color", "KITTY_WINDOW_ID": "", "TMUX": "",
	})
	img := widgets.NewImage("img.two", widgets.ImageOptions{Data: []byte("png-bytes")})
	img.Node.Style.Width = core.Px(10)
	img.Node.Style.Height = core.Px(4)
	a.root.AddChild(img.Node)
	a.render()
	if got := fs.tty.buf.String(); strings.Contains(got, "\x1b_G") {
		t.Fatalf("unexpected native sequence on fallback terminal: %q", got)
	}
}

func kittyTestPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	img.Set(1, 1, color.RGBA{B: 255, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestAppFlushITerm2WithPlan(t *testing.T) {
	a, fs := newImageFlushApp(t, map[string]string{"TERM": "xterm-256color", "TMUX": ""})
	a.SetImagePlan(imageproto.Plan{Protocol: imageproto.ITerm2})
	img := widgets.NewImage("img.iterm", widgets.ImageOptions{Data: []byte("png-bytes")})
	img.Node.Style.Width = core.Px(10)
	img.Node.Style.Height = core.Px(4)
	a.root.AddChild(img.Node)
	a.render()
	got := fs.tty.buf.String()
	if !strings.Contains(got, "\x1b]1337;File=inline=1;width=10;height=4") {
		t.Fatalf("missing iTerm2 OSC 1337: %q", got)
	}
	if strings.Contains(got, "\x1b_G") {
		t.Fatalf("unexpected kitty sequence: %q", got)
	}
}

func TestAppFlushSixelWithPlan(t *testing.T) {
	a, fs := newImageFlushApp(t, map[string]string{"TERM": "xterm-256color", "TMUX": ""})
	a.SetImagePlan(imageproto.Plan{Protocol: imageproto.Sixel})
	img := widgets.NewImage("img.sixel", widgets.ImageOptions{Data: kittyTestPNG(t)})
	img.Node.Style.Width = core.Px(10)
	img.Node.Style.Height = core.Px(4)
	a.root.AddChild(img.Node)
	a.render()
	got := fs.tty.buf.String()
	if !strings.Contains(got, "\x1bPq\"1;1;64;64") {
		t.Fatalf("missing sixel output: %q", got[:min(len(got), 120)])
	}
}

func TestAppFlushTmuxPassthroughAndCleanup(t *testing.T) {
	a, fs := newImageFlushApp(t, map[string]string{"TERM": "xterm-256color", "TMUX": "/tmp/tmux,1,0"})
	a.SetImagePlan(imageproto.Plan{Protocol: imageproto.Kitty, TmuxPassthrough: true})
	img := widgets.NewImage("img.tmux", widgets.ImageOptions{Data: []byte("png-bytes")})
	img.Node.Style.Width = core.Px(10)
	img.Node.Style.Height = core.Px(4)
	a.root.AddChild(img.Node)
	a.render()
	got := fs.tty.buf.String()
	if !strings.Contains(got, "\x1bPtmux;\x1b\x1b[1;1H") || !strings.Contains(got, "\x1b\x1b_Ga=T,f=100") {
		t.Fatalf("missing wrapped kitty sequence: %q", got[:min(len(got), 160)])
	}
	a.root.RemoveChild(img.Node)
	a.render()
	if !strings.Contains(fs.tty.buf.String(), "\x1bPtmux;\x1b\x1b_Ga=d,d=A") {
		t.Fatalf("missing wrapped delete-all cleanup: %q", fs.tty.buf.String())
	}
}

func TestAppFlushRestoresCursorAfterImage(t *testing.T) {
	a, fs := newImageFlushApp(t, map[string]string{"TERM": "xterm-kitty", "KITTY_WINDOW_ID": "1", "TMUX": ""})
	a.SetImagePlan(imageproto.Plan{Protocol: imageproto.Kitty})
	img := widgets.NewImage("img.cursor", widgets.ImageOptions{Data: kittyTestPNG(t)})
	img.Node.Style.Width = core.Px(10)
	img.Node.Style.Height = core.Px(4)
	a.root.AddChild(img.Node)
	focus := core.NewNode("focus")
	focus.Style.Width = core.Px(1)
	focus.Style.Height = core.Px(1)
	focus.CursorFunc = func(*core.Node) (int, int, bool) { return 5, 3, true }
	a.root.AddChild(focus)
	a.Focus(focus)
	a.render()
	got := fs.tty.buf.String()
	if !strings.HasSuffix(got, "\x1b[4;6H") {
		t.Fatalf("cursor not restored after image flush: tail=%q", got[max(0, len(got)-40):])
	}
}
