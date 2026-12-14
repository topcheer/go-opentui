package core

type EventType uint8

const (
	EventMouse EventType = iota
	EventKey
	EventPaste
	EventFocus
)

type MouseAction uint8

const (
	MouseDown MouseAction = iota
	MouseUp
	MouseMove
	MouseScroll
	MouseEnter
	MouseLeave
	MouseClick
	MouseDoubleClick
)

type Button uint8

const (
	ButtonNone Button = iota
	ButtonLeft
	ButtonRight
	ButtonMiddle
	WheelUp
	WheelDown
	WheelLeft
	WheelRight
)

type ButtonMask uint8

const (
	MaskLeft ButtonMask = 1 << iota
	MaskRight
	MaskMiddle
)

type MouseEvent struct {
	Action     MouseAction
	X          int
	Y          int
	Button     Button
	Buttons    ButtonMask
	Scroll     int
	Mods       Mods
	ClickCount int
	Target     *Node
}

type Event struct {
	Type  EventType
	Mouse MouseEvent
	Key   KeyEvent
	Focus bool
	stop  bool
}

func (e *Event) Stop() {
	e.stop = true
}

func (e *Event) Stopped() bool {
	return e.stop
}
