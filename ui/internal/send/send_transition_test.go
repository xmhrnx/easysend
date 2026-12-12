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
	for _, m := range []method{browser, internet, browser} {
		tr.selectMethod(m, now)
		now = now.Add(slideDuration)
		if tr.at(now) || tr.split != 1 || tr.devices != 0 || tr.options != 1 || tr.preview != m {
			t.Fatalf("mode %d did not settle: %+v", m, tr)
		}
	}
}
