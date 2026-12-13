package selector

import (
	"image"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

// Check both sides of the center line, including when the labels wrap.
func TestMobileSegments(t *testing.T) {
	for _, c := range []*Control{
		New("Same Wi-Fi", "Anywhere", [2]string{"wifi", "globe"}),
		New("People who have EasySend", "Anyone with a browser", [2]string{}),
	} {
		for _, width := range []int{246, 285, 322} {
			var router input.Router
			now := time.Unix(200, 0)
			frame := func() image.Point {
				var ops op.Ops
				now = now.Add(16 * time.Millisecond)
				dims := c.Layout(layout.Context{Ops: &ops, Source: router.Source(), Now: now,
					Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
					Constraints: layout.Constraints{Max: image.Pt(width, 180)}})
				router.Frame(&ops)
				return dims.Size
			}
			size := frame()
			if size.X != width {
				t.Fatalf("selector width = %d, want %d", size.X, width)
			}
			for _, dx := range []int{5, -5} {
				pos := f32.Pt(float32(width/2+dx), float32(size.Y/2))
				router.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Touch, Position: pos, Buttons: pointer.ButtonPrimary})
				frame()
				router.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Touch, Position: pos})
				if got := frame(); got != size || c.Second != (dx > 0) {
					t.Fatalf("touch at center %+d on %v: second = %t, size = %v", dx, size, c.Second, got)
				}
			}
		}
	}
}
