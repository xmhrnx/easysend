package ui

import (
	"context"
	"time"

	"gioui.org/layout"
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/input"
	"github.com/xmhrnx/giode/v2/ui/components/sheet"
)

// addressDialog adds a device by its IP address.
type addressDialog struct {
	u      *UI
	isOpen bool
	sheet  *sheet.Sheet
	addr   *input.Input
	add    *giode.ButtonElement
	cancel *giode.ButtonElement
	err    string
}

func newAddressDialog(u *UI) *addressDialog {
	d := &addressDialog{u: u}
	d.addr = giode.Input.Text(tr("{address} or {address_port}", "address", "192.168.1.20", "address_port", "192.168.1.20:53317"), giode.Styles{Background: colSurface2, BorderColor: "theme.border", BorderRadius: 12, Color: "theme.text"}).
		Keyboard(giode.KeyboardURL).Submit(func(string) { d.submit() })
	d.add = sheetPrimary(tr("Connect"), "plus", d.submit)
	d.cancel = sheetSecondary(tr("Cancel"), func() { d.isOpen = false })
	d.sheet = newSheet(&d.isOpen, tr("Add a device"), d.content, func() giode.Element { return sheetActions(d.cancel, d.add) })
	return d
}

func (d *addressDialog) open() {
	d.err = ""
	d.isOpen = true
	d.addr.Focus()
}

func (d *addressDialog) submit() {
	addr := d.addr.Text()
	if addr == "" {
		return
	}
	d.add.Loading(true)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		dev, err := d.u.eng.AddByAddress(ctx, addr)
		d.u.app.Post(func() {
			d.add.Loading(false)
			if err != nil {
				d.err = tr("No EasySend or LocalSend device answered at {address}.", "address", addr)
				return
			}
			d.isOpen = false
			d.addr.SetText("")
			d.u.toast(giode.ToastSuccess, tr("Added {name}", "name", dev.Alias))
		})
	}()
}

func (d *addressDialog) content() giode.Element {
	kids := []giode.Element{
		giode.Text(tr("For networks that block discovery. The address is shown on the other device's Receive screen."), stMuted),
		d.addr,
	}
	if d.err != "" {
		kids = append(kids, giode.Text(d.err, giode.Styles{FontFamily: fontText, FontSize: 13, Color: "theme.danger"}))
	}
	return giode.Stack(giode.Styles{Gap: 14, Width: -1}, kids...)
}

func (d *addressDialog) Layout(gtx layout.Context) layout.Dimensions { return d.sheet.Layout(gtx) }
