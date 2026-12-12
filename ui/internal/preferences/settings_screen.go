package preferences

import (
	"context"
	"easysend/internal/settings"
	"easysend/ui/internal/design"

	"gioui.org/layout"
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/notification"
	"github.com/xmhrnx/giode/v2/ui/components/input"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"
	"github.com/xmhrnx/giode/v2/ui/components/segmented"
	"github.com/xmhrnx/giode/v2/ui/components/toggle"
)

// Screen edits the
type Screen struct {
	dialog *languageDialog
	u      *Actions
	scroll *scroll.Scroll

	report, donate *giode.ButtonElement
	copyLog        *giode.ButtonElement
	privacy        *giode.ButtonElement

	name     *input.Input
	language *giode.ButtonElement
	theme    *segmented.Control
	accent   *accentPicker

	folder     *giode.ButtonElement
	openFolder *giode.ButtonElement
	accept     *segmented.Control
	requirePIN *toggle.Switch
	pin        *input.Input
	notify     *toggle.Switch
	clearSent  *toggle.Switch
	background *toggle.Switch

	login, minTray, closeTray, hidden *toggle.Switch

	discoverable, upnp *toggle.Switch
	publicURL          *input.Input
	rendezvous, relay  *input.Input
}

func New(u *Actions) *Screen {
	s := &Screen{u: u, dialog: newLanguageDialog(u), accent: newAccentPicker(u)}
	cur := u.Engine.Settings.Get()
	update := u.UpdateSettings
	field := func(placeholder, value string, save func(string)) *input.Input {
		in := giode.Input.Text(placeholder, giode.Styles{Background: design.Surface2, BorderColor: "theme.border", BorderRadius: 10, Color: "theme.text"})
		in.SetText(value)
		in.Submit(save)
		in.OnBlur(func() { save(in.Text()) })
		return in
	}
	sw := func(on bool, fn func(bool)) *toggle.Switch {
		t := design.NewSwitch("", giode.Styles{}).OnChange(fn)
		t.SetChecked(on)
		return t
	}

	s.name = field(design.Tr("Device name"), cur.DeviceName, func(v string) {
		if v != "" && v != u.Engine.Settings.Get().DeviceName {
			update(func(st *settings.Settings) { st.DeviceName = v })
			u.Toast(giode.ToastSuccess, design.Tr("Name updated"))
		}
	})
	s.language = design.SoftButton(languageName(cur.Language), "globe", func() { s.dialog.open() })
	s.theme = giode.Input.Segmented(design.Tr("System"), design.Tr("Dark"), design.Tr("Light")).OnChange(func(i int) {
		update(func(st *settings.Settings) { st.Theme = settings.Theme(i) })
		u.ApplyTheme()
	})
	s.theme.SetSelected(int(cur.Theme))
	s.theme.Styles(giode.Styles{Width: -1})

	s.folder = design.SoftButton(design.Tr("Change…"), "folder", s.pickFolder)
	s.openFolder = design.SoftButton(design.Tr("Open"), "external", u.openReceivedFolder)
	s.accept = giode.Input.Segmented(design.Tr("Ask"), design.Tr("Favorites"), design.Tr("Everyone")).OnChange(func(i int) {
		update(func(st *settings.Settings) { st.AutoAccept = settings.AutoAccept(i) })
	})
	s.accept.SetSelected(int(cur.AutoAccept))
	s.accept.Styles(giode.Styles{Width: -1})
	s.pin = field(design.Tr("PIN"), cur.PIN, func(v string) { update(func(st *settings.Settings) { st.PIN = v }) })
	s.pin.Keyboard(giode.KeyboardNumeric)
	s.requirePIN = sw(cur.RequirePIN, func(on bool) { update(func(st *settings.Settings) { st.RequirePIN = on }) })
	s.notify = sw(cur.Notifications, func(on bool) {
		update(func(st *settings.Settings) { st.Notifications = on })
		if on {
			go s.allowNotifications()
		}
	})
	s.clearSent = sw(!cur.KeepAfterSend, func(on bool) { update(func(st *settings.Settings) { st.KeepAfterSend = !on }) })
	s.background = sw(!cur.NoBackground, func(on bool) { update(func(st *settings.Settings) { st.NoBackground = !on }) })

	s.login = sw(u.App.LaunchAtLogin(), func(on bool) {
		if err := u.App.SetLaunchAtLogin(on); err != nil {
			u.Toast(giode.ToastError, design.Tr("Couldn't change start at login: {error}", "error", err.Error()))
			s.login.SetChecked(u.App.LaunchAtLogin())
		}
	})
	s.minTray = sw(cur.MinimizeToTray, func(on bool) {
		update(func(st *settings.Settings) { st.MinimizeToTray = on })
		u.App.SetMinimizeToTray(on)
	})
	s.closeTray = sw(cur.CloseToTray, func(on bool) {
		update(func(st *settings.Settings) { st.CloseToTray = on })
		u.App.SetCloseToTray(on)
	})
	s.hidden = sw(cur.StartHidden, func(on bool) { update(func(st *settings.Settings) { st.StartHidden = on }) })

	s.discoverable = sw(cur.Discoverable, func(on bool) { update(func(st *settings.Settings) { st.Discoverable = on }) })
	s.upnp = sw(cur.UPnP, func(on bool) { update(func(st *settings.Settings) { st.UPnP = on }) })
	s.publicURL = field("https://files.example.com", cur.PublicURL, func(v string) { update(func(st *settings.Settings) { st.PublicURL = v }) })
	s.rendezvous = field(design.Tr("Default ({host})", "host", "relay.magic-wormhole.io"), cur.RendezvousURL, func(v string) { update(func(st *settings.Settings) { st.RendezvousURL = v }) })
	s.relay = field(design.Tr("Default ({host})", "host", "transit.magic-wormhole.io"), cur.TransitRelay, func(v string) { update(func(st *settings.Settings) { st.TransitRelay = v }) })

	s.report = design.SoftButton(design.Tr("Report…"), "report", u.Help.Report)
	s.donate = design.PrimaryButton(design.Tr("Donate"), "heart", u.Help.Donate)
	s.copyLog = design.SoftButton(design.Tr("Copy"), "copy", func() {
		u.App.SetClipboard(u.NetworkLog())
		u.Toast(giode.ToastSuccess, design.Tr("Networking log copied"))
	})
	s.privacy = design.SoftButton(design.Tr("Privacy policy"), "shield", u.OpenPrivacyPolicy)
	s.scroll = giode.Scroll(s.content, design.ScrollStyles)
	return s
}

func (s *Screen) Layout(gtx layout.Context) layout.Dimensions { return s.scroll.Layout(gtx) }

// allowNotifications asks for the system's permission when notifications
// are turned on, and says how to allow them when the user said no before.
func (s *Screen) allowNotifications() {
	ok, err := notification.RequestPermission(context.Background(), s.u.App)
	if err == nil && !ok {
		s.u.App.Post(func() {
			s.u.Toast(giode.ToastInfo, design.Tr("Notifications are off for EasySend in the system settings"))
		})
	}
}
