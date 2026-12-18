package opentui

import (
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/topcheer/go-opentui/core"
)

func TestConvertKeyMarksPasteForEnter(t *testing.T) {
	ev := tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone)
	got := convertKey(ev, true)
	if got.Key != core.KeyEnter || !got.Paste {
		t.Fatalf("convertKey(paste enter) = %+v, want KeyEnter with Paste=true", got)
	}
	got = convertKey(ev, false)
	if got.Key != core.KeyEnter || got.Paste {
		t.Fatalf("convertKey(enter) = %+v, want Paste=false", got)
	}
}
