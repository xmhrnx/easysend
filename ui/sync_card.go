package ui

import (
	"context"
	"easysend/internal/engine"
	"easysend/internal/item"
	"easysend/ui/platform"
	"os"

	"gioui.org/layout"
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/open"
	"github.com/xmhrnx/giode/v2/ui/components/iconbutton"
)

// syncCard is a synced folder: its status, its devices and actions.
type syncCard struct {
	u      *UI
	f      engine.SyncedFolder
	invite *giode.ButtonElement
	open   *giode.ButtonElement
	now    *iconbutton.Button
	stop   *giode.ButtonElement
}

func newSyncCard(u *UI) *syncCard {
	c := &syncCard{u: u}
	c.invite = primaryButton(tr("Add device"), "plus", func() { u.syncDevices.open(c.f.Folder) })
	c.open = softButton(tr("Open"), "external", c.openFolder)
	c.now = iconAction("refresh", tr("Sync now"), func() {
		u.eng.SyncNow()
		u.toast(giode.ToastInfo, tr("Syncing…"))
	})
	c.stop = dangerButton(tr("Stop syncing"), "x", func() {
		f := c.f
		u.confirm.ask(tr("Stop syncing “{folder}”?", "folder", f.Name),
			tr("It stops syncing with every device. The files stay on each device, as they are now."),
			tr("Stop syncing"), func() {
				u.eng.RemoveSyncFolder(f.ID)
				u.toast(giode.ToastSuccess, tr("Stopped syncing {folder}", "folder", f.Name))
			})
	})
	return c
}

// syncCardFor returns the card of a folder, keeping its state across
// frames.
func (u *UI) syncCardFor(f engine.SyncedFolder) *syncCard {
	c := giode.Keyed(scope("syncfolder"), f.ID, func() *syncCard { return newSyncCard(u) })
	c.f = f
	return c
}

func (c *syncCard) openFolder() {
	root := c.f.Root
	go func() {
		err := os.MkdirAll(root, 0o755) //nolint:gosec // a folder of the user's files, readable like their other folders
		if err == nil {
			err = open.Folder(context.Background(), c.u.app, root)
		}
		if err != nil {
			c.u.app.Post(func() { c.u.toast(giode.ToastError, tr("Couldn't open the folder: {error}", "error", err.Error())) })
		}
	}()
}

// status is the folder's state in a few words, and its color.
func (c *syncCard) status() (string, string) {
	st := c.f.Status
	switch {
	case st.Err != "":
		return st.Err, "theme.danger"
	case st.Syncing && st.Total > 0:
		return tr("Syncing {done} of {total}", "done", st.Done, "total", count("files", st.Total)), "theme.primary"
	case st.Syncing:
		return tr("Checking for changes…"), "theme.muted"
	case len(c.f.Peers) == 0:
		return tr("Not shared with any device yet"), "theme.muted"
	}
	for _, p := range c.f.Peers {
		if ps := st.Peers[p.FP]; ps.Err != "" {
			return tr("Couldn't sync everything with {name}", "name", c.u.syncDeviceName(p)), "theme.danger"
		}
	}
	if st.LastSync.IsZero() {
		return tr("Waiting to sync"), "theme.muted"
	}
	return tr("Up to date · checked {when}", "when", timeAgo(st.LastSync)), "theme.success"
}

func (c *syncCard) peerRow(p engine.SyncPeer) giode.Element {
	f := c.f
	name := c.u.syncDeviceName(p)
	ps := f.Status.Peers[p.FP]
	dot, sub := "theme.muted", tr("Offline — syncs when it's back")
	switch {
	case ps.Err != "":
		dot, sub = "theme.danger", ps.Err
	case ps.Online && !ps.LastSync.IsZero():
		dot, sub = "theme.success", tr("Synced {when}", "when", timeAgo(ps.LastSync))
	case ps.Online:
		dot, sub = "theme.success", tr("Online")
	case f.Status.LastSync.IsZero():
		sub = tr("Looking for it…")
	}
	remove := giode.Keyed(scope("syncpeer"), f.ID+"/"+p.FP, func() *iconbutton.Button {
		return iconAction("x", tr("Stop syncing with this device"), nil)
	})
	remove.OnClick(func() {
		c.u.confirm.ask(tr("Stop syncing with {name}?", "name", name),
			tr("“{folder}” stops syncing with {name}. The files stay on both devices.", "folder", f.Name, "name", name),
			tr("Stop"), func() {
				c.u.eng.StopSyncWith(f.ID, p.FP)
				c.u.toast(giode.ToastSuccess, tr("Stopped syncing with {name}", "name", name))
			})
	})
	return giode.Row(giode.Styles{Width: -1, Gap: 12, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap},
		giode.Box(giode.Styles{Width: 8, Height: 8, BorderRadius: 4, Background: dot}),
		giode.Stack(giode.Styles{FlexGrow: 1, Gap: 2},
			giode.Text(name, giode.Styles{FontFamily: fontText, FontWeight: giode.FontWeightMedium, FontSize: 14, Color: "theme.text", MaxLines: 1, TextOverflow: giode.TextOverflowEllipsis}),
			giode.Text(sub, giode.Styles{FontFamily: fontText, FontSize: 12, Color: "theme.muted", MaxLines: 2, TextOverflow: giode.TextOverflowEllipsis}),
		),
		remove,
	)
}

func (c *syncCard) content() giode.Element {
	f := c.f
	status, color := c.status()
	size := count("files", f.Status.Files) + " · " + item.HumanSize(f.Status.Bytes)
	head := giode.Row(giode.Styles{Width: -1, Gap: 14, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap},
		tile("folder", 44, "theme.primary"),
		giode.Stack(giode.Styles{FlexGrow: 1, Gap: 3},
			giode.Text(f.Name, giode.Styles{FontFamily: fontText, FontWeight: giode.FontWeightSemiBold, FontSize: 16, Color: "theme.text", MaxLines: 1, TextOverflow: giode.TextOverflowEllipsis}),
			giode.Text(c.u.displayPath(f.Root), giode.Styles{FontFamily: fontText, FontSize: 12, Color: "theme.muted", MaxLines: 1, TextOverflow: giode.TextOverflowEllipsis}),
		),
		c.now,
	)
	statusRow := giode.Row(giode.Styles{Width: -1, Gap: 8, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap},
		giode.Box(giode.Styles{FlexGrow: 1}, giode.Text(status, giode.Styles{FontFamily: fontText, FontWeight: giode.FontWeightMedium, FontSize: 13, Color: color, MaxLines: 2, TextOverflow: giode.TextOverflowEllipsis})),
		giode.Text(size, stSmall),
	)
	var peers []giode.Element
	for _, p := range f.Peers {
		peers = append(peers, c.peerRow(p))
	}
	if len(peers) == 0 {
		peers = append(peers, giode.Text(tr("Add the devices this folder should be on. Each one is asked first."), stMuted))
	}
	devices := giode.Stack(giode.Styles{Width: -1, Gap: 12, Padding: giode.UniformInset(14), BorderRadius: 14, BorderWidth: 1, BorderColor: "theme.border"},
		append([]giode.Element{giode.Text(tr("Devices"), stOverline)}, peers...)...)
	actions := []giode.Element{c.invite}
	if platform.CanOpenFolders {
		actions = append(actions, c.open)
	}
	actions = append(actions, spacer(), c.stop)
	return card(giode.Styles{},
		head,
		statusRow,
		devices,
		sideBySide(giode.Styles{Width: -1, Gap: 10, Align: giode.AlignCenter}, actions...),
	)
}

func (c *syncCard) Layout(gtx layout.Context) layout.Dimensions { return c.content().Layout(gtx) }
