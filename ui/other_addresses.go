package ui

import (
	"easysend/ui/platform"
	"strings"

	"github.com/xmhrnx/giode/v2"
)

// linkHelp is what to try when a link doesn't open on the other device:
// the link on this device's other local addresses, and on desktops the
// firewall, which blocks phones until EasySend is allowed through it.
func linkHelp(urls []string, key string) giode.Element {
	var kids []giode.Element
	if len(urls) > 0 {
		kids = append(kids,
			giode.Text(tr("Not opening? Check they're on the same Wi-Fi, or try:"), stSmall),
			giode.Text(strings.Join(urls, "\n"), giode.Styles{FontFamily: fontText, FontSize: 12, Color: "theme.muted"}).Selectable(key))
	}
	if platform.IsDesktop {
		kids = append(kids, giode.Text(tr("Still not opening? Allow EasySend through this computer's firewall."), stSmall))
	}
	return giode.Stack(giode.Styles{Gap: 2}, kids...)
}
