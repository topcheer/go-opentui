package main

import (
	"flag"
	"testing"

	"github.com/topcheer/go-opentui/opentui"
	"github.com/topcheer/go-opentui/snapshot"
)

var update = flag.Bool("update", false, "update golden snapshot files")

func TestStorybookGoldens(t *testing.T) {
	fixtures := newFixtures()
	if len(fixtures) < 5 {
		t.Fatalf("expected at least 5 fixtures, got %d", len(fixtures))
	}
	for i, fx := range fixtures {
		i, fx := i, fx
		t.Run(fx.ID, func(t *testing.T) {
			frame, err := snapshot.Capture(72, 24, func(app *opentui.App) {
				buildStory(app, i)
			})
			if err != nil {
				t.Fatal(err)
			}
			snapshot.Assert(t, fx.ID, frame, *update)
		})
	}
}
