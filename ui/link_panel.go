package ui

import (
	"easysend/internal/engine"
	"easysend/internal/item"
	"time"

	"gioui.org/layout"
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/dropdown"
	"github.com/xmhrnx/giode/v2/ui/components/input"
	"github.com/xmhrnx/giode/v2/ui/components/toggle"
)

// linkPanel shares through a link and QR code anyone can open in a
// browser, without the app.
type linkPanel struct {
	u      *UI
	expiry *dropdown.Select
	limit  *dropdown.Select
	lock   *toggle.Switch
	pin    *input.Input
	create *giode.ButtonElement
	// more shows the expiry, limit and PIN, hidden until asked for.
	more     *giode.ButtonElement
	showMore bool
}

var expiryChoices = []struct {
	label string
	d     time.Duration
}{{"expires.1h", time.Hour}, {"expires.24h", 24 * time.Hour}, {"expires.7d", 7 * 24 * time.Hour}, {"expires.never", 0}}

var limitChoices = []struct {
	label string
	n     int
}{{"limit.unlimited", 0}, {"limit.1", 1}, {"limit.5", 5}, {"limit.10", 10}}

func newLinkPanel(u *UI) *linkPanel {
	p := &linkPanel{u: u}
	sel := giode.Styles{Background: colSurface2, BorderColor: "theme.border", BorderRadius: 10, Color: "theme.text", Width: 160}
	var exp, lim []string
	for _, c := range expiryChoices {
		exp = append(exp, tr(c.label))
	}
	for _, c := range limitChoices {
		lim = append(lim, tr(c.label))
	}
	p.expiry = giode.Input.Select(sel, exp...)
	p.expiry.SetSelected(1)
	p.limit = giode.Input.Select(sel, lim...)
	p.lock = newSwitch("", giode.Styles{})
	p.pin = giode.Input.Text(tr("PIN"), giode.Styles{Width: 110, Background: colSurface2, BorderColor: "theme.border", BorderRadius: 10, Color: "theme.text"}).Keyboard(giode.KeyboardNumeric)
	p.create = primaryButton(tr("Make QR code"), "qr", p.start)
	p.more = softButton(tr("Options"), "settings", func() { p.showMore = !p.showMore })
	return p
}

func (p *linkPanel) start() {
	if len(p.u.items) == 0 {
		p.u.toast(giode.ToastInfo, tr("Choose something to send first"))
		return
	}
	o := engine.ShareOptions{Expires: expiryChoices[p.expiry.Selected()].d, MaxDownloads: limitChoices[p.limit.Selected()].n}
	if p.lock.Checked() {
		o.PIN = p.pin.Text()
		if o.PIN == "" {
			p.u.toast(giode.ToastWarning, tr("Enter a PIN or turn the lock off"))
			return
		}
	}
	p.u.eng.CreateShare(append([]item.Item(nil), p.u.items...), o)
	p.u.toast(giode.ToastSuccess, tr("Ready: scan the code to download"))
}

func option(label string, el giode.Element) giode.Element {
	return giode.Stack(giode.Styles{Gap: 6}, giode.Text(label, stOverline), el)
}

func (p *linkPanel) Layout(gtx layout.Context) layout.Dimensions {
	head := []giode.Element{
		giode.Row(giode.Styles{Width: -1, Gap: 14, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap},
			tile("qr", 44, "theme.primary"),
			giode.Stack(giode.Styles{Gap: 4, FlexGrow: 1},
				giode.Text(tr("Share with a QR code"), stHeading),
				giode.Text(tr("Anyone can scan the code with their phone camera and download, on the same Wi-Fi as you or anywhere else. They don't need the app."), stMuted),
			),
		),
		giode.Row(giode.Styles{Gap: 10, Align: giode.AlignCenter}, p.create, p.more),
	}
	if p.showMore {
		lockRow := []giode.Element{p.lock}
		if p.lock.Checked() {
			lockRow = append(lockRow, p.pin)
		}
		head = append(head, giode.Row(giode.Styles{Gap: 18, Align: giode.AlignEnd, Width: -1},
			option(tr("Stops working after"), p.expiry),
			option(tr("Downloads"), p.limit),
			option(tr("Ask for a PIN"), giode.Row(giode.Styles{Gap: 10, Align: giode.AlignCenter, Height: 40}, lockRow...)),
		))
	}
	head = append(head, p.u.vpnNote())
	kids := []giode.Element{card(giode.Styles{}, head...)}
	for _, v := range p.u.eng.Shares() {
		kids = append(kids, p.u.shareCardFor(v))
	}
	return giode.Stack(giode.Styles{Width: -1, Gap: 16}, kids...).Layout(gtx)
}
