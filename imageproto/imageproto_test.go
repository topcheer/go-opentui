package imageproto

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"
)

func envMap(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestDetectProtocols(t *testing.T) {
	cases := []struct {
		name   string
		env    map[string]string
		hasTTY bool
		want   Protocol
	}{
		{name: "no tty", env: map[string]string{"TERM": "xterm-kitty"}, hasTTY: false, want: HalfBlock},
		{name: "kitty window id", env: map[string]string{"TERM": "xterm-256color", "KITTY_WINDOW_ID": "1"}, hasTTY: true, want: Kitty},
		{name: "kitty term", env: map[string]string{"TERM": "xterm-kitty"}, hasTTY: true, want: Kitty},
		{name: "ghostty", env: map[string]string{"TERM": "xterm-256color", "TERM_PROGRAM": "ghostty"}, hasTTY: true, want: Kitty},
		{name: "wezterm", env: map[string]string{"TERM_PROGRAM": "WezTerm"}, hasTTY: true, want: Kitty},
		{name: "tmux blocks kitty", env: map[string]string{"TERM": "xterm-kitty", "TMUX": "/tmp/tmux-1/default,1,0"}, hasTTY: true, want: HalfBlock},
		{name: "screen blocks kitty", env: map[string]string{"TERM": "screen-256color", "KITTY_WINDOW_ID": "1"}, hasTTY: true, want: HalfBlock},
		{name: "iterm2 reserved", env: map[string]string{"TERM_PROGRAM": "iTerm.app"}, hasTTY: true, want: ITerm2},
		{name: "sixel reserved", env: map[string]string{"TERM": "xterm-sixel"}, hasTTY: true, want: Sixel},
		{name: "plain fallback", env: map[string]string{"TERM": "xterm-256color"}, hasTTY: true, want: HalfBlock},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Detect(envMap(tc.env), tc.hasTTY); got != tc.want {
				t.Fatalf("Detect = %v (%s), want %v (%s)", got, got, tc.want, tc.want)
			}
		})
	}
}

func TestKittyEncoderSingleChunk(t *testing.T) {
	data := []byte("fake-png-bytes")
	out := EncodeKitty(data, 10, 5, 42)
	if !strings.HasPrefix(string(out), "\x1b_Ga=T,f=100,t=d,c=10,r=5,i=42,p=1,m=0;") {
		t.Fatalf("prefix = %q", out[:min(len(out), 80)])
	}
	if !strings.HasSuffix(string(out), "\x1b\\") {
		t.Fatalf("missing APC terminator: %q", out)
	}
	prefixLen := len("\x1b_Ga=T,f=100,t=d,c=10,r=5,i=42,p=1,m=0;")
	payload := string(out[prefixLen : len(out)-2])
	if payload != base64.StdEncoding.EncodeToString(data) {
		t.Fatalf("payload = %q", payload)
	}
}

func TestKittyEncoderChunksLargePayload(t *testing.T) {
	data := bytes.Repeat([]byte("x"), 6000)
	out := EncodeKitty(data, 20, 8, 7)
	seq := string(out)
	if got := strings.Count(seq, "\x1b_G"); got != 2 {
		t.Fatalf("chunk count = %d, want 2:\n%q", got, seq)
	}
	if !strings.Contains(seq, "m=1;") {
		t.Fatalf("first chunk missing m=1: %q", seq)
	}
	if !strings.Contains(seq, "\x1b_Gm=0;") {
		t.Fatalf("final chunk missing m=0: %q", seq)
	}
	// Decode the chunked payload to prove the base64 stream is intact.
	parts := strings.Split(strings.TrimSuffix(seq, "\x1b\\"), "\x1b\\")
	if len(parts) != 2 {
		t.Fatalf("parts = %d, want 2", len(parts))
	}
	var b64 strings.Builder
	for _, part := range parts {
		idx := strings.Index(part, ";")
		if idx < 0 {
			t.Fatalf("chunk missing semicolon: %q", part)
		}
		b64.WriteString(part[idx+1:])
	}
	decoded, err := base64.StdEncoding.DecodeString(b64.String())
	if err != nil {
		t.Fatalf("payload base64: %v", err)
	}
	if !bytes.Equal(decoded, data) {
		t.Fatalf("decoded payload mismatch: %d vs %d", len(decoded), len(data))
	}
}

func TestMoveAndDeleteSequences(t *testing.T) {
	if got := string(MoveTo(3, 4)); got != "\x1b[5;4H" {
		t.Fatalf("MoveTo = %q", got)
	}
	if got := string(DeleteAll()); got != "\x1b_Ga=d,d=A\x1b\\" {
		t.Fatalf("DeleteAll = %q", got)
	}
}

func TestDetectPlanOverridesAndTmux(t *testing.T) {
	cases := []struct {
		name string
		env  map[string]string
		tmux TmuxInfo
		want Plan
	}{
		{
			name: "env override kitty",
			env:  map[string]string{"TERM": "xterm-256color", "GGCODE_IMAGE_PROTOCOL": "kitty"},
			want: Plan{Protocol: Kitty},
		},
		{
			name: "env override halfblock wins",
			env:  map[string]string{"TERM": "xterm-kitty", "GGCODE_IMAGE_PROTOCOL": "halfblock"},
			want: Plan{Protocol: HalfBlock},
		},
		{
			name: "tmux passthrough off blocks kitty",
			env:  map[string]string{"TERM": "screen-256color", "TMUX": "/tmp/tmux,1,0"},
			tmux: TmuxInfo{InTmux: true, AllowPassthrough: false, ClientTerm: "xterm-kitty"},
			want: Plan{Protocol: HalfBlock},
		},
		{
			name: "tmux passthrough on with kitty client",
			env:  map[string]string{"TERM": "screen-256color", "TMUX": "/tmp/tmux,1,0"},
			tmux: TmuxInfo{InTmux: true, AllowPassthrough: true, ClientTerm: "xterm-kitty"},
			// kitty implements display-again / delete-by-id.
			want: Plan{Protocol: Kitty, TmuxPassthrough: true, KittyPlace: true},
		},
		{
			name: "tmux passthrough on with unknown client",
			env:  map[string]string{"TERM": "screen-256color", "TMUX": "/tmp/tmux,1,0"},
			tmux: TmuxInfo{InTmux: true, AllowPassthrough: true, ClientTerm: "xterm-256color"},
			want: Plan{Protocol: HalfBlock},
		},
		{
			name: "tmux override iterm2",
			env:  map[string]string{"TERM": "screen-256color", "TMUX": "/tmp/tmux,1,0", "GGCODE_IMAGE_PROTOCOL": "iterm2"},
			tmux: TmuxInfo{InTmux: true, AllowPassthrough: true, ClientTerm: "xterm-256color"},
			want: Plan{Protocol: ITerm2, TmuxPassthrough: true},
		},
		{
			name: "iterm2 session marker",
			env:  map[string]string{"TERM": "xterm-256color", "ITERM_SESSION_ID": "w0t0p0"},
			want: Plan{Protocol: ITerm2},
		},
		{
			name: "foot sixel",
			env:  map[string]string{"TERM": "foot"},
			want: Plan{Protocol: Sixel},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := DetectPlan(envMap(tc.env), true, tc.tmux)
			if got != tc.want {
				t.Fatalf("DetectPlan = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestWrapTmux(t *testing.T) {
	in := []byte("\x1b_Ga=T\x1b\\")
	got := string(WrapTmux(in))
	want := "\x1bPtmux;\x1b\x1b_Ga=T\x1b\x1b\\\x1b\\"
	if got != want {
		t.Fatalf("WrapTmux = %q, want %q", got, want)
	}
}

func TestEncodeITerm2(t *testing.T) {
	out := EncodeITerm2([]byte("png-bytes"), 10, 4, "../dot file.png")
	prefix := "\x1b]1337;File=inline=1;width=10;height=4;preserveAspectRatio=1;name=.._dot_file.png;:"
	if !strings.HasPrefix(string(out), prefix) {
		t.Fatalf("prefix mismatch: %q", out[:min(len(out), 100)])
	}
	if !strings.HasSuffix(string(out), "\x07") {
		t.Fatalf("missing BEL: %q", out)
	}
	payload := string(out[len(prefix) : len(out)-1])
	if payload != base64.StdEncoding.EncodeToString([]byte("png-bytes")) {
		t.Fatalf("payload = %q", payload)
	}
}

func TestEncodeSixel(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	img.Set(1, 0, color.RGBA{G: 255, A: 255})
	img.Set(0, 1, color.RGBA{B: 255, A: 255})
	img.Set(1, 1, color.RGBA{R: 255, G: 255, B: 255, A: 255})
	var pngBuf bytes.Buffer
	if err := png.Encode(&pngBuf, img); err != nil {
		t.Fatal(err)
	}
	out, err := EncodeSixel(pngBuf.Bytes(), 4, 4)
	if err != nil {
		t.Fatal(err)
	}
	seq := string(out)
	if !strings.HasPrefix(seq, "\x1bPq\"1;1;4;4") {
		t.Fatalf("bad sixel header: %q", seq[:min(len(seq), 40)])
	}
	if !strings.HasSuffix(seq, "\x1b\\") {
		t.Fatalf("missing ST terminator")
	}
	if !strings.Contains(seq, "#0;2;") || !strings.Contains(seq, "-") {
		t.Fatalf("sixel missing palette or band separator")
	}
	if _, err := EncodeSixel([]byte("not-an-image"), 4, 4); err == nil {
		t.Fatal("expected decode error for invalid image")
	}
}

func TestFitCellsContainAndCenter(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	x, y, cols, rows := FitCells(buf.Bytes(), 0, 0, 48, 8, 8, 16)
	if x != 16 || y != 0 || cols != 16 || rows != 8 {
		t.Fatalf("FitCells square = (%d,%d,%d,%d), want (16,0,16,8)", x, y, cols, rows)
	}
	if x, y, cols, rows := FitCells([]byte("not-image"), 3, 4, 10, 5, 8, 16); x != 3 || y != 4 || cols != 10 || rows != 5 {
		t.Fatalf("FitCells invalid = (%d,%d,%d,%d), want original bounds", x, y, cols, rows)
	}
}

// pngTestBytes encodes a w x h opaque picture as PNG.
func pngTestBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: uint8(x), G: uint8(y), B: 0x40, A: 0xff})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestKittyPlaceOnlyForFullKittyTerminals(t *testing.T) {
	cases := []struct {
		name     string
		env      map[string]string
		protocol Protocol
		want     bool
	}{
		{"kitty", map[string]string{"TERM": "xterm-kitty", "KITTY_WINDOW_ID": "1"}, Kitty, true},
		{"ghostty", map[string]string{"TERM": "xterm-ghostty", "GHOSTTY_RESOURCES_DIR": "/x"}, Kitty, true},
		{"wezterm", map[string]string{"TERM": "xterm-256color", "WEZTERM_PANE": "0"}, Kitty, true},
		// Warp advertises no Kitty env here; callers that map it to Kitty
		// (ggcode) get a plan without KittyPlace and keep re-transmitting.
		{"warp is not trusted with a=p", map[string]string{"TERM": "xterm-256color", "TERM_PROGRAM": "WarpTerminal"}, HalfBlock, false},
	}
	for _, tc := range cases {
		getenv := func(k string) string { return tc.env[k] }
		plan := DetectPlan(getenv, true, TmuxInfo{})
		if plan.Protocol != tc.protocol || plan.KittyPlace != tc.want {
			t.Errorf("%s: DetectPlan = %+v, want protocol %v with KittyPlace=%v", tc.name, plan, tc.protocol, tc.want)
		}
	}
}

func TestPlaceAndDeleteKittyReferenceImagesByID(t *testing.T) {
	if got, want := string(PlaceKitty(20, 6, 42)), "\x1b_Ga=p,i=42,p=1,c=20,r=6;\x1b\\"; got != want {
		t.Fatalf("PlaceKitty = %q, want %q", got, want)
	}
	if got, want := string(DeleteKitty(42)), "\x1b_Ga=d,d=i,i=42;\x1b\\"; got != want {
		t.Fatalf("DeleteKitty = %q, want %q", got, want)
	}
}

func TestFitCellsDimsMatchesFitCells(t *testing.T) {
	data := pngTestBytes(t, 320, 200)
	x1, y1, c1, r1 := FitCells(data, 2, 3, 20, 6, 8, 16)
	x2, y2, c2, r2 := FitCellsDims(320, 200, 2, 3, 20, 6, 8, 16)
	if x1 != x2 || y1 != y2 || c1 != c2 || r1 != r2 {
		t.Fatalf("FitCellsDims = %d,%d,%d,%d; FitCells = %d,%d,%d,%d", x2, y2, c2, r2, x1, y1, c1, r1)
	}
	// 16:10 picture in a 20x6 box of 8x16 px cells: 160x96 px is 1.67 wide,
	// the height binds: 154x96 px -> 19 cols x 6 rows, centred.
	if c1 != 19 || r1 != 6 || x1 != 2+(20-19)/2 || y1 != 3 {
		t.Fatalf("fit = %d,%d,%d,%d; want 2,3,19,6", x1, y1, c1, r1)
	}
}
