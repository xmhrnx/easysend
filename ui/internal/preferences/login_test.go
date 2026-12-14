package preferences

import (
	"sync/atomic"
	"testing"
	"testing/synctest"

	"github.com/xmhrnx/giode/v2/ui/components/toggle"
)

func TestLoginChecksOnlyOnEntryAndRefocus(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var reads atomic.Int32
		posted := make(chan func(), 1)
		l := &loginSwitch{
			Switch: toggle.New(""),
			read:   func() bool { return reads.Add(1)%2 == 1 },
			post:   func(fn func()) { posted <- fn },
		}
		frames := func(visible, focused bool, want int32) {
			t.Helper()
			for range 240 {
				l.update(visible, focused)
			}
			synctest.Wait()
			if n := reads.Load(); n != want {
				t.Fatalf("visible=%t focused=%t: got %d reads, want %d", visible, focused, n, want)
			}
			if len(posted) > 0 {
				(<-posted)()
			}
			if l.Checked() != (want%2 == 1) {
				t.Fatal("switch does not reflect the latest system value")
			}
		}
		frames(false, true, 0)
		frames(true, true, 1)
		frames(true, true, 1)
		frames(true, false, 1)
		frames(true, true, 2)
		frames(false, true, 2)
		frames(true, true, 3)
	})
}

func TestLoginIgnoresLateResult(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		posted := make(chan func(), 2)
		on := false
		l := &loginSwitch{
			Switch: toggle.New(""),
			read:   func() bool { return on },
			post:   func(fn func()) { posted <- fn },
		}
		l.update(true, true)
		old := <-posted
		l.Toggle()
		if l.Checked() {
			t.Fatal("switch accepted input before its initial status arrived")
		}
		on = true
		l.update(false, true)
		l.update(true, true)
		(<-posted)()
		old()
		if !l.Checked() {
			t.Fatal("stale result overwrote the current login status")
		}
		l.Toggle()
		if l.Checked() {
			t.Fatal("switch remained disabled after refresh")
		}
	})
}
