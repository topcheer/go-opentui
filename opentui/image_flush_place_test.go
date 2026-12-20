package opentui

import (
	"encoding/base64"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/topcheer/go-opentui/core"
	"github.com/topcheer/go-opentui/imageproto"
	"github.com/topcheer/go-opentui/widgets"
)

func flushApp(t *testing.T, plan imageproto.Plan) (*App, *fakeImageScreen) {
	t.Helper()
	t.Setenv("TMUX", "")
	a, fs := newImageFlushApp(t, map[string]string{"TERM": "xterm-256color"})
	a.SetImagePlan(plan)
	return a, fs
}

// kittyPlaceApp is flushApp for a terminal with the full Kitty protocol.
func kittyPlaceApp(t *testing.T) (*App, *fakeImageScreen) {
	t.Helper()
	return flushApp(t, imageproto.Plan{Protocol: imageproto.Kitty, KittyPlace: true})
}

// A partial Kitty implementation (Warp) keeps the old contract: every
// changed frame deletes all images and re-transmits them.
func TestAppFlushPartialKittyRetransmitsAndDeletesAll(t *testing.T) {
	a, fs := flushApp(t, imageproto.Plan{Protocol: imageproto.Kitty})
	one := flushImage("img.one", []byte("png-bytes-one"))
	a.root.AddChild(one.Node)
	a.render()
	fs.tty.buf.Reset()
	one.Node.Style.Height = core.Px(5)
	one.Node.MarkDirty()
	a.render()
	got := fs.tty.buf.String()
	if !strings.Contains(got, "\x1b_Ga=d,d=A") || !strings.Contains(got, "\x1b_Ga=T,") || strings.Contains(got, "\x1b_Ga=p,") {
		t.Fatalf("partial kitty frame = %q, want delete-all then re-transmit", got)
	}
}

func flushImage(id string, data []byte) *widgets.Image {
	img := widgets.NewImage(id, widgets.ImageOptions{Data: data})
	img.Node.Style.Width = core.Px(10)
	img.Node.Style.Height = core.Px(4)
	return img
}

// A frame that only moved an image re-places it: no base64 payload, no
// delete-all, one placement sequence per image.
func TestAppFlushKittyReplacesInsteadOfResending(t *testing.T) {
	a, fs := kittyPlaceApp(t)
	spacer := core.NewNode("spacer")
	spacer.Style.Height = core.Px(1)
	a.root.AddChild(spacer)
	one := flushImage("img.one", []byte("png-bytes-one"))
	two := flushImage("img.two", []byte("png-bytes-two"))
	a.root.AddChild(one.Node)
	a.root.AddChild(two.Node)

	a.render()
	first := fs.tty.buf.String()
	if n := strings.Count(first, "\x1b_Ga=T,f=100,t=d,c=10,r=4,i="); n != 2 {
		t.Fatalf("first frame transmitted %d images, want 2: %q", n, first)
	}
	fs.tty.buf.Reset()
	spacer.Style.Height = core.Px(3)
	one.Node.MarkDirty()
	a.render()
	second := fs.tty.buf.String()
	if strings.Contains(second, "\x1b_Ga=T,") || strings.Contains(second, base64.StdEncoding.EncodeToString([]byte("png-bytes"))) {
		t.Fatalf("moved frame re-transmitted image data: %q", second)
	}
	if strings.Contains(second, "\x1b_Ga=d,d=A") {
		t.Fatalf("moved frame deleted all images: %q", second)
	}
	if n := strings.Count(second, "\x1b_Ga=p,i="); n != 2 {
		t.Fatalf("moved frame placed %d images, want 2: %q", n, second)
	}
	if !strings.Contains(second, fmt.Sprintf("\x1b_Ga=p,i=%d,p=1,c=10,r=4;", imageproto.KittyID("img.one"))) {
		t.Fatalf("missing placement of img.one: %q", second)
	}
	// The images stack under the spacer: one row per spacer pixel, then
	// four rows per image.
	if !strings.Contains(second, fmt.Sprintf("\x1b[4;1H\x1b_Ga=p,i=%d,p=1,c=10,r=4;", imageproto.KittyID("img.one"))) {
		t.Fatalf("img.one not placed right under the 3-row spacer: %q", second)
	}
	if !strings.Contains(second, fmt.Sprintf("\x1b[8;1H\x1b_Ga=p,i=%d,p=1,c=10,r=4;", imageproto.KittyID("img.two"))) {
		t.Fatalf("img.two not placed after img.one: %q", second)
	}
}

// An image that left the frame is deleted by id; the rest are re-placed.
func TestAppFlushKittyForgetsImagesThatLeft(t *testing.T) {
	a, fs := kittyPlaceApp(t)
	one := flushImage("img.one", []byte("png-bytes-one"))
	two := flushImage("img.two", []byte("png-bytes-two"))
	a.root.AddChild(one.Node)
	a.root.AddChild(two.Node)
	a.render()
	fs.tty.buf.Reset()

	a.root.RemoveChild(two.Node)
	a.render()
	got := fs.tty.buf.String()
	if !strings.Contains(got, fmt.Sprintf("\x1b_Ga=d,d=i,i=%d;", imageproto.KittyID("img.two"))) {
		t.Fatalf("missing delete-by-id of the image that left: %q", got)
	}
	if strings.Contains(got, "\x1b_Ga=d,d=A") {
		t.Fatalf("delete-all used for a single image leaving: %q", got)
	}
	if !strings.Contains(got, fmt.Sprintf("\x1b_Ga=p,i=%d,p=1", imageproto.KittyID("img.one"))) {
		t.Fatalf("remaining image not re-placed: %q", got)
	}
	_, kept := a.imageInfo["img.one"]
	_, gone := a.imageInfo["img.two"]
	if !kept || gone {
		t.Fatalf("state after forget: kept=%v gone=%v", kept, gone)
	}
}

// A swapped payload is detected without hashing the bytes every frame.
func TestImageDrawSignatureTracksPayloadIdentity(t *testing.T) {
	a := &App{}
	draw := core.ImageDraw{ID: "img", Bounds: core.Rect{X: 1, Y: 2, W: 3, H: 4}, Data: []byte("payload-a")}
	s1 := a.imageDrawSignature([]core.ImageDraw{draw})
	if s2 := a.imageDrawSignature([]core.ImageDraw{draw}); s2 != s1 {
		t.Fatalf("same payload produced different signatures: %q vs %q", s1, s2)
	}
	draw.Data = []byte("payload-b")
	if s3 := a.imageDrawSignature([]core.ImageDraw{draw}); s3 == s1 {
		t.Fatalf("swapped payload kept the signature: %q", s3)
	}
	draw.Bounds.Y = 9
	if s4 := a.imageDrawSignature([]core.ImageDraw{draw}); s4 == a.imageDrawSignature([]core.ImageDraw{{ID: "img", Bounds: core.Rect{X: 1, Y: 2, W: 3, H: 4}, Data: draw.Data}}) {
		t.Fatal("moved bounds kept the signature")
	}
}

// Sixel has no place-by-id, so the payload is re-sent each frame, but it is
// encoded once per content and size.
func TestAppFlushSixelCachesPayload(t *testing.T) {
	a, fs := flushApp(t, imageproto.Plan{Protocol: imageproto.Sixel})
	img := flushImage("img.sixel", kittyTestPNG(t))
	a.root.AddChild(img.Node)
	a.render()
	first := fs.tty.buf.String()
	if !strings.Contains(first, "\x1bPq") {
		t.Fatalf("first frame missing sixel payload: %q", first[:min(len(first), 80)])
	}
	fs.tty.buf.Reset()
	img.Node.Style.Height = core.Px(6)
	img.Node.MarkDirty()
	a.render()
	second := fs.tty.buf.String()
	if !strings.Contains(second, "\x1bPq") {
		t.Fatalf("second frame missing sixel payload: %q", second[:min(len(second), 80)])
	}
	if len(a.sixelCache) != 2 {
		t.Fatalf("sixel cache has %d entries after two sizes, want 2", len(a.sixelCache))
	}
	fs.tty.buf.Reset()
	a.render()
	if fs.tty.buf.Len() != 0 {
		t.Fatalf("identical frame re-sent images: %q", fs.tty.buf.String()[:min(fs.tty.buf.Len(), 80)])
	}
}

// iTerm2 needs the cursor move and the image in separate reads; one settle
// per flush is enough, not one per image.
func TestAppFlushITerm2SettlesOncePerFlush(t *testing.T) {
	old := iTerm2ImageSettle
	iTerm2ImageSettle = 60 * time.Millisecond
	t.Cleanup(func() { iTerm2ImageSettle = old })
	a, fs := flushApp(t, imageproto.Plan{Protocol: imageproto.ITerm2})
	for i := 0; i < 4; i++ {
		a.root.AddChild(flushImage(fmt.Sprintf("img.%d", i), []byte("png-bytes")).Node)
	}
	start := time.Now()
	a.render()
	elapsed := time.Since(start)
	if elapsed < 60*time.Millisecond {
		t.Fatalf("flush took %v; the cursor-move settle before the first image was skipped", elapsed)
	}
	if elapsed >= 3*60*time.Millisecond {
		t.Fatalf("flush of 4 images took %v; the settle ran per image instead of once", elapsed)
	}
	if n := strings.Count(fs.tty.buf.String(), "\x1b]1337;File=inline=1;"); n != 4 {
		t.Fatalf("placed %d iTerm2 images, want 4: %q", n, fs.tty.buf.String()[:min(fs.tty.buf.Len(), 200)])
	}
}
