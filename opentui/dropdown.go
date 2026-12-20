package opentui

import (
	"github.com/topcheer/go-opentui/core"
	"github.com/topcheer/go-opentui/widgets"
)

// ShowDropdown opens d anchored to anchor's current bounds and pushes it as
// the top modal layer with the list focused. Esc, Tab and outside clicks close
// it through the layer's Close hook; the panel re-anchors itself on every
// layout pass, so a resize while open keeps it attached to the anchor.
func (a *App) ShowDropdown(d *widgets.Dropdown, anchor *core.Node) *Layer {
	if d == nil {
		return nil
	}
	w, h := a.Size()
	d.Open(anchor, w, h)
	return a.PushLayer(d.Root, LayerOptions{Focus: d.Select.Node, Close: d.Close})
}
