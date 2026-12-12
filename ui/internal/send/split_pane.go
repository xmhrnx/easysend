package send

import (
	"image"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"github.com/xmhrnx/giode/v2"
)

// Keep the QR square at its final size while sliding it in from the left.
type splitPane struct {
	result, input giode.Element
	amount        float32
}

func (p splitPane) Layout(gtx layout.Context) layout.Dimensions {
	width := gtx.Constraints.Max.X
	left := min(width*38/100, gtx.Dp(unit.Dp(305)))
	offset := int(float32(left+gtx.Dp(16)) * p.amount)
	var height int
	for i, el := range []giode.Element{p.result, p.input} {
		local := gtx
		w, dx := width-offset, offset
		if i == 0 {
			if p.amount < 1 {
				local = local.Disabled()
			}
			w, dx = left, int(float32(left)*(p.amount-1))
		}
		local.Constraints.Min.X = w
		local.Constraints.Max.X = w
		local.Constraints.Min.Y = 0
		record := op.Record(gtx.Ops)
		d := el.Layout(local)
		call := record.Stop()
		if i == 0 {
			d.Size.Y = int(float32(d.Size.Y) * p.amount)
		}
		height = max(height, d.Size.Y)
		bounds := clip.Rect{Max: image.Pt(width, d.Size.Y)}.Push(gtx.Ops)
		move := op.Offset(image.Pt(dx, 0)).Push(gtx.Ops)
		if i == 0 && p.amount < 1 {
			fade := paint.PushOpacity(gtx.Ops, p.amount)
			call.Add(gtx.Ops)
			fade.Pop()
		} else {
			call.Add(gtx.Ops)
		}
		move.Pop()
		bounds.Pop()
	}
	return layout.Dimensions{Size: image.Pt(width, height)}
}
