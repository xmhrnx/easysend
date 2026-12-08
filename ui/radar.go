package ui

import (
	"easysend/ui/platform"
	"math"
	"sort"
	"time"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/kit"
	prop "github.com/xmhrnx/giode/v2/ui/styles/properties"
)

const (
	radarRings  = 3
	radarPeriod = 2.6 // seconds for a ring to travel out
	radarPeak   = 0.55
	radarSteps  = 100
	radarFrame  = time.Second / 30
)

// radarShades are the ring colors from invisible to radarPeak: the accent
// mixed into the card's surface, opaque. Translucent strokes blend in
// linear light, where a nearly transparent ring still shows and then
// vanishes at once; an opaque mix fades smoothly into the background.
var radarShades = func() [radarSteps + 1]string {
	var out [radarSteps + 1]string
	for i := range out {
		out[i] = giode.Mix("theme.primary", "theme.surface", radarPeak*float64(i)/radarSteps)
	}
	return out
}()

// radar draws rings expanding from an orb: the "looking for devices" and
// "ready to receive" animation. It sits on a card (theme.surface).
//
// On desktops it moves only while the window has focus: an app left open
// behind other windows draws nothing, where it redrew the whole window at
// the display's rate (180 Hz on some) all day. Focus coming back redraws
// the window, which starts it again.
func (u *UI) radar(size int, iconName string) giode.Element {
	animate := !platform.IsDesktop || u.app.Focused()
	rings := giode.Canvas(giode.Styles{Width: prop.Width(size), Height: prop.Height(size)}, func(p *giode.Painter) {
		c := p.Width() / 2
		const stroke = 2
		minR, maxR := c*0.3, c-stroke
		now := time.Now()
		t := float64(now.UnixNano()) / 1e9 / radarPeriod
		var rings [radarRings]struct {
			r     float32
			shade string
		}
		for i := range rings {
			_, phase := math.Modf(t + float64(i)/radarRings)
			// Fade in leaving the orb and out at the edge, so no ring
			// appears or disappears abruptly.
			level := math.Sin(math.Pi * phase)
			rings[i].r = minR + float32(phase)*(maxR-minR)
			rings[i].shade = radarShades[int(level*radarSteps+0.5)]
		}
		sort.Slice(rings[:], func(i, j int) bool { return rings[i].r > rings[j].r })
		// Each ring is a disc with the surface filled back in over its
		// middle, largest first: filled circles, where stroked ones were
		// re-tessellated on the CPU every frame.
		for _, ring := range rings {
			p.Circle(c, c, ring.r+stroke/2, ring.shade)
			p.Circle(c, c, ring.r-stroke/2, "theme.surface")
		}
		// 30 frames a second is smooth for rings this slow; the display's
		// full rate (up to 144 Hz) redrew the whole window for nothing.
		if animate {
			kit.RequestFrameAt(p.Context(), now.Add(radarFrame))
		}
	})
	orbSize := size * 30 / 100
	inset := (size - orbSize) / 2
	// The orb is the positioned layer, which is painted over the rings:
	// their surface-filled middles would cover it otherwise.
	return giode.Box(giode.Styles{Width: prop.Width(size), Height: prop.Height(size)},
		rings,
		giode.Box(giode.Styles{Position: giode.PositionAbsolute, Top: prop.Top(inset), Left: prop.Left(inset)}, orb(iconName, orbSize)),
	)
}
