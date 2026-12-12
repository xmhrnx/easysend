package receive

import (
	"easysend/internal/settings"
	"easysend/ui/internal/design"
	"easysend/ui/internal/history"

	"gioui.org/layout"
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/input"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"
	"github.com/xmhrnx/giode/v2/ui/components/segmented"
	"github.com/xmhrnx/giode/v2/ui/components/toggle"
)

// Screen shows how others reach this device.
type Screen struct {
	u       *history.Actions
	scroll  *scroll.Scroll
	visible *toggle.Switch
	code    *input.Input
	receive *giode.ButtonElement
	browser *browserDropCard
	filter  *segmented.Control
}

func New(u *history.Actions) *Screen {
	r := &Screen{u: u, browser: newBrowserDropCard(u)}
	r.filter = giode.Input.Segmented(design.Tr("All"), design.Tr("Files"), design.Tr("Folder"), design.Tr("Photos"), design.Tr("Text")).Styles(giode.Styles{Width: -1, FontSize: 12})
	r.visible = design.NewSwitch(design.Tr("Visible to nearby devices"), giode.Styles{Color: "theme.text"}).OnChange(func(on bool) {
		u.UpdateSettings(func(s *settings.Settings) { s.Discoverable = on })
	})
	r.code = giode.Input.Text(design.Tr("e.g. 7-crossover-clockwork"), giode.Styles{Background: design.Surface2, BorderColor: "theme.border", BorderRadius: 12, Color: "theme.text"}).
		Submit(func(string) { r.start() })
	r.receive = design.PrimaryButton(design.Tr("Receive"), "download", r.start)
	r.scroll = giode.Scroll(r.content, design.ScrollStyles)
	return r
}

func (r *Screen) start() {
	code := r.code.Text()
	if code == "" {
		r.u.Toast(giode.ToastInfo, design.Tr("Enter the code the sender gave you"))
		return
	}
	r.u.Engine.ReceiveInternet(code)
	r.code.SetText("")
	r.u.App.HideKeyboard()
	r.u.Toast(giode.ToastInfo, design.Tr("Connecting…"))
}

func (r *Screen) Layout(gtx layout.Context) layout.Dimensions { return r.scroll.Layout(gtx) }
