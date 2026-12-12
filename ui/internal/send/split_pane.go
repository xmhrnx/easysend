package send

import (
	"image"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"github.com/xmhrnx/giode/v2"
)

// Keep the QR square at its final size while sliding it in from the left.
type splitPane struct {
	result, input giode.Element
	amount        float32
}

func (p splitPane) Layout(gtx layout.Context) layout.Dimensions {
	width := gtx.Constraints.Max.X
	left := min(width*38/100, gtx.Dp(305))
	offset := int(float32(left+gtx.Dp(16)) * p.amount)

	// Lay out the picker once, at its actual width. Let the result fill
	// that height even when it only contains the empty-state prompt.
	input := gtx
	input.Constraints.Min = image.Pt(width-offset, 0)
	input.Constraints.Max.X = width - offset
	move := op.Offset(image.Pt(offset, 0)).Push(gtx.Ops)
	d := p.input.Layout(input)
	move.Pop()

	result := gtx
	result.Constraints.Min = image.Pt(left, d.Size.Y)
	result.Constraints.Max.X = left
	if p.amount < 1 {
		result = result.Disabled()
	}
	record := op.Record(gtx.Ops)
	preview := p.result.Layout(result)
	call := record.Stop()
	height := int(float32(preview.Size.Y) * p.amount)
	defer clip.Rect{Max: image.Pt(offset, height)}.Push(gtx.Ops).Pop()
	defer op.Offset(image.Pt(int(float32(left)*(p.amount-1)), 0)).Push(gtx.Ops).Pop()
	if p.amount < 1 {
		defer paint.PushOpacity(gtx.Ops, p.amount).Pop()
	}
	call.Add(gtx.Ops)
	return layout.Dimensions{Size: image.Pt(width, max(height, d.Size.Y))}
}
