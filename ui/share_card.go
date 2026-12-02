package ui

import (
	"strconv"

	"gioui.org/layout"
	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/ui/components/segmented"

	"easysend/internal/engine"
	"easysend/internal/item"
)

// shareCard is a browser link with its QR code.
type shareCard struct {
	u     *UI
	v     engine.ShareView
	where *segmented.Control // Same Wi-Fi, Anywhere
	copy  *giode.ButtonElement
	stop  *giode.ButtonElement
}

func (u *UI) shareCardFor(v engine.ShareView) *shareCard {
	c := giode.Keyed("share", v.Token, func() *shareCard {
		c := &shareCard{u: u}
		c.where = giode.Input.Segmented("Same Wi-Fi", "Anywhere").Icons(icon("wifi", 15, ""), icon("globe", 15, ""))
		c.copy = softButton("Copy link", "copy", func() { u.copy(c.url(), "Link") })
		c.stop = dangerButton("Stop sharing", "x", func() { u.eng.StopShare(c.v.Token) })
		return c
	})
	c.v = v
	return c
}

// anywhere is whether the card shows the link for other networks.
func (c *shareCard) anywhere() bool { return c.where.Selected() == 1 }

// url is the link shown: on the local network, or through the relay
// ("" while that connects).
func (c *shareCard) url() string {
	if c.anywhere() {
		return c.v.AnywhereURL
	}
	return c.v.LANURL
}

// how says in a sentence how the chosen link works.
func (c *shareCard) how() string {
	if c.anywhere() {
		return "Works from any network. Files go straight from this device to theirs; EasySend's relay only helps the two find each other. Keep EasySend open until they're done. A few networks don't allow direct connections."
	}
	return "For people on the same Wi-Fi as you. The fastest way."
}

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
	tags := []giode.Element{status}
	if v.PIN != "" {
		tags = append(tags, chip("PIN "+v.PIN, "theme.warning"))
	}
	left := []giode.Element{
		giode.Row(giode.Styles{Gap: 8, Align: giode.AlignCenter}, tags...),
		giode.Text(c.details(), stMuted),
		giode.Box(giode.Styles{Width: -1, MaxWidth: 360}, c.where),
		giode.Text(c.how(), stSmall),
	}
	var code giode.Element
	if url := c.url(); url != "" {
		code = qrView(url, 168)
		left = append(left,
			giode.Box(giode.Styles{Background: colSurface2, BorderRadius: 12, Padding: giode.SymmetricInset(12, 10), Width: -1},
				giode.Text(url, giode.Styles{FontFamily: fontText, FontSize: 13, Color: "theme.text"}).Selectable("url-"+v.Token)),
			giode.Row(giode.Styles{Gap: 10}, c.copy, c.stop),
		)
		if !c.anywhere() {
			left = append(left, linkHelp(v.OtherURLs, "url-alt-"+v.Token))
		}
	} else {
		// The relay is connecting: a placeholder the size of the code.
		code = giode.Box(giode.Styles{Width: 168, Height: 168, BorderRadius: 16, Background: colSurface2, Align: giode.AlignCenter, Justify: giode.JustifyCenter},
			giode.Stack(giode.Styles{Gap: 10, Align: giode.AlignCenter},
				giode.Spinner(giode.Styles{Width: 22, Height: 22, Color: "theme.primary"}),
				giode.Text("Getting the link ready…", stSmall)))
		left = append(left, giode.Row(giode.Styles{Gap: 10}, c.stop))
	}
	info := giode.Stack(giode.Styles{Gap: 10, FlexGrow: 1, MinWidth: 240}, left...)
	body := sideBySide(giode.Styles{Width: -1, Gap: 22, Align: giode.AlignCenter}, code, info)
	if !giode.Compact() {
		// Beside each other: long lines wrap within the column.
		body = giode.Row(giode.Styles{Width: -1, Gap: 22, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap}, code, info)
	}
	return card(giode.Styles{}, body).Layout(gtx)
}
