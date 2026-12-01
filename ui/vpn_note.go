package ui

import "github.com/xmhrnx/giode"

// vpnNote tells people sending on the local network that a VPN can get
// in the way: prominently when one is on, as a quiet tip otherwise.
func (u *UI) vpnNote() giode.Element {
	if u.eng.VPNOn() {
		return giode.Row(giode.Styles{Gap: 10, Align: giode.AlignCenter, Padding: giode.SymmetricInset(12, 10), BorderRadius: 12, Width: -1, Wrap: giode.WrapNoWrap,
			BorderWidth: 1, BorderColor: giode.Color(line("theme.warning"))},
			icon("shield", 16, "theme.warning"),
			giode.Box(giode.Styles{FlexGrow: 1}, giode.Text(tr("A VPN seems to be on. It can hide this device from others nearby, and hide them from you. If no one shows up, pause the VPN while you share."),
				giode.Styles{FontFamily: fontText, FontSize: 12.5, Color: "theme.text"})),
		)
	}
	return giode.Row(giode.Styles{Gap: 8, Align: giode.AlignCenter, Width: -1, Wrap: giode.WrapNoWrap},
		icon("shield", 14, "theme.muted"),
		giode.Box(giode.Styles{FlexGrow: 1}, giode.Text(tr("Using a VPN? It can stop devices from finding each other. Pause it while you share."), stSmall)),
	)
}
