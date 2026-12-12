package send

import (
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"github.com/xmhrnx/giode/v2"
)

type reveal struct {
	child  giode.Element
	amount float32
}

func (r reveal) Layout(gtx layout.Context) layout.Dimensions {
	if r.amount >= 1 {
		return r.child.Layout(gtx)
	}
	if r.amount <= 0 {
		return layout.Dimensions{}
	}
	record := op.Record(gtx.Ops)
	dims := r.child.Layout(gtx.Disabled())
	call := record.Stop()
	dims.Size.Y = int(float32(dims.Size.Y) * r.amount)
	defer clip.Rect{Max: dims.Size}.Push(gtx.Ops).Pop()
	defer paint.PushOpacity(gtx.Ops, r.amount).Pop()
	call.Add(gtx.Ops)
	return dims
}
