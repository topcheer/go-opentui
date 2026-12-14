package opentui

import (
	"testing"

	"github.com/topcheer/go-opentui/core"
)

func TestRenderSkipsCleanLayoutAndRelayoutsOnDirtyOrResize(t *testing.T) {
	sim := newSim(t, 30, 8)
	a := New(Options{Screen: sim})
	rootLayouts := 0
	probe := core.NewNode("probe")
	probe.Style.Height = core.Px(1)
	probe.OnLayoutFunc = func(*core.Node) { rootLayouts++ }
	a.Root().AddChild(probe)

	a.render()
	if rootLayouts != 1 {
		t.Fatalf("first render layouts=%d want 1", rootLayouts)
	}
	a.render()
	if rootLayouts != 1 {
		t.Fatalf("clean render re-ran layout: %d", rootLayouts)
	}
	probe.MarkDirty()
	a.render()
	if rootLayouts != 2 {
		t.Fatalf("dirty render layouts=%d want 2", rootLayouts)
	}
	probe.SetBounds(core.Rect{X: 0, Y: 0, W: 1, H: 1})
	sim.SetSize(40, 10)
	a.render()
	if rootLayouts != 3 {
		t.Fatalf("resize render layouts=%d want 3", rootLayouts)
	}

	overlayLayouts := 0
	layer := core.NewNode("layer")
	layer.Style.Width = core.Percent(100)
	layer.Style.Height = core.Percent(100)
	layer.OnLayoutFunc = func(*core.Node) { overlayLayouts++ }
	a.PushLayer(layer, LayerOptions{})
	a.render()
	if overlayLayouts != 1 {
		t.Fatalf("overlay first layout=%d want 1", overlayLayouts)
	}
	a.render()
	if overlayLayouts != 1 {
		t.Fatalf("clean overlay re-ran layout: %d", overlayLayouts)
	}
	layer.MarkDirty()
	a.render()
	if overlayLayouts != 2 {
		t.Fatalf("dirty overlay layout=%d want 2", overlayLayouts)
	}
}
