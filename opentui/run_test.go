package opentui

import (
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/topcheer/go-opentui/core"
	"github.com/topcheer/go-opentui/widgets"
)

func TestRunLoopMouseClick(t *testing.T) {
	sim := tcell.NewSimulationScreen("UTF-8")
	a := New(Options{Screen: sim, Mouse: true})
	clicked := make(chan struct{}, 1)
	card := widgets.NewCard("card", widgets.CardOptions{
		Style:   core.Style{Bg: core.Palette(236)},
		OnClick: func() { clicked <- struct{}{} },
	})
	card.Node.Style.Width = core.Px(20)
	card.Node.Style.Height = core.Px(2)
	a.root.AddChild(card.Node)

	done := make(chan error, 1)
	go func() { done <- a.Run() }()
	select {
	case <-a.Ready():
	case <-time.After(2 * time.Second):
		t.Fatal("screen did not become ready")
	}

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		_, w, h := sim.GetContents()
		if w >= 20 && h >= 2 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	time.Sleep(80 * time.Millisecond)

	sim.InjectMouse(1, 1, tcell.Button1, 0)
	time.Sleep(20 * time.Millisecond)
	sim.InjectMouse(1, 1, tcell.ButtonNone, 0)

	select {
	case <-clicked:
	case <-time.After(2 * time.Second):
		a.Quit()
		<-done
		t.Fatal("click was not delivered")
	}
	a.Quit()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("run error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("run loop did not stop")
	}
}
