package ui

import (
	"gioui.org/layout"
	"github.com/xmhrnx/giode/v2"
)

// toastInset keeps toasts top dp below the window's top edge: clear of
// the status bar on phones and the title bar on desktops. It's an
// element, so it applies only for the layout actually drawn: Responsive
// builds every breakpoint's view, and setting it in a view let the wide
// layout's inset win on phones too.
func toastInset(u *UI, top int) giode.Element {
	return giode.RawFunc(func(layout.Context) layout.Dimensions {
		u.toasts.Inset(giode.Inset{Top: top})
		return layout.Dimensions{}
	})
}
