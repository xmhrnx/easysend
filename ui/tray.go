package ui

import (
	"easysend/assets"
	"easysend/internal/settings"
	"easysend/ui/internal/design"
	"easysend/ui/internal/navigation"
	"runtime"

	"github.com/xmhrnx/giode/v2"
)

// SetupTray puts EasySend in the system tray (menu bar on macOS).
func (u *UI) SetupTray() {
	if !giode.TraySupported() {
		return
	}
	t := u.app.Tray().SetTooltip("EasySend")
	if runtime.GOOS == "darwin" {
		t.SetTemplateIcon(assets.TrayTemplate)
	} else {
		t.SetIcon(assets.Tray)
	}
	u.refreshTrayMenu()
}

// refreshTrayMenu rebuilds the tray menu (check marks follow settings).
func (u *UI) refreshTrayMenu() {
	if !giode.TraySupported() {
		return
	}
	s := u.eng.Settings.Get()
	show := func(sc navigation.Screen) func() {
		return func() {
			u.Go(sc)
			u.app.ShowWindow()
		}
	}
	items := []giode.TrayItem{
		giode.TrayAction(design.Tr("Open EasySend"), u.app.ShowWindow),
		giode.TraySeparator(),
		giode.TrayAction(design.Tr("Send files…"), func() {
			show(navigation.Send)()
			u.selection.PickFiles()
		}),
		giode.TrayAction(design.Tr("Send clipboard text"), func() {
			show(navigation.Send)()
			u.selection.PasteText()
		}),
		giode.TrayAction(design.Tr("Receive…"), show(navigation.Receive)),
		giode.TrayAction(design.Tr("Activity"), show(navigation.Activity)),
		giode.TraySeparator(),
		giode.TrayCheckbox(design.Tr("Visible to nearby devices"), s.Discoverable, func() {
			u.updateSettings(func(st *settings.Settings) { st.Discoverable = !st.Discoverable })
			u.refreshTrayMenu()
		}),
		giode.TrayCheckbox(design.Tr("Receive from browsers"), s.BrowserDrop, func() {
			u.updateSettings(func(st *settings.Settings) { st.BrowserDrop = !st.BrowserDrop })
			u.refreshTrayMenu()
		}),
		giode.TraySeparator(),
	}
	items = append(items, supportItems(u)...)
	items = append(items, giode.TraySeparator(), giode.TrayAction(design.Tr("Quit EasySend"), u.app.Quit))
	u.app.Tray().SetMenu(items...)
}

// supportItems are the tray's report and donate entries, where they apply.
func supportItems(u *UI) []giode.TrayItem {
	var items []giode.TrayItem
	open := func(fn func()) func() {
		return func() {
			u.Go(navigation.Settings)
			u.app.ShowWindow()
			fn()
		}
	}
	if canReport() {
		items = append(items, giode.TrayAction(design.Tr("Report a problem…"), open(u.help.Report)))
	}
	if u.help.CanDonate() {
		items = append(items, giode.TrayAction(design.Tr("Support EasySend…"), u.help.Donate))
	}
	return items
}
