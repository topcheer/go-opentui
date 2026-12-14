package core

type Color struct {
	Set     bool
	Indexed bool
	Index   int
	R       uint8
	G       uint8
	B       uint8
}

var ColorDefault = Color{}

func (c Color) IsDefault() bool {
	return !c.Set
}

func RGB(r, g, b uint8) Color {
	return Color{Set: true, R: r, G: g, B: b}
}

func Hex(v uint32) Color {
	return Color{
		Set: true,
		R:   uint8(v >> 16),
		G:   uint8(v >> 8),
		B:   uint8(v),
	}
}

func Palette(index int) Color {
	return Color{Set: true, Indexed: true, Index: index}
}

type Style struct {
	Fg        Color
	Bg        Color
	Bold      bool
	Dim       bool
	Italic    bool
	Underline bool
	Reverse   bool
}

func (s Style) Foreground(c Color) Style {
	s.Fg = c
	return s
}

func (s Style) Background(c Color) Style {
	s.Bg = c
	return s
}
