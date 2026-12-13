package send

import (
	"easysend/ui/internal/send/motion"
	"image"
	"testing"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"github.com/xmhrnx/giode/v2"
)

type measuredPane struct {
	giode.Element
	height int
}

func (p *measuredPane) Layout(gtx layout.Context) layout.Dimensions {
	if p.Element == nil {
		return layout.Dimensions{Size: image.Pt(gtx.Constraints.Max.X, p.height)}
	}
	d := p.Element.Layout(gtx)
	p.height = d.Size.Y
	return d
}

func TestEmptyPromptFillsPickerHeight(t *testing.T) {
	s := offerScreen(t)
	s.transition.preview = browser
	for _, height := range []int{165, 225} {
		gtx := layout.Context{
			Ops:         new(op.Ops),
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Constraints: layout.Constraints{Max: image.Pt(900, 800)},
		}
		result := &measuredPane{Element: s.result()}
		p := motion.Split(1, result, &measuredPane{height: height})
		p.Layout(gtx)
		if result.height != height {
			t.Errorf("prompt height %d, want picker height %d", result.height, height)
		}
	}
}
