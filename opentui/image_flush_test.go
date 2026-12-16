package opentui

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/topcheer/go-opentui/core"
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
