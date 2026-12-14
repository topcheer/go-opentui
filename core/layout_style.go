package core

type Unit uint8

const (
	UnitAuto Unit = iota
	UnitPoints
	UnitPercent
)

type Dimension struct {
	Unit  Unit
	Value float64
}

func Auto() Dimension {
	return Dimension{Unit: UnitAuto}
}

func Px(v int) Dimension {
	return Dimension{Unit: UnitPoints, Value: float64(v)}
}

func Percent(v float64) Dimension {
	return Dimension{Unit: UnitPercent, Value: v}
}

type Direction uint8

const (
	Column Direction = iota
	Row
)

type Justify uint8

const (
	JustifyStart Justify = iota
	JustifyEnd
	JustifyCenter
	JustifySpaceBetween
	JustifySpaceAround
	JustifySpaceEvenly
)

type Align uint8

const (
	AlignAuto Align = iota
	AlignStart
	AlignEnd
	AlignCenter
	AlignStretch
)

type Position uint8

const (
	PositionRelative Position = iota
	PositionAbsolute
)

type LayoutStyle struct {
	Direction  Direction
	Justify    Justify
	AlignItems Align
	AlignSelf  Align
	Gap        int
	Padding    Insets
	Margin     Insets
	Width      Dimension
	Height     Dimension
	MinWidth   Dimension
	MinHeight  Dimension
	MaxWidth   Dimension
	MaxHeight  Dimension
	FlexGrow   float64
	FlexShrink float64
	FlexBasis  Dimension
	Position   Position
	Top        Dimension
	Right      Dimension
	Bottom     Dimension
	Left       Dimension
}

func DefaultLayoutStyle() LayoutStyle {
	return LayoutStyle{
		Direction:  Column,
		Justify:    JustifyStart,
		AlignItems: AlignStretch,
		AlignSelf:  AlignAuto,
		FlexShrink: 1,
		Position:   PositionRelative,
		Width:      Auto(),
		Height:     Auto(),
		MinWidth:   Auto(),
		MinHeight:  Auto(),
		MaxWidth:   Auto(),
		MaxHeight:  Auto(),
		FlexBasis:  Auto(),
		Top:        Auto(),
		Right:      Auto(),
		Bottom:     Auto(),
		Left:       Auto(),
	}
}
