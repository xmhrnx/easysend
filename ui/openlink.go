package ui

import (
	"easysend/ui/internal/design"
	"easysend/ui/internal/navigation"
	"net/url"
	"strings"

	"github.com/xmhrnx/giode/v2"
)

// OpenLink handles a link that opened the app: a scanned internet code
// (wormhole-transfer:7-crossover-clockwork) starts receiving it.
func (u *UI) OpenLink(link *url.URL) {
	if link.Scheme != "wormhole-transfer" {
		return
	}
	code := link.Opaque
	if code == "" {
		code = strings.TrimPrefix(link.Host+link.Path, "/")
	}
	if code == "" {
		return
	}
	u.eng.ReceiveInternet(code)
	u.nav.Current = navigation.Activity
	u.app.ShowWindow()
	u.toast(giode.ToastInfo, design.Tr("Receiving with code {code}…", "code", code))
}

// copy puts text on the clipboard.
func (u *UI) copy(text, what string) {
	u.app.SetClipboard(text)
	u.toast(giode.ToastSuccess, design.Tr("{what} copied", "what", what))
}
