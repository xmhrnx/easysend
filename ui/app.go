// Package ui is EasySend's interface, built with Giode.
package ui

import (
	"bytes"
	"easysend/assets"
	"easysend/internal/engine"
	"easysend/internal/item"
	"easysend/internal/settings"
	"easysend/internal/transfer"
	"easysend/ui/internal/design"
	"easysend/ui/internal/history"
	"easysend/ui/internal/preferences"
	"easysend/ui/internal/receive"
	"easysend/ui/internal/send"
	"easysend/ui/internal/syncview"
	"easysend/ui/internal/view"
	"easysend/ui/platform"
	"image"

	_ "image/png"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/services/support"
)

// screen identifies a page of the app.
type screen int

const (
	screenSend screen = iota
	screenReceive
	screenSync
	screenActivity
	screenSettings
)

// UI is the root of the interface and the state it owns.
type UI struct {
	app  *giode.App
	eng  *engine.Engine
	logo image.Image

	current   screen
	context   *view.Context
	selection *send.Selection
	syncModel *syncview.Model
	frame     *windowFrame // the macOS title bar strip; nil elsewhere
	sidebar   *sidebar
	bottomNav *bottomNav
	send      *send.Screen
	receive   *receive.Screen
	sync      *syncview.Screen
	activity  *history.Screen
	settings  *preferences.Screen

	incoming *incomingDialog
	pin      *pinDialog
	compose  *composeDialog
	address  *addressDialog

	toasts *giode.ToasterElement
	help   *support.Support // report form, donations
}

// New builds the interface for a running engine.
func New(app *giode.App, eng *engine.Engine) *UI {
	u := &UI{app: app, eng: eng}
	if img, _, err := image.Decode(bytes.NewReader(assets.Logo)); err == nil {
		u.logo = img
	}
	u.toasts = giode.Toaster().Placement(giode.ToastTopCenter).Max(3)
	u.context = &view.Context{App: u.app, Engine: u.eng, Toast: u.toast, Copy: u.copy, UpdateSettings: u.updateSettings}
	u.selection = &send.Selection{Context: u.context,
		Show:    func() { u.Go(screenSend) },
		Compose: func() { u.compose.open() },
		Address: func() { u.address.open() },
		Watch:   func(id string, p engine.Peer, items []item.Item) { u.pin.watch(id, p, items) }}
	u.syncModel = &syncview.Model{Context: u.context,
		Show: func() { u.Go(screenSync) }}

	u.build()
	u.ApplyTheme()
	return u
}

// build creates the screens and dialogs. Their labels are fixed when
// they are created, so changing the language builds them again.
func (u *UI) build() {
	u.help = newSupport(u)
	if platform.IsDesktop {
		u.frame = newWindowFrame(u)
	}
	u.sidebar = newSidebar(u)
	u.bottomNav = newBottomNav(u)
	if u.send != nil {
		u.send.Withdraw()
	}
	actions := &history.Actions{Context: u.context, Reopen: func(t transfer.Transfer) { u.pin.reopen(t) }}
	u.send = send.New(u.selection)
	u.receive = receive.New(actions)
	u.sync = syncview.New(u.syncModel)
	u.activity = history.New(actions)
	u.settings = preferences.New(&preferences.Actions{
		Context: u.context, Help: u.help, ApplyTheme: u.ApplyTheme, SetLanguage: u.SetLanguage,
		OpenPrivacyPolicy: u.openPrivacyPolicy, NetworkLog: u.networkLog, CanReport: canReport(), DonateText: donateText(),
	})
	u.incoming = newIncomingDialog(u)
	u.pin = newPINDialog(u)
	u.compose = newComposeDialog(u)
	u.address = newAddressDialog(u)

}

// SetLanguage switches the interface to a language code ("" for the
// system's) and builds the labels again.
func (u *UI) SetLanguage(code string) {
	preferences.ApplyLanguage(code)
	giode.AfterLayout(func() {
		u.build()
		u.refreshTrayMenu()
	})
}

// ApplyTheme applies the theme settings.
func (u *UI) ApplyTheme() {
	dark, err := giode.SystemDarkMode()
	if err != nil {
		dark = true
	}
	preferences.ApplyTheme(u.eng.Settings.Get(), dark)
}

func (u *UI) page() giode.Element {
	switch u.current {
	case screenReceive:
		return u.receive
	case screenSync:
		return u.sync
	case screenActivity:
		return u.activity
	case screenSettings:
		return u.settings
	case screenSend:
	}
	return u.send // screenSend, and the fallback
}

// Go switches to a screen.
func (u *UI) Go(s screen) { u.current = s }

// updateSettings changes the settings, telling the user if they couldn't
// be saved (the change still applies until EasySend quits).
func (u *UI) updateSettings(fn func(*settings.Settings)) {
	if err := u.eng.UpdateSettings(fn); err != nil {
		u.toast(giode.ToastError, design.Tr("Couldn't save settings: {error}", "error", err.Error()))
	}
}

// toast shows a short message.
func (u *UI) toast(kind giode.ToastKind, msg string) { u.toasts.Show(kind, msg) }

// topInset is how far content starts below the window's top edge: clear
// of the status bar on phones and of the traffic lights on macOS.
func (u *UI) topInset() int { return giode.SafeArea().Top + u.frameHeight() }

// frameHeight is the macOS title bar strip's height, 0 elsewhere.
func (u *UI) frameHeight() int {
	if u.frame == nil {
		return 0
	}
	return titleBarHeight
}

// AddPaths queues dropped files or paths supplied at launch.
func (u *UI) AddPaths(paths []string) { u.selection.AddPaths(paths) }

// ReceiveShare handles items from the system share sheet.
func (u *UI) ReceiveShare(s giode.SharedContent) { u.selection.ReceiveShare(s) }
