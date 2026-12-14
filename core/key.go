package core

import "strings"

type Mods uint8

const (
	ModShift Mods = 1 << iota
	ModCtrl
	ModAlt
)

type Key uint8

const (
	KeyRune Key = iota
	KeyEnter
	KeyEsc
	KeyTab
	KeyBacktab
	KeyBackspace
	KeyDelete
	KeyInsert
	KeyUp
	KeyDown
	KeyLeft
	KeyRight
	KeyHome
	KeyEnd
	KeyPgUp
	KeyPgDn
	KeySpace
)

type KeyEvent struct {
	Key   Key
	Rune  rune
	Mods  Mods
	Paste bool
}

func (e KeyEvent) IsText() bool {
	return e.Key == KeyRune && e.Rune > 0 && e.Mods&(ModCtrl|ModAlt) == 0
}

var keyNames = map[Key]string{
	KeyEnter:     "enter",
	KeyEsc:       "esc",
	KeyTab:       "tab",
	KeyBacktab:   "shift+tab",
	KeyBackspace: "backspace",
	KeyDelete:    "delete",
	KeyInsert:    "insert",
	KeyUp:        "up",
	KeyDown:      "down",
	KeyLeft:      "left",
	KeyRight:     "right",
	KeyHome:      "home",
	KeyEnd:       "end",
	KeyPgUp:      "pgup",
	KeyPgDn:      "pgdn",
	KeySpace:     "space",
}

func (e KeyEvent) String() string {
	if e.Paste {
		return "paste"
	}
	base := ""
	if e.Key == KeyRune {
		r := e.Rune
		if r >= 'A' && r <= 'Z' {
			r = r - 'A' + 'a'
			return "shift+" + prefix(e.Mods&^ModShift) + string(r)
		}
		if r == ' ' {
			base = "space"
		} else {
			base = string(r)
		}
	} else {
		base = keyNames[e.Key]
	}
	if base == "" {
		return ""
	}
	return prefix(e.Mods) + base
}

func prefix(m Mods) string {
	var parts []string
	if m&ModCtrl != 0 {
		parts = append(parts, "ctrl")
	}
	if m&ModAlt != 0 {
		parts = append(parts, "alt")
	}
	if m&ModShift != 0 {
		parts = append(parts, "shift")
	}
	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, "+") + "+"
}
