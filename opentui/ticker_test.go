package opentui

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/topcheer/go-opentui/widgets"
)

func TestAddTickerDrivesSpinnerAndStops(t *testing.T) {
	sim := tcell.NewSimulationScreen("UTF-8")
	a := New(Options{Screen: sim})
	sp := widgets.NewSpinner("sp", widgets.SpinnerOptions{Frames: []string{"a", "b", "c"}, Label: "working"})
	a.root.AddChild(sp.Node)

	var ticks atomic.Int32
	stop := a.AddTicker(12*time.Millisecond, func(time.Time) {
		sp.Advance()
		ticks.Add(1)
	})
	done := make(chan error, 1)
	go func() { done <- a.Run() }()
	select {
	case <-a.Ready():
	case <-time.After(2 * time.Second):
		t.Fatal("screen did not become ready")
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && ticks.Load() < 3 {
		time.Sleep(10 * time.Millisecond)
	}
	if ticks.Load() < 3 {
		a.Quit()
		<-done
		t.Fatalf("ticker only fired %d times", ticks.Load())
	}
	if frame, n := spinnerPosted(t, a, sp, &ticks); frame != int(n%3) {
		a.Quit()
		<-done
		t.Fatalf("spinner frame %d does not match %d ticks", frame, n)
	}
	stop()
	stop() // idempotent
	time.Sleep(30 * time.Millisecond)
	settled := ticks.Load()
	time.Sleep(60 * time.Millisecond)
	if got := ticks.Load(); got != settled {
		a.Quit()
		<-done
		t.Fatalf("ticker kept firing after stop: %d -> %d", settled, got)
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

func spinnerPosted(t *testing.T, a *App, sp *widgets.Spinner, ticks *atomic.Int32) (int, int32) {
	t.Helper()
	type snapshot struct {
		frame int
		ticks int32
	}
	ch := make(chan snapshot, 1)
	a.Post(func() { ch <- snapshot{frame: sp.Frame(), ticks: ticks.Load()} })
	select {
	case v := <-ch:
		return v.frame, v.ticks
	case <-time.After(time.Second):
		t.Fatal("post timed out")
		return 0, 0
	}
}
