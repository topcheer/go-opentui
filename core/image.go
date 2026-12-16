package core

// ImageFit describes how an image scales inside its node rectangle.
type ImageFit int

const (
	// ImageFitContain preserves aspect ratio and fits inside the rectangle.
	ImageFitContain ImageFit = iota
	// ImageFitCover preserves aspect ratio and fills the rectangle.
	ImageFitCover
	// ImageFitFill stretches the image to the rectangle.
	ImageFitFill
)

// ImageDraw is recorded during a render pass by widgets.Image. App flushes
// the collected draws to native terminal protocols after the cell screen has
// been shown.
type ImageDraw struct {
	ID     string
	Bounds Rect
	Data   []byte
	Alt    string
	Fit    ImageFit
}
