// Package imageproto contains terminal image protocol detection and pure
// encoders. Only Kitty graphics encoding is implemented today; Sixel and
// iTerm2 are reserved protocol values for future work.
package imageproto

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"hash/fnv"
	"strings"
)

// Protocol identifies a terminal image transport.
type Protocol int

const (
	// HalfBlock is the always-available fallback (implemented by callers).
	HalfBlock Protocol = iota
	// Kitty is the Kitty graphics protocol (APC escapes).
	Kitty
	// Sixel is reserved; no encoder is implemented yet.
	Sixel
	// ITerm2 is reserved; no encoder is implemented yet.
	ITerm2
)

func (p Protocol) String() string {
	switch p {
	case Kitty:
		return "kitty"
	case Sixel:
		return "sixel"
	case ITerm2:
		return "iterm2"
	default:
		return "halfblock"
	}
}

// Native reports whether the protocol is implemented and can draw pixels
// through the terminal graphics layer.
func (p Protocol) Native() bool { return p == Kitty }

const KittyChunkSize = 4096

// Detect chooses a terminal image protocol from environment variables and
// whether the screen exposes a controllable TTY. tmux is deliberately
// treated as HalfBlock: Kitty graphics passthrough is opt-in and not enabled
// by default here.
func Detect(getenv func(string) string, hasTTY bool) Protocol {
	if !hasTTY || getenv == nil {
		return HalfBlock
	}
	term := strings.ToLower(strings.TrimSpace(getenv("TERM")))
	prog := strings.ToLower(strings.TrimSpace(getenv("TERM_PROGRAM")))
	lc := strings.ToLower(strings.TrimSpace(getenv("LC_TERMINAL")))
	if strings.TrimSpace(getenv("TMUX")) != "" || strings.HasPrefix(term, "tmux") || strings.HasPrefix(term, "screen") {
		return HalfBlock
	}
	if getenv("KITTY_WINDOW_ID") != "" ||
		strings.Contains(term, "kitty") ||
		strings.Contains(prog, "kitty") ||
		strings.Contains(lc, "kitty") ||
		strings.Contains(prog, "ghostty") ||
		strings.Contains(prog, "wezterm") {
		return Kitty
	}
	if strings.Contains(prog, "iterm") || strings.Contains(lc, "iterm") {
		return ITerm2
	}
	if strings.Contains(term, "sixel") {
		return Sixel
	}
	return HalfBlock
}

// KittyID derives a stable Kitty image id from a node id.
func KittyID(id string) uint32 {
	h := fnv.New32a()
	_, _ = h.Write([]byte(id))
	v := h.Sum32()
	if v == 0 {
		v = 1
	}
	return v
}

// MoveTo returns a CSI cursor-position sequence for the 0-based cell (x, y).
func MoveTo(x, y int) []byte {
	return []byte(fmt.Sprintf("\x1b[%d;%dH", y+1, x+1))
}

// DeleteAll removes all Kitty images/placements from the terminal.
func DeleteAll() []byte {
	return []byte("\x1b_Ga=d,d=A\x1b\\")
}

// EncodeKitty encodes PNG/JPEG bytes as a Kitty graphics APC sequence. The base64
// payload is split into chunks of at most KittyChunkSize bytes; every
// non-final chunk carries m=1 and the final chunk carries m=0.
func EncodeKitty(data []byte, cols, rows int, id uint32) []byte {
	b64 := base64.StdEncoding.EncodeToString(data)
	var out bytes.Buffer
	if len(b64) == 0 {
		fmt.Fprintf(&out, "\x1b_Ga=T,f=100,t=d,c=%d,r=%d,i=%d,p=1,m=0;\x1b\\", cols, rows, id)
		return out.Bytes()
	}
	for off := 0; off < len(b64); off += KittyChunkSize {
		end := off + KittyChunkSize
		if end > len(b64) {
			end = len(b64)
		}
		more := 0
		if end < len(b64) {
			more = 1
		}
		if off == 0 {
			fmt.Fprintf(&out, "\x1b_Ga=T,f=100,t=d,c=%d,r=%d,i=%d,p=1,m=%d;", cols, rows, id, more)
		} else {
			fmt.Fprintf(&out, "\x1b_Gm=%d;", more)
		}
		out.WriteString(b64[off:end])
		out.WriteString("\x1b\\")
	}
	return out.Bytes()
}
