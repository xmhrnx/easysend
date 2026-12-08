package ui

import (
	"context"
	"easysend/internal/engine"
	"easysend/internal/item"
	"easysend/internal/settings"
	"easysend/ui/platform"
	"errors"

	"gioui.org/layout"
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/files"
	"github.com/xmhrnx/giode/v2/ui/components/checkbox"
	"github.com/xmhrnx/giode/v2/ui/components/sheet"
)

// incomingDialog asks whether to accept a nearby transfer.
type incomingDialog struct {
	u       *UI
	open    bool
	req     engine.Request
	sheet   *sheet.Sheet
	accept  *giode.ButtonElement
	decline *giode.ButtonElement
	trust   *checkbox.Checkbox
	// change picks where an offered synced folder goes (desktops), and
	// root is that choice.
	change *giode.ButtonElement
	root   string
}

const requestFilesShown = 4

func newIncomingDialog(u *UI) *incomingDialog {
	d := &incomingDialog{u: u}
	d.accept = sheetPrimary(tr("Accept"), "check", func() { d.answer(true) })
	d.decline = sheetSecondary(tr("Decline"), func() { d.answer(false) })
	d.change = softButton(tr("Change…"), "folder", d.pickRoot)
	d.trust = giode.Input.Checkbox(tr("Always accept from this device"), giode.Styles{Color: "theme.text", Background: "theme.primary", BorderColor: "theme.border"}).Outlined(true)
	d.sheet = newSheet(&d.open, "", d.content, func() giode.Element { return sheetActions(d.decline, d.accept) }).Dismissible(false)
	return d
}

func (d *incomingDialog) answer(ok bool) {
	if d.req.SyncFolder != "" {
		d.u.eng.AnswerSync(d.req.ID, ok, d.root)
		d.open = false
		if ok {
			d.u.toast(giode.ToastSuccess, tr("Syncing “{folder}” with {name}", "folder", d.req.SyncFolder, "name", d.req.Sender.Alias))
		}
		return
	}
	if ok && d.trust.Checked() {
		d.u.eng.SetFavorite(d.req.Sender, true)
		if d.u.eng.Settings.Get().AutoAccept == settings.AcceptAsk {
			d.u.updateSettings(func(s *settings.Settings) { s.AutoAccept = settings.AcceptFavorites })
		}
	}
	d.u.eng.Answer(d.req.ID, ok)
	d.trust.SetChecked(false)
	d.open = false
	if ok {
		d.u.toast(giode.ToastSuccess, tr("Receiving from {name}", "name", d.req.Sender.Alias))
	}
}

func (d *incomingDialog) fileRow(f string, size int64) giode.Element {
	return giode.Row(giode.Styles{Gap: 10, Align: giode.AlignCenter, Width: -1, Wrap: giode.WrapNoWrap},
		tile(fileIcon(f), 32, "theme.primary"),
		giode.Box(giode.Styles{FlexGrow: 1}, giode.Text(f, giode.Styles{FontFamily: fontText, FontSize: 13.5, Color: "theme.text", MaxLines: 1, TextOverflow: giode.TextOverflowEllipsis})),
		giode.Text(item.HumanSize(size), stSmall))
}

// pickRoot chooses where to keep an offered synced folder.
func (d *incomingDialog) pickRoot() {
	id := d.req.ID
	title := tr("Where should “{folder}” be kept?", "folder", d.req.SyncFolder)
	go func() {
		dir, err := files.PickFolder(context.Background(), d.u.app, files.FolderOptions{Title: title})
		if errors.Is(err, giode.ErrCanceled) {
			return
		}
		d.u.app.Post(func() {
			if err != nil {
				d.u.toast(giode.ToastError, tr("Couldn't choose the folder: {error}", "error", err.Error()))
				return
			}
			if d.req.ID == id {
				d.root = dir
			}
		})
	}()
}

// syncContent is an offered synced folder: what it is and where it goes.
func (d *incomingDialog) syncContent() giode.Element {
	r := d.req
	where := []giode.Element{
		giode.Row(giode.Styles{Gap: 12, Align: giode.AlignCenter, Width: -1, Wrap: giode.WrapNoWrap},
			tile("folder", 40, "theme.primary"),
			giode.Stack(giode.Styles{FlexGrow: 1, Gap: 2},
				giode.Text(r.SyncFolder, giode.Styles{FontFamily: fontText, FontWeight: giode.FontWeightSemiBold, FontSize: 15, Color: "theme.text", MaxLines: 1, TextOverflow: giode.TextOverflowEllipsis}),
				giode.Text(tr("Kept in {path}", "path", d.u.displayPath(d.root)), giode.Styles{FontFamily: fontText, FontSize: 12, Color: "theme.muted", MaxLines: 2, TextOverflow: giode.TextOverflowEllipsis}))),
	}
	if platform.IsDesktop {
		where = append(where, d.change)
	}
	return giode.Stack(giode.Styles{Gap: 14, Width: -1, Align: giode.AlignCenter, Padding: giode.Inset{Top: 4}},
		orb("sync", 64),
		giode.Stack(giode.Styles{Gap: 4, Align: giode.AlignCenter},
			giode.Text(r.Sender.Alias, giode.Styles{FontFamily: fontDisplay, FontWeight: giode.FontWeightBold, FontSize: 21, Color: "theme.text", TextAlign: giode.TextAlignCenter}),
			giode.Text(tr("wants to sync a folder with you"), giode.Styles{FontFamily: fontText, FontSize: 13.5, Color: "theme.muted", TextAlign: giode.TextAlignCenter})),
		giode.Stack(giode.Styles{Gap: 12, Width: -1, Padding: giode.UniformInset(12), BorderRadius: 14, BorderWidth: 1, BorderColor: "theme.border"}, where...),
		giode.Text(tr("Changes on either device reach the other while both are on the same network. You can stop anytime on the Sync screen."), giode.Styles{FontFamily: fontText, FontSize: 12, Color: "theme.muted", TextAlign: giode.TextAlignCenter}),
	)
}

func (d *incomingDialog) content() giode.Element {
	r := d.req
	if r.SyncFolder != "" {
		return d.syncContent()
	}
	files := []giode.Element{}
	for i, f := range r.Files {
		if i == requestFilesShown {
			files = append(files, giode.Text(count("more_files", len(r.Files)-requestFilesShown), stSmall))
			break
		}
		files = append(files, d.fileRow(f.FileName, f.Size))
	}
	what := tr("wants to send you {files} · {size}", "files", count("files", len(r.Files)), "size", item.HumanSize(r.Total))
	if r.Text != "" {
		// A message: show what it says, as files show their names.
		what = tr("wants to send you a message")
		files = []giode.Element{giode.Text(r.Text, giode.Styles{FontFamily: fontText, FontSize: 14, Color: "theme.text", MaxLines: 6, TextOverflow: giode.TextOverflowEllipsis})}
	}
	return giode.Stack(giode.Styles{Gap: 14, Width: -1, Align: giode.AlignCenter, Padding: giode.Inset{Top: 4}},
		orb(deviceIcon(r.Sender.DeviceType), 64),
		giode.Stack(giode.Styles{Gap: 4, Align: giode.AlignCenter},
			giode.Text(r.Sender.Alias, giode.Styles{FontFamily: fontDisplay, FontWeight: giode.FontWeightBold, FontSize: 21, Color: "theme.text", TextAlign: giode.TextAlignCenter}),
			giode.Text(what, giode.Styles{FontFamily: fontText, FontSize: 13.5, Color: "theme.muted", TextAlign: giode.TextAlignCenter})),
		giode.Stack(giode.Styles{Gap: 10, Width: -1, Padding: giode.UniformInset(12), BorderRadius: 14, BorderWidth: 1, BorderColor: "theme.border"}, files...),
		giode.Box(giode.Styles{Width: -1}, d.trust),
	)
}

func (d *incomingDialog) Layout(gtx layout.Context) layout.Dimensions {
	reqs := d.u.eng.Requests()
	switch {
	case len(reqs) == 0:
		d.open = false
	case !d.open || d.req.ID != reqs[0].ID:
		d.req = reqs[0]
		d.root = d.req.SyncRoot
		d.open = true
	}
	return d.sheet.Layout(gtx)
}
