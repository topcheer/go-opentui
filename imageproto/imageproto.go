// Package imageproto contains terminal image protocol detection and pure
// encoders. Kitty, iTerm2 inline images, and Sixel are supported; callers
// always retain HalfBlock as the safe fallback.
package imageproto

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"hash/fnv"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os/exec"
	"strings"
	"time"
)

// Protocol identifies a terminal image transport.
type Protocol int

const (
	// HalfBlock is the always-available fallback (implemented by callers).
	HalfBlock Protocol = iota
	// Kitty is the Kitty graphics protocol (APC escapes).
	Kitty
	// Sixel is the DEC Sixel graphics protocol.
	Sixel
	// ITerm2 is the iTerm2 inline image protocol (OSC 1337).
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

// Native reports whether the protocol has a terminal graphics encoder.
func (p Protocol) Native() bool { return p == Kitty || p == Sixel || p == ITerm2 }

const KittyChunkSize = 4096

// Plan is the selected protocol plus any transport wrapping needed to reach
// the real terminal through a multiplexer.
type Plan struct {
	Protocol        Protocol
	TmuxPassthrough bool
}

// TmuxInfo describes the outer terminal as seen by the tmux client.
type TmuxInfo struct {
	InTmux           bool
	AllowPassthrough bool
	ClientTerm       string
}

// ProbeTmux queries the running tmux client for its outer terminal name and
// whether tmux allows escape-sequence passthrough. It returns an empty
// TmuxInfo (InTmux=false) when not inside tmux. Failures are safe: the caller
// falls back to half-block.
func ProbeTmux(getenv func(string) string) TmuxInfo {
	if getenv == nil || strings.TrimSpace(getenv("TMUX")) == "" {
		return TmuxInfo{}
	}
	info := TmuxInfo{InTmux: true}
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	if out, err := exec.CommandContext(ctx, "tmux", "display-message", "-p", "#{client_termname}").Output(); err == nil {
		info.ClientTerm = strings.TrimSpace(string(out))
	}
	for _, args := range [][]string{
		{"show-options", "-gv", "allow-passthrough"},
		{"show-options", "-pv", "allow-passthrough"},
	} {
		ctx2, cancel2 := context.WithTimeout(context.Background(), 500*time.Millisecond)
		out, err := exec.CommandContext(ctx2, "tmux", args...).Output()
		cancel2()
		if err != nil {
			continue
		}
		v := strings.ToLower(strings.TrimSpace(string(out)))
		if v == "on" || v == "all" {
			info.AllowPassthrough = true
			break
		}
		if v == "off" {
			// A pane-level off overrides the global setting; keep probing
			// only if we have not seen an explicit on.
			continue
		}
	}
	return info
}

// Detect chooses a terminal image protocol from environment variables and
// whether the screen exposes a controllable TTY. tmux is treated as
// HalfBlock unless wrapper-aware callers use DetectPlan/DetectRuntime with
// AllowPassthrough and a supported ClientTerm.
func Detect(getenv func(string) string, hasTTY bool) Protocol {
	if !hasTTY || getenv == nil {
		return HalfBlock
	}
	inTmux := strings.TrimSpace(getenv("TMUX")) != ""
	plan := DetectPlan(getenv, hasTTY, TmuxInfo{InTmux: inTmux})
	return plan.Protocol
}

// DetectPlan is the pure planning function: it applies explicit overrides,
// tmux passthrough eligibility, and environment-based terminal detection.
func DetectPlan(getenv func(string) string, hasTTY bool, tmux TmuxInfo) Plan {
	if !hasTTY || getenv == nil {
		return Plan{Protocol: HalfBlock}
	}
	override, hasOverride := parseOverride(getenv("GGCODE_IMAGE_PROTOCOL"))
	if tmux.InTmux {
		if !tmux.AllowPassthrough {
			return Plan{Protocol: HalfBlock}
		}
		if hasOverride {
			if override.Native() {
				return Plan{Protocol: override, TmuxPassthrough: true}
			}
			return Plan{Protocol: HalfBlock}
		}
		p := protocolForTerm(tmux.ClientTerm)
		if p == HalfBlock {
			p = protocolForEnv(getenv)
		}
		if p.Native() && terminalSupports(tmux.ClientTerm, p) {
			return Plan{Protocol: p, TmuxPassthrough: true}
		}
		return Plan{Protocol: HalfBlock}
	}
	if hasOverride {
		if override.Native() {
			return Plan{Protocol: override}
		}
		return Plan{Protocol: HalfBlock}
	}
	return Plan{Protocol: protocolForEnv(getenv)}
}

// DetectRuntime probes tmux when present, then returns the full plan.
func DetectRuntime(getenv func(string) string, hasTTY bool) Plan {
	return DetectPlan(getenv, hasTTY, ProbeTmux(getenv))
}

func parseOverride(v string) (Protocol, bool) {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "":
		return 0, false
	case "auto":
		return 0, false
	case "halfblock", "half-block", "none", "off":
		return HalfBlock, true
	case "kitty":
		return Kitty, true
	case "sixel":
		return Sixel, true
	case "iterm2", "iterm":
		return ITerm2, true
	default:
		return 0, false
	}
}

func protocolForEnv(getenv func(string) string) Protocol {
	term := strings.ToLower(strings.TrimSpace(getenv("TERM")))
	prog := strings.ToLower(strings.TrimSpace(getenv("TERM_PROGRAM")))
	lc := strings.ToLower(strings.TrimSpace(getenv("LC_TERMINAL")))
	// A bare tmux/screen TERM without tmux passthrough info means the
	// multiplexer swallows graphics sequences.
	if strings.HasPrefix(term, "tmux") || strings.HasPrefix(term, "screen") {
		return HalfBlock
	}
	if getenv("KITTY_WINDOW_ID") != "" ||
		getenv("GHOSTTY_RESOURCES_DIR") != "" ||
		getenv("WEZTERM_PANE") != "" ||
		getenv("WEZTERM_EXECUTABLE") != "" ||
		strings.Contains(prog, "kitty") ||
		strings.Contains(prog, "ghostty") ||
		strings.Contains(prog, "wezterm") ||
		strings.Contains(lc, "kitty") {
		return Kitty
	}
	if getenv("ITERM_SESSION_ID") != "" ||
		strings.Contains(prog, "iterm") ||
		strings.Contains(lc, "iterm") {
		return ITerm2
	}
	if p := protocolForTerm(term); p != HalfBlock {
		return p
	}
	if strings.Contains(prog, "foot") ||
		strings.Contains(prog, "mlterm") ||
		strings.Contains(prog, "contour") {
		return Sixel
	}
	return HalfBlock
}

func protocolForTerm(term string) Protocol {
	t := strings.ToLower(strings.TrimSpace(term))
	if t == "" {
		return HalfBlock
	}
	if strings.Contains(t, "kitty") || strings.Contains(t, "ghostty") || strings.Contains(t, "wezterm") {
		return Kitty
	}
	if strings.Contains(t, "iterm") {
		return ITerm2
	}
	if strings.Contains(t, "sixel") || strings.HasPrefix(t, "foot") || strings.Contains(t, "mlterm") || strings.Contains(t, "contour") {
		return Sixel
	}
	return HalfBlock
}

func terminalSupports(term string, p Protocol) bool {
	t := strings.ToLower(strings.TrimSpace(term))
	if t == "" {
		return false
	}
	switch p {
	case Kitty:
		return strings.Contains(t, "kitty") || strings.Contains(t, "ghostty") || strings.Contains(t, "wezterm")
	case ITerm2:
		return strings.Contains(t, "iterm")
	case Sixel:
		return strings.Contains(t, "sixel") || strings.HasPrefix(t, "foot") || strings.Contains(t, "mlterm") || strings.Contains(t, "contour")
	default:
		return false
	}
}

// WrapTmux wraps a terminal sequence for tmux DCS passthrough. Every ESC in
// the inner sequence is doubled, as required by tmux's passthrough protocol.
func WrapTmux(seq []byte) []byte {
	out := make([]byte, 0, len(seq)*2+16)
	out = append(out, "\x1bPtmux;"...)
	for _, b := range seq {
		if b == 0x1b {
			out = append(out, 0x1b)
		}
		out = append(out, b)
	}
	out = append(out, "\x1b\\"...)
	return out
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

// DeleteAll removes all Kitty images/placements from the terminal. Callers
// must wrap this with WrapTmux when working through tmux passthrough.
func DeleteAll() []byte {
	return []byte("\x1b_Ga=d,d=A\x1b\\")
}

// EncodeKitty encodes PNG/JPEG bytes as a Kitty graphics APC sequence. The
// base64 payload is split into chunks of at most KittyChunkSize bytes; every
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

// EncodeITerm2 encodes an image as an iTerm2 OSC 1337 inline image. width and
// height are specified in terminal cells.
func EncodeITerm2(data []byte, cols, rows int, name string) []byte {
	if cols < 1 {
		cols = 1
	}
	if rows < 1 {
		rows = 1
	}
	b64 := base64.StdEncoding.EncodeToString(data)
	var out bytes.Buffer
	fmt.Fprintf(&out, "\x1b]1337;File=inline=1;width=%d;height=%d;preserveAspectRatio=1;", cols, rows)
	if safeName := sanitizeFileName(name); safeName != "" {
		fmt.Fprintf(&out, "name=%s;", safeName)
	}
	out.WriteByte(':')
	out.WriteString(b64)
	out.WriteByte(0x07)
	return out.Bytes()
}

func sanitizeFileName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}
	var b strings.Builder
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '.', r == '-', r == '_':
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	return b.String()
}

// EncodeSixel encodes PNG/JPEG/GIF bytes as a DEC Sixel image scaled with
// nearest-neighbour sampling to width x height pixels. It uses a fixed
// 6x6x6 (216-color) palette so the encoder has no external dependencies.
func EncodeSixel(data []byte, width, height int) ([]byte, error) {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if width <= 0 || height <= 0 {
		width = img.Bounds().Dx()
		height = img.Bounds().Dy()
	}
	if width <= 0 || height <= 0 {
		return nil, fmt.Errorf("sixel: empty image")
	}
	// Guard against accidental huge allocations from a bad caller.
	if width > 4096 {
		width = 4096
	}
	if height > 4096 {
		height = 4096
	}
	levels := [6]int{0, 51, 102, 153, 204, 255}
	quant := func(v uint32) int {
		x := int(v >> 8)
		return (x*5 + 127) / 255
	}
	pix := make([]byte, width*height)
	src := img.Bounds()
	for y := 0; y < height; y++ {
		sy := src.Min.Y + y*src.Dy()/height
		for x := 0; x < width; x++ {
			sx := src.Min.X + x*src.Dx()/width
			r, g, b, _ := img.At(sx, sy).RGBA()
			pix[y*width+x] = byte(quant(r)*36 + quant(g)*6 + quant(b))
		}
	}
	var out bytes.Buffer
	out.WriteString("\x1bPq")
	fmt.Fprintf(&out, "\"1;1;%d;%d", width, height)
	for idx := 0; idx < 216; idx++ {
		r := levels[(idx/36)%6]
		g := levels[(idx/6)%6]
		b := levels[idx%6]
		fmt.Fprintf(&out, "#%d;2;%d;%d;%d", idx, r*100/255, g*100/255, b*100/255)
	}
	for y0 := 0; y0 < height; y0 += 6 {
		var used [216]bool
		for y := y0; y < y0+6 && y < height; y++ {
			for x := 0; x < width; x++ {
				used[pix[y*width+x]] = true
			}
		}
		first := true
		for c := 0; c < 216; c++ {
			if !used[c] {
				continue
			}
			if !first {
				out.WriteByte('$')
			}
			first = false
			fmt.Fprintf(&out, "#%d", c)
			writeSixelRun(&out, c, pix, width, height, y0)
		}
		out.WriteByte('-')
	}
	out.WriteString("\x1b\\")
	return out.Bytes(), nil
}

func writeSixelRun(out *bytes.Buffer, color int, pix []byte, width, height, y0 int) {
	runChar := byte(0)
	runLen := 0
	flush := func() {
		if runLen == 0 {
			return
		}
		if runLen > 3 {
			fmt.Fprintf(out, "!%d%c", runLen, runChar)
		} else {
			for i := 0; i < runLen; i++ {
				out.WriteByte(runChar)
			}
		}
	}
	for x := 0; x < width; x++ {
		var bits byte
		for row := 0; row < 6; row++ {
			y := y0 + row
			if y < height && int(pix[y*width+x]) == color {
				bits |= 1 << uint(row)
			}
		}
		ch := 63 + bits
		if ch == runChar {
			runLen++
			continue
		}
		flush()
		runChar = ch
		runLen = 1
	}
	flush()
}
