package send

import (
	"time"

	"gioui.org/layout"
	"github.com/xmhrnx/giode/v2/ui/components/kit"
)

const slideDuration = 310 * time.Millisecond

// Retarget from the visible geometry, even during a rapid reversal.
type sendTransition struct {
	target, preview                     method
	start                               time.Time
	split, devices, options             float32
	fromSplit, fromDevices, fromOptions float32
	switching                           bool
}

func (t *sendTransition) selectMethod(m method, now time.Time) {
	t.start = now
	t.target = m
	t.switching = m != nearby && t.preview != m && t.split > 0
	if !t.switching && m != nearby {
		t.preview = m
	}
	t.fromSplit, t.fromDevices, t.fromOptions = t.split, t.devices, t.options
}

func blend(a, b, progress float32) float32 {
	x := min(float32(1), max(float32(0), progress))
	return a + (b-a)*x*x*(3-2*x)
}

func (t *sendTransition) advance(gtx layout.Context) {
	if t.at(gtx.Now) {
		kit.RequestFrame(gtx)
	}
}

// at returns whether another frame is needed. Switch remote modes at
// zero opacity so a code is never shown alongside the wrong options.
func (t *sendTransition) at(now time.Time) bool {
	if t.start.IsZero() {
		t.devices = 1
		return false
	}
	p := float32(now.Sub(t.start)) / float32(slideDuration)
	switch {
	case t.target == nearby:
		t.options = blend(t.fromOptions, 0, p*1.7)
		t.split = blend(t.fromSplit, 0, p*1.3)
		t.devices = blend(t.fromDevices, 1, (p-.3)/.7)
	case t.switching:
		t.devices = blend(t.fromDevices, 0, p*2)
		if p < .4 {
			t.split = blend(t.fromSplit, 0, p/.4)
			t.options = blend(t.fromOptions, 0, p/.4)
		} else {
			t.preview = t.target
			t.split = blend(0, 1, (p-.4)/.6)
			t.options = blend(0, 1, (p-.5)/.5)
		}
	default:
		t.devices = blend(t.fromDevices, 0, p*1.7)
		t.split = blend(t.fromSplit, 1, (p-.2)/.8)
		t.options = blend(t.fromOptions, 1, (p-.35)/.65)
	}
	return p < 1
}
