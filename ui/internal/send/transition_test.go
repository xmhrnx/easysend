package send

import (
	"testing"
	"time"
)

func TestTransitionReversal(t *testing.T) {
	now := time.Unix(100, 0)
	var tr sendTransition
	if tr.at(now) || tr.devices != 1 {
		t.Fatal("nearby should start visible and idle")
	}
	tr.selectMethod(browser, now)
	now = now.Add(slideDuration / 2)
	if !tr.at(now) || tr.split <= 0 || tr.split >= 1 || tr.devices >= 1 {
		t.Fatal("missing intermediate state")
	}
	before := tr.split
	tr.selectMethod(nearby, now)
	tr.at(now)
	if tr.split != before {
		t.Error("reversing caused a jump")
	}
	if tr.at(now.Add(slideDuration)) || tr.split != 0 || tr.devices != 1 || tr.options != 0 {
		t.Fatal("nearby did not settle")
	}
}

func TestRemoteModeChange(t *testing.T) {
	now := time.Unix(100, 0)
	tr := sendTransition{devices: 1}
	tr.selectMethod(internet, now)
	now = now.Add(slideDuration)
	tr.at(now)
	for _, m := range []method{browser, internet} {
		tr.selectMethod(m, now)
		for step := range 5 {
			if tr.at(now.Add(time.Duration(step)*slideDuration/4)) || tr.split != 1 || tr.devices != 0 || tr.options != 1 || tr.preview != m {
				t.Fatalf("mode %d moved at step %d: %+v", m, step, tr)
			}
		}
		now = now.Add(slideDuration)
	}
}

func TestRemoteModeChangeDuringSlide(t *testing.T) {
	now := time.Unix(100, 0)
	tr := sendTransition{devices: 1}
	tr.selectMethod(browser, now)
	tr.at(now.Add(slideDuration / 2))
	uninterrupted := tr
	tr.selectMethod(internet, now.Add(slideDuration/2))
	for _, elapsed := range []time.Duration{slideDuration / 2, 3 * slideDuration / 4, slideDuration} {
		moving := uninterrupted.at(now.Add(elapsed))
		if tr.at(now.Add(elapsed)) != moving || tr.preview != internet || tr.split != uninterrupted.split ||
			tr.devices != uninterrupted.devices || tr.options != uninterrupted.options {
			t.Fatalf("switching tabs changed the slide at %s: %+v", elapsed, tr)
		}
	}
}
