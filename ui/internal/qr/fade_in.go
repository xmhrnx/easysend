package qr

import (
	"time"

	"gioui.org/layout"
	"gioui.org/op/paint"
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/kit"
)

type fadeIn struct {
	start time.Time
	child giode.Element
}

func (f fadeIn) Layout(gtx layout.Context) layout.Dimensions {
	alpha := float32(gtx.Now.Sub(f.start)) / float32(150*time.Millisecond)
	if alpha < 1 {
		kit.RequestFrame(gtx)
		defer paint.PushOpacity(gtx.Ops, max(0, alpha)).Pop()
	}
	return f.child.Layout(gtx)
}
