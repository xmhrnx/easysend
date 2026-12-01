package ui

import (
	"strconv"

	"gioui.org/layout"
	"github.com/xmhrnx/giode"

	"easysend/internal/engine"
	"easysend/internal/item"
)

// shareCard is a browser link with its QR code.
type shareCard struct {
	u    *UI
	v    engine.ShareView
	copy *giode.ButtonElement
	stop *giode.ButtonElement
}

func (u *UI) shareCardFor(v engine.ShareView) *shareCard {
	c := giode.Keyed("share", v.Token, func() *shareCard {
		c := &shareCard{u: u}
		c.copy = softButton("Copy link", "copy", func() { u.copy(c.url(), "Link") })
		c.stop = dangerButton("Stop sharing", "x", func() { u.eng.StopShare(c.v.Token) })
		return c
	})
	c.v = v
	return c
}

// url is the link on the local network: the panel shares there.
func (c *shareCard) url() string { return c.v.LANURL }

func (c *shareCard) details() string {
	v := c.v
	s := plural(len(v.Items), "item", "items") + " · " + item.HumanSize(v.Size())
	if v.MaxDownloads > 0 {
		s += " · " + strconv.Itoa(v.Downloads) + "/" + strconv.Itoa(v.MaxDownloads) + " downloads"
	} else {
		if v.Downloads == 0 {
			s += " · not downloaded yet"
		} else {
			s += " · downloaded " + plural(v.Downloads, "time", "times")
		}
	}
	if !v.Expires.IsZero() {
		s += " · stops " + v.Expires.Format("Jan 2, 15:04")
	}
	return s
}

func (c *shareCard) Layout(gtx layout.Context) layout.Dimensions {
	v := c.v
	status := chip("Ready to scan", "theme.success")
	if v.Expired() {
		status = chip("Ended", "theme.muted")
	}
	left := []giode.Element{
		giode.Row(giode.Styles{Gap: 8, Align: giode.AlignCenter}, status, func() giode.Element {
			if v.PIN != "" {
				return chip("PIN "+v.PIN, "theme.warning")
			}
			return giode.Box(giode.Styles{})
		}()),
		giode.Text(c.details(), stMuted),
	}
	left = append(left,
		giode.Box(giode.Styles{Background: colSurface2, BorderRadius: 12, Padding: giode.SymmetricInset(12, 10), Width: -1},
			giode.Text(c.url(), giode.Styles{FontFamily: fontText, FontSize: 13, Color: "theme.text"}).Selectable("url-"+v.Token)),
		giode.Row(giode.Styles{Gap: 10}, c.copy, c.stop),
	)
	left = append(left, linkHelp(v.OtherURLs, "url-alt-"+v.Token))
	return card(giode.Styles{},
		sideBySide(giode.Styles{Width: -1, Gap: 22, Align: giode.AlignCenter},
			qrView(c.url(), 168),
			giode.Stack(giode.Styles{Gap: 10, FlexGrow: 1, MinWidth: 240}, left...),
		),
	).Layout(gtx)
}
