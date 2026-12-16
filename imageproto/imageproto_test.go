package imageproto

import (
	"bytes"
	"encoding/base64"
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
