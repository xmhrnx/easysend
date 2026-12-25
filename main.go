// EasySend sends files, folders and text between devices: nearby over the
// local network (LocalSend protocol), anywhere over the internet (Magic
// Wormhole), and to anyone with a browser through a link or QR code.
package main

import (
	"context"
	"easysend/assets"
	"easysend/internal/engine"
	"easysend/internal/memtrim"
	"easysend/internal/selfupdate"
	"easysend/internal/settings"
	"easysend/locales"
	"easysend/ui"
	"easysend/ui/fonts"
	"easysend/ui/platform"
	"image"
	"log"
	"net/url"
	"runtime"
	"sync/atomic"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/crash"
	"github.com/xmhrnx/giode/v2/system/notification"
	"github.com/xmhrnx/giode/v2/system/power"
)

//nolint:gocyclo // the giode.Config callbacks share main's locals (app, eng, u); split up, they'd need a state struct for no gain in clarity
func main() {
	if err := crash.Init(crash.Options{Version: giode.AppVersion}); err != nil {
		log.Printf("crash reports: %v", err)
	}
	if err := fonts.Load(); err != nil {
		log.Fatal(err)
	}
	if err := ui.LoadIcons(); err != nil {
		log.Fatal(err)
	}
	prefs, err := settings.Open(platform.DataDir(), platform.DownloadDir())
	if err != nil {
		log.Printf("settings: %v", err)
	}
	s := prefs.Get()
	startInTray := giode.StartInTrayAtLogin
	if s.StartHidden {
		startInTray = giode.StartInTrayAlways
	}

	// The services start in OnStartup, which only the first running
	// instance reaches; a second launch hands its files to it and exits.
	stop := make(chan struct{})
	discovery := &multicastLock{}
	var inBackground atomic.Bool        // the app has left the screen (OnBackground)
	var iosGrace atomic.Pointer[func()] // releases iOS's background time
	var (
		app *giode.App
		eng *engine.Engine
		u   *ui.UI
	)
	app = giode.New(giode.Config{
		Title: "EasySend",
		Intl:  &giode.IntlOptions{FS: locales.FS, Dir: ".", Fallback: "en"},
		// The saved language: giode.New sets the locale itself (to the
		// system's when this is empty), so setting it before New was lost.
		Locale:         s.Language,
		Size:           image.Pt(1180, 800),
		MinSize:        image.Pt(380, 560),
		Resizable:      true,
		Center:         true,
		NativeFrame:    ui.NativeFrame(), // the system's frame, in the app's colors
		EdgeToEdge:     true,             // pages run under the system bars; the tab bar floats (ui.View)
		Icon:           assets.Icon,
		Background:     "theme.background",
		StatusBar:      "theme.background",
		NavigationBar:  "theme.background",
		MinimizeToTray: s.MinimizeToTray,
		CloseToTray:    s.CloseToTray,
		StartInTray:    startInTray,
		SingleInstanceLock: &giode.SingleInstanceLock{
			UniqueID:     "app.easysend" + platform.Profile(),
			OnLaunchArgs: func(args []string) { u.AddPaths(args) },
		},
		OnShareReceived: func(s giode.SharedContent) { u.ReceiveShare(s) },
		OnOpenURL:       func(link *url.URL) { u.OpenLink(link) },
		OnBackground: func() {
			inBackground.Store(true)
			if u == nil || !u.ReceivesInBackground() {
				discovery.stop()
				return
			}
			// iOS gives a backgrounded app about 30 seconds; KeepAlive
			// asks for them, so a device picked just now can still send.
			if runtime.GOOS == "ios" {
				if release, err := power.KeepAlive(app, giode.Intl("Receiving")); err == nil {
					iosGrace.Store(&release)
				}
			}
		},
		OnForeground: func() {
			inBackground.Store(false)
			if r := iosGrace.Swap(nil); r != nil {
				(*r)()
			}
			discovery.start()
			// iOS takes back a suspended app's sockets; reopen them.
			if runtime.GOOS == "ios" && eng != nil {
				eng.Resume()
			}
		},
		ContextActions: []giode.ContextAction{
			{ID: "send", Label: giode.Intl("Send with EasySend"), Files: true, Folders: true},
		},
		OnContextAction:     func(_ string, paths []string) { u.AddPaths(paths) },
		OnFileDrop:          func(paths []string) { u.AddPaths(paths) },
		OnSystemThemeChange: func(bool) { u.ApplyTheme() },
		OnStartup: func() {
			eng, err = engine.Start(engine.Config{
				DataDir:     platform.DataDir(),
				DownloadDir: platform.DownloadDir(),
				// Phones can't pick a folder, and iOS moves the app's
				// container on each update: always use the current one.
				FixedDownloadDir: !platform.IsDesktop,
				DeviceModel:      deviceModel(),
				DeviceType:       platform.DeviceType,
				OnChange:         app.Invalidate,
				Notify: func(title, body string) {
					// While the app is in front, its own sheet shows the
					// request: a notification would only repeat it.
					if !inBackground.Load() && app.WindowVisible() && (!platform.IsDesktop || app.Focused()) {
						return
					}
					if err := notification.Notify(app, title, body); err != nil {
						log.Printf("notify: %v", err)
					}
				},
				Publish: publisher(app),
			})
			if err != nil {
				log.Fatal(err)
			}
			u = ui.New(app, eng)
			u.SetupTray()
			go u.KeepAliveWhileTransferring(stop)
			go memtrim.Run(stop)
			discovery.start()
			// Phones notify only from the background, where no permission
			// prompt can show: ask now, while EasySend is on screen. It
			// also lets Android show the "ready to receive" notification.
			if !platform.IsDesktop && eng.Settings.Get().Notifications {
				go func() { _, _ = notification.RequestPermission(context.Background(), app) }()
			}
			if platform.IsDesktop && platform.Profile() == "" {
				if err := app.InstallContextActions(); err != nil {
					log.Printf("context menu: %v", err)
				}
			}
		},
		OnShutdown: func() {
			close(stop)
			discovery.stop()
			if eng != nil {
				eng.Close()
			}
		},
	})
	if err := selfupdate.Updates.Run(app, func() giode.Element { return u.View() }); err != nil {
		log.Fatal(err)
	}
}
