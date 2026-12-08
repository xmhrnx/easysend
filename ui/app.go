// Package ui is EasySend's interface, built with Giode.
package ui

import (
	"bytes"
	"easysend/assets"
	"easysend/internal/engine"
	"easysend/internal/item"
	"easysend/internal/settings"
	"easysend/ui/platform"
	"image"

	_ "image/png" // logo decoding

	"gioui.org/layout"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/services/support"
	prop "github.com/xmhrnx/giode/v2/ui/styles/properties"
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

	current screen
	// items is what the user picked to send: the active group of the
	// send list (see send_groups.go).
	items  []item.Item
	groups [][]item.Item
	group  int

	frame     *windowFrame // the macOS title bar strip; nil elsewhere
	sidebar   *sidebar
	bottomNav *bottomNav
	send      *sendScreen
	receive   *receiveScreen
	sync      *syncScreen
	activity  *activityScreen
	settings  *settingsScreen

	incoming *incomingDialog
	pin      *pinDialog
	compose  *composeDialog
	address  *addressDialog
	language *languageDialog
	// Folder sync's sheets.
	newFolder   *newFolderDialog
	syncDevices *syncDevicesDialog
	confirm     *confirmDialog
	toasts      *giode.ToasterElement
	help        *support.Support // report form, donations
}

// New builds the interface for a running engine.
func New(app *giode.App, eng *engine.Engine) *UI {
	u := &UI{app: app, eng: eng}
	if img, _, err := image.Decode(bytes.NewReader(assets.Logo)); err == nil {
		u.logo = img
	}
	u.toasts = giode.Toaster().Placement(giode.ToastTopCenter).Max(3)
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
	u.send = newSendScreen(u)
	u.receive = newReceiveScreen(u)
	u.sync = newSyncScreen(u)
	u.activity = newActivityScreen(u)
	u.settings = newSettingsScreen(u)
	u.incoming = newIncomingDialog(u)
	u.pin = newPINDialog(u)
	u.compose = newComposeDialog(u)
	u.address = newAddressDialog(u)
	u.language = newLanguageDialog(u)
	u.newFolder = newNewFolderDialog(u)
	u.syncDevices = newSyncDevicesDialog(u)
	u.confirm = newConfirmDialog()
}

// SetLanguage switches the interface to a language code ("" for the
// system's) and builds the labels again.
func (u *UI) SetLanguage(code string) {
	ApplyLanguage(code)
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
	applyTheme(u.eng.Settings.Get(), dark)
}

// View is the root view, run every frame.
func (u *UI) View() giode.Element {
	page := u.page()
	overlays := []giode.Element{u.incoming, u.pin, u.compose, u.address, u.language, u.newFolder, u.syncDevices, u.confirm, u.help, u.toasts}
	// The app is drawn edge to edge (Config.EdgeToEdge): the page runs
	// under the status bar and home indicator, padded clear of them, and
	// on phones the tab bar floats over it.
	safe := giode.SafeArea()
	body := giode.Responsive(
		giode.Breakpoint{MaxWidth: 760, Name: "compact", View: func() giode.Element {
			return giode.Box(giode.Styles{Width: -1, Height: -1, Background: "theme.background"},
				toastInset(u, u.topInset()),
				giode.Box(giode.Styles{Width: -1, Height: -1, Padding: giode.Inset{Top: u.topInset(), Left: safe.Left, Right: safe.Right}}, page),
				giode.Box(giode.Styles{Position: giode.PositionAbsolute, Left: prop.Left(navMargin + safe.Left), Right: prop.Right(navMargin + safe.Right), Bottom: prop.Bottom(navBottom())}, u.bottomNav),
			)
		}},
		giode.Breakpoint{View: func() giode.Element {
			// The sidebar runs to the window's edges, keeping its content
			// clear of the system bars itself (see sidebar.Layout).
			return giode.Row(giode.Styles{Width: -1, Height: -1, Background: "theme.background", Wrap: giode.WrapNoWrap},
				toastInset(u, u.topInset()),
				u.sidebar,
				giode.Box(giode.Styles{FlexGrow: 1, Height: -1, Padding: giode.Inset{Top: u.topInset(), Right: safe.Right, Bottom: safe.Bottom}}, page),
			)
		}},
	)
	main := giode.Box(giode.Styles{Width: -1, Height: -1}, body)
	if u.frame != nil {
		// Over the top of the page and sidebar, which leave room for it.
		main = giode.Box(giode.Styles{Width: -1, Height: -1}, body,
			giode.Box(giode.Styles{Position: giode.PositionAbsolute, Top: giode.Flush, Left: giode.Flush, Width: -1}, u.frame))
	}
	// Overlays (sheets, toasts) place themselves relative to where they
	// sit, so each sits at the window's top-left, over the page: in the
	// column after a full-height page they started at the bottom edge,
	// and toasts asked to go to the top landed at the bottom.
	kids := []giode.Element{main}
	for _, o := range overlays {
		kids = append(kids, giode.Box(giode.Styles{Position: giode.PositionAbsolute, Top: giode.Flush, Left: giode.Flush, Width: -1, Height: -1}, o))
	}
	return giode.Box(giode.Styles{Width: -1, Height: -1}, kids...)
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
		u.toast(giode.ToastError, tr("Couldn't save settings: {error}", "error", err.Error()))
	}
}

// toast shows a short message.
func (u *UI) toast(kind giode.ToastKind, msg string) { u.toasts.Show(kind, msg) }

// toastInset keeps toasts top dp below the window's top edge: clear of
// the status bar on phones and the title bar on desktops. It's an
// element, so it applies only for the layout actually drawn: Responsive
// builds every breakpoint's view, and setting it in a view let the wide
// layout's inset win on phones too.
func toastInset(u *UI, top int) giode.Element {
	return giode.RawFunc(func(layout.Context) layout.Dimensions {
		u.toasts.Inset(giode.Inset{Top: top})
		return layout.Dimensions{}
	})
}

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
