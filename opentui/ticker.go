package opentui

import (
	"sort"
	"sync"
	"time"
)

type animTicker struct {
	id       uint64
	interval time.Duration
	next     time.Time
	fn       func(time.Time)
}

// AddTicker registers fn to run on the App run-loop goroutine at interval. It
// returns an idempotent stop function. Tickers only request a render when the
// callback marks a node dirty (or calls RequestRender), so an idle ticker never
// renders frames by itself. Callbacks should be quick and must not block.
//
// Registering before Run is fine; the timer is armed when the loop starts.
// Interval values <= 0 are clamped to 50ms.
func (a *App) AddTicker(interval time.Duration, fn func(time.Time)) func() {
	if fn == nil {
		return func() {}
	}
	if interval <= 0 {
		interval = 50 * time.Millisecond
	}
	a.animMu.Lock()
	if a.anims == nil {
		a.anims = make(map[uint64]*animTicker)
	}
	a.nextAnimID++
	id := a.nextAnimID
	a.anims[id] = &animTicker{
		id:       id,
		interval: interval,
		next:     time.Now().Add(interval),
		fn:       fn,
	}
	a.animMu.Unlock()
	a.wakeAnim()
	var once sync.Once
	return func() {
		once.Do(func() {
			a.animMu.Lock()
			delete(a.anims, id)
			a.animMu.Unlock()
			a.wakeAnim()
		})
	}
}

func (a *App) wakeAnim() {
	if a.animCh == nil {
		return
	}
	select {
	case a.animCh <- struct{}{}:
	default:
	}
}

func (a *App) nextAnimDelay() (time.Duration, bool) {
	a.animMu.Lock()
	defer a.animMu.Unlock()
	if len(a.anims) == 0 {
		return 0, false
	}
	var earliest time.Time
	for _, t := range a.anims {
		if earliest.IsZero() || t.next.Before(earliest) {
			earliest = t.next
		}
	}
	d := time.Until(earliest)
	if d < 0 {
		d = 0
	}
	return d, true
}

func (a *App) runDueTickers(now time.Time) {
	a.animMu.Lock()
	var due []*animTicker
	for _, t := range a.anims {
		if now.Before(t.next) {
			continue
		}
		due = append(due, &animTicker{id: t.id, interval: t.interval, fn: t.fn})
		next := t.next.Add(t.interval)
		if !next.After(now) {
			next = now.Add(t.interval)
		}
		t.next = next
	}
	a.animMu.Unlock()
	if len(due) == 0 {
		return
	}
	sort.Slice(due, func(i, j int) bool { return due[i].id < due[j].id })
	for _, t := range due {
		t.fn(now)
	}
}
