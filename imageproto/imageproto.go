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
	"image/draw"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"os/exec"
	"sort"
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
	// KittyPlace is set when the terminal implements Kitty's display-again
	// (a=p) and delete-by-id (d=i) actions, so a frame that only moved an
	// image re-places it instead of re-sending its bytes. Terminals with a
	// partial Kitty implementation (Warp) keep re-transmitting.
	KittyPlace bool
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
	// tmux 3.3+ keeps allow-passthrough as a window option; `show-options
	// -pv` prints nothing for a window-level value on tmux 3.8, so the
	// effective value for the current window is probed as well.
	for _, args := range [][]string{
		{"show-options", "-gv", "allow-passthrough"},
		{"show-options", "-pv", "allow-passthrough"},
		{"show-options", "-v", "allow-passthrough"},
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
			return Plan{Protocol: p, TmuxPassthrough: true, KittyPlace: p == Kitty && kittyPlacesByID(tmux.ClientTerm, getenv)}
		}
		return Plan{Protocol: HalfBlock}
	}
	if hasOverride {
		if override.Native() {
			return Plan{Protocol: override, KittyPlace: override == Kitty && kittyPlacesByID("", getenv)}
		}
		return Plan{Protocol: HalfBlock}
	}
	p := protocolForEnv(getenv)
	return Plan{Protocol: p, KittyPlace: p == Kitty && kittyPlacesByID("", getenv)}
}

// kittyPlacesByID reports whether the terminal is known to implement the
// Kitty graphics actions a=p (display again) and d=i (delete by id): kitty,
// Ghostty and WezTerm do; Warp renders Kitty images but is not listed here.
func kittyPlacesByID(term string, getenv func(string) string) bool {
	if protocolForTerm(term) == Kitty {
		return true
	}
	if getenv == nil {
		return false
	}
	if getenv("KITTY_WINDOW_ID") != "" || getenv("GHOSTTY_RESOURCES_DIR") != "" ||
		getenv("WEZTERM_PANE") != "" || getenv("WEZTERM_EXECUTABLE") != "" {
		return true
	}
	for _, key := range []string{"TERM", "TERM_PROGRAM", "LC_TERMINAL"} {
		v := strings.ToLower(strings.TrimSpace(getenv(key)))
		if strings.Contains(v, "kitty") || strings.Contains(v, "ghostty") || strings.Contains(v, "wezterm") {
			return true
		}
	}
	return false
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

// PlaceKitty re-displays an image the terminal already holds under id,
// sized cols x rows cells, without re-sending its data: what a frame that
// only moved the image needs.
func PlaceKitty(cols, rows int, id uint32) []byte {
	return []byte(fmt.Sprintf("\x1b_Ga=p,i=%d,p=1,c=%d,r=%d;\x1b\\", id, cols, rows))
}

// DeleteKitty removes one image and all its placements from the terminal.
func DeleteKitty(id uint32) []byte {
	return []byte(fmt.Sprintf("\x1b_Ga=d,d=i,i=%d;\x1b\\", id))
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

// FitCells returns the centred cell rectangle (x, y, cols, rows) that fits
// the image decoded from data inside bounds while preserving aspect ratio,
// using the terminal's cell pixel dimensions. Invalid or undecodable data
// returns the original bounds unchanged.
func FitCells(data []byte, x, y, boundsW, boundsH, cellW, cellH int) (int, int, int, int) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 {
		return x, y, boundsW, boundsH
	}
	return FitCellsDims(cfg.Width, cfg.Height, x, y, boundsW, boundsH, cellW, cellH)
}

// FitCellsDims is FitCells for a caller that already knows the image's
// pixel size, so a frame does not parse the header again.
func FitCellsDims(imgW, imgH, x, y, boundsW, boundsH, cellW, cellH int) (int, int, int, int) {
	if boundsW <= 0 || boundsH <= 0 {
		return x, y, boundsW, boundsH
	}
	if cellW <= 0 {
		cellW = 8
	}
	if cellH <= 0 {
		cellH = 16
	}
	if imgW <= 0 || imgH <= 0 {
		return x, y, boundsW, boundsH
	}
	availW := float64(boundsW * cellW)
	availH := float64(boundsH * cellH)
	srcAspect := float64(imgW) / float64(imgH)
	availAspect := availW / availH
	wPx, hPx := availW, availH
	if srcAspect > availAspect {
		hPx = wPx / srcAspect
	} else {
		wPx = hPx * srcAspect
	}
	cols := int(math.Round(wPx / float64(cellW)))
	rows := int(math.Round(hPx / float64(cellH)))
	if cols < 1 {
		cols = 1
	}
	if rows < 1 {
		rows = 1
	}
	if cols > boundsW {
		cols = boundsW
	}
	if rows > boundsH {
		rows = boundsH
	}
	return x + (boundsW-cols)/2, y + (boundsH-rows)/2, cols, rows
}

// EncodeSixel encodes PNG/JPEG/GIF bytes as a DEC Sixel image scaled with
// bilinear sampling to width x height pixels. Colours are quantised with an
// adaptive median-cut palette of at most 256 colours.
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
	if width > 4096 {
		width = 4096
	}
	if height > 4096 {
		height = 4096
	}
	srcBounds := img.Bounds()
	sw, sh := srcBounds.Dx(), srcBounds.Dy()
	if sw <= 0 || sh <= 0 {
		return nil, fmt.Errorf("sixel: empty image")
	}
	rgba := image.NewRGBA(image.Rect(0, 0, sw, sh))
	draw.Draw(rgba, rgba.Bounds(), img, srcBounds.Min, draw.Src)

	pixels := make([]uint32, width*height)
	for y := 0; y < height; y++ {
		fy := (float64(y)+0.5)*float64(sh)/float64(height) - 0.5
		for x := 0; x < width; x++ {
			fx := (float64(x)+0.5)*float64(sw)/float64(width) - 0.5
			r, g, b := sampleBilinear(rgba, sw, sh, fx, fy)
			pixels[y*width+x] = uint32(r)<<16 | uint32(g)<<8 | uint32(b)
		}
	}

	palette := buildSixelPalette(pixels, 256)
	pix := make([]byte, len(pixels))
	cache := make(map[uint32]byte, 1024)
	used := make([]bool, len(palette))
	for i, c := range pixels {
		idx, ok := cache[c]
		if !ok {
			idx = nearestPaletteIndex(c, palette)
			cache[c] = idx
		}
		pix[i] = idx
		used[idx] = true
	}

	var out bytes.Buffer
	out.WriteString("\x1bPq")
	fmt.Fprintf(&out, "\"1;1;%d;%d", width, height)
	for i, c := range palette {
		if !used[i] {
			continue
		}
		fmt.Fprintf(&out, "#%d;2;%d;%d;%d", i, pct(c.r), pct(c.g), pct(c.b))
	}
	for y0 := 0; y0 < height; y0 += 6 {
		bandUsed := make([]bool, len(palette))
		for y := y0; y < y0+6 && y < height; y++ {
			for x := 0; x < width; x++ {
				bandUsed[pix[y*width+x]] = true
			}
		}
		first := true
		for c := 0; c < len(palette); c++ {
			if !bandUsed[c] {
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

type rgb8 struct {
	r, g, b uint8
}

func pct(v uint8) int { return (int(v)*100 + 127) / 255 }

func sampleBilinear(img *image.RGBA, sw, sh int, fx, fy float64) (uint8, uint8, uint8) {
	x0 := int(math.Floor(fx))
	y0 := int(math.Floor(fy))
	tx := fx - float64(x0)
	ty := fy - float64(y0)
	if x0 < 0 {
		x0, tx = 0, 0
	}
	if y0 < 0 {
		y0, ty = 0, 0
	}
	x1, y1 := x0+1, y0+1
	if x0 >= sw-1 {
		x0, x1, tx = sw-1, sw-1, 0
	}
	if y0 >= sh-1 {
		y0, y1, ty = sh-1, sh-1, 0
	}
	at := func(x, y int) (float64, float64, float64) {
		off := y*img.Stride + x*4
		return float64(img.Pix[off]), float64(img.Pix[off+1]), float64(img.Pix[off+2])
	}
	r00, g00, b00 := at(x0, y0)
	r10, g10, b10 := at(x1, y0)
	r01, g01, b01 := at(x0, y1)
	r11, g11, b11 := at(x1, y1)
	lerp := func(a, b, c, d float64) uint8 {
		top := a + (b-a)*tx
		bot := c + (d-c)*tx
		v := top + (bot-top)*ty
		if v < 0 {
			v = 0
		}
		if v > 255 {
			v = 255
		}
		return uint8(math.Round(v))
	}
	return lerp(r00, r10, r01, r11), lerp(g00, g10, g01, g11), lerp(b00, b10, b01, b11)
}

func buildSixelPalette(pixels []uint32, maxColors int) []rgb8 {
	if len(pixels) == 0 || maxColors <= 0 {
		return []rgb8{{}}
	}
	if maxColors > 256 {
		maxColors = 256
	}
	step := 1
	if len(pixels) > 8192 {
		step = len(pixels)/8192 + 1
	}
	sample := make([]rgb8, 0, min(len(pixels), 8192))
	uniq := make(map[uint32]struct{}, 256)
	for i := 0; i < len(pixels); i += step {
		c := pixels[i]
		sample = append(sample, rgb8{uint8(c >> 16), uint8(c >> 8), uint8(c)})
		uniq[c] = struct{}{}
	}
	if len(uniq) <= maxColors {
		keys := make([]uint32, 0, len(uniq))
		for k := range uniq {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
		pal := make([]rgb8, len(keys))
		for i, k := range keys {
			pal[i] = rgb8{uint8(k >> 16), uint8(k >> 8), uint8(k)}
		}
		return pal
	}
	type box struct{ colors []rgb8 }
	boxes := []box{{colors: sample}}
	for len(boxes) < maxColors {
		bestIdx, bestScore, bestChannel := -1, 0, 0
		for bi, b := range boxes {
			if len(b.colors) < 2 {
				continue
			}
			minC := [3]int{255, 255, 255}
			maxC := [3]int{0, 0, 0}
			for _, c := range b.colors {
				vals := [3]int{int(c.r), int(c.g), int(c.b)}
				for ch := 0; ch < 3; ch++ {
					if vals[ch] < minC[ch] {
						minC[ch] = vals[ch]
					}
					if vals[ch] > maxC[ch] {
						maxC[ch] = vals[ch]
					}
				}
			}
			ch, rng := 0, maxC[0]-minC[0]
			for k := 1; k < 3; k++ {
				if d := maxC[k] - minC[k]; d > rng {
					ch, rng = k, d
				}
			}
			score := rng * len(b.colors)
			if rng > 0 && score > bestScore {
				bestIdx, bestScore, bestChannel = bi, score, ch
			}
		}
		if bestIdx < 0 {
			break
		}
		colors := boxes[bestIdx].colors
		sort.Slice(colors, func(i, j int) bool {
			switch bestChannel {
			case 0:
				return colors[i].r < colors[j].r
			case 1:
				return colors[i].g < colors[j].g
			default:
				return colors[i].b < colors[j].b
			}
		})
		mid := len(colors) / 2
		left := append([]rgb8(nil), colors[:mid]...)
		right := append([]rgb8(nil), colors[mid:]...)
		boxes[bestIdx] = box{colors: left}
		boxes = append(boxes, box{colors: right})
	}
	pal := make([]rgb8, len(boxes))
	for i, b := range boxes {
		var sr, sg, sb int
		for _, c := range b.colors {
			sr += int(c.r)
			sg += int(c.g)
			sb += int(c.b)
		}
		n := len(b.colors)
		if n == 0 {
			continue
		}
		pal[i] = rgb8{uint8(sr / n), uint8(sg / n), uint8(sb / n)}
	}
	return pal
}

func nearestPaletteIndex(c uint32, pal []rgb8) byte {
	r, g, b := int(c>>16), int((c>>8)&0xff), int(c&0xff)
	best, bestDist := 0, int(^uint(0)>>1)
	for i, p := range pal {
		dr, dg, db := r-int(p.r), g-int(p.g), b-int(p.b)
		d := dr*dr + dg*dg + db*db
		if d < bestDist {
			best, bestDist = i, d
			if d == 0 {
				break
			}
		}
	}
	return byte(best)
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
