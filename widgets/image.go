package widgets

import "github.com/topcheer/go-opentui/core"

// ImageOptions configures an Image node.
type ImageOptions struct {
	// Data is the encoded image (PNG/JPEG/WebP bytes) passed to native
	// terminal protocols. When empty, Alt is rendered as text.
	Data []byte
	Fit  core.ImageFit
	Alt  string
	// Style is used for the Alt placeholder text.
	Style core.Style
}

// Image is a native-image leaf. During Draw it records its bounds and payload
// on the DrawContext; App flushes those records after screen.Show() using the
// detected terminal protocol. The node does not draw pixels into the cell
// buffer itself, so callers that need a universal fallback should use their
// own half-block renderer when no native protocol is available.
type Image struct {
	Node  *core.Node
	Data  []byte
	Fit   core.ImageFit
	Alt   string
	Style core.Style
}

// NewImage creates an Image node. The caller is responsible for sizing it.
func NewImage(id string, opts ImageOptions) *Image {
	img := &Image{
		Data:  opts.Data,
		Fit:   opts.Fit,
		Alt:   opts.Alt,
		Style: opts.Style,
	}
	node := core.NewNode(id)
	img.Node = node
	node.DrawFunc = func(n *core.Node, ctx *core.DrawContext) {
		if len(img.Data) == 0 {
			if img.Alt != "" {
				ctx.Text(n.Bounds.X, n.Bounds.Y, img.Alt, img.Style, "")
			}
			return
		}
		if ctx.Images != nil {
			*ctx.Images = append(*ctx.Images, core.ImageDraw{
				ID:     n.ID,
				Bounds: n.Bounds,
				Data:   img.Data,
				Alt:    img.Alt,
				Fit:    img.Fit,
			})
		}
	}
	return img
}

// SetData replaces the encoded image payload and marks the node dirty.
func (i *Image) SetData(data []byte) {
	if i == nil || i.Node == nil {
		return
	}
	i.Data = data
	i.Node.MarkDirty()
}
