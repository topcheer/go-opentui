package opentui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/topcheer/go-opentui/core"
)

func convertKey(ev *tcell.EventKey, pasting bool) core.KeyEvent {
	k := core.KeyEvent{}
	mods := core.Mods(0)
	if ev.Modifiers()&tcell.ModCtrl != 0 {
		mods |= core.ModCtrl
	}
	if ev.Modifiers()&tcell.ModAlt != 0 {
		mods |= core.ModAlt
	}
	if ev.Modifiers()&tcell.ModShift != 0 {
		mods |= core.ModShift
	}
	switch ev.Key() {
	case tcell.KeyRune:
		k.Key = core.KeyRune
		k.Rune = ev.Rune()
	case tcell.KeyEnter:
		k.Key = core.KeyEnter
	case tcell.KeyEsc, tcell.KeyCtrlLeftSq:
		k.Key = core.KeyEsc
	case tcell.KeyTab:
		k.Key = core.KeyTab
	case tcell.KeyBacktab:
		k.Key = core.KeyBacktab
	case tcell.KeyBackspace, tcell.KeyBackspace2:
		k.Key = core.KeyBackspace
	case tcell.KeyDelete:
		k.Key = core.KeyDelete
	case tcell.KeyInsert:
		k.Key = core.KeyInsert
	case tcell.KeyUp:
		k.Key = core.KeyUp
	case tcell.KeyDown:
		k.Key = core.KeyDown
	case tcell.KeyLeft:
		k.Key = core.KeyLeft
	case tcell.KeyRight:
		k.Key = core.KeyRight
	case tcell.KeyHome:
		k.Key = core.KeyHome
	case tcell.KeyEnd:
		k.Key = core.KeyEnd
	case tcell.KeyPgUp:
		k.Key = core.KeyPgUp
	case tcell.KeyPgDn:
		k.Key = core.KeyPgDn
	case tcell.KeyCtrlSpace:
		k.Key = core.KeySpace
		mods |= core.ModCtrl
	default:
		if ev.Key() >= tcell.KeyCtrlA && ev.Key() <= tcell.KeyCtrlZ {
			k.Key = core.KeyRune
			k.Rune = rune('a' + (ev.Key() - tcell.KeyCtrlA))
			mods |= core.ModCtrl
		} else {
			return core.KeyEvent{}
		}
	}
	k.Mods = mods
	// During bracketed paste every key belongs to the pasted text, not to
	// the widget's command layer. In particular tcell reports a pasted newline
	// as KeyEnter; without this flag Textarea would submit instead of inserting
	// the newline.
	k.Paste = pasting
	return k
}

func toTcellStyle(st core.Style, link string) tcell.Style {
	out := tcell.StyleDefault
	if !st.Fg.IsDefault() {
		out = out.Foreground(toTcellColor(st.Fg))
	}
	if !st.Bg.IsDefault() {
		out = out.Background(toTcellColor(st.Bg))
	}
	out = out.Bold(st.Bold).Dim(st.Dim).Italic(st.Italic).Reverse(st.Reverse)
	if st.Underline {
		out = out.Underline(true)
	}
	if link != "" {
		out = out.Url(link).UrlId(link)
	}
	return out
}

func toTcellColor(c core.Color) tcell.Color {
	if c.IsDefault() {
		return tcell.ColorDefault
	}
	if c.Indexed {
		return tcell.PaletteColor(c.Index)
	}
	return tcell.NewRGBColor(int32(c.R), int32(c.G), int32(c.B))
}
