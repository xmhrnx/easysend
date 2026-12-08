// Package engine runs EasySend's services - nearby transfers, browser
// links and internet transfers - and exposes their state to the UI. It
// has no UI code; the UI reads snapshots and calls actions.
package engine

import (
	"context"
	"easysend/internal/diag"
	"easysend/internal/foldersync"
	"easysend/internal/localsend"
	"easysend/internal/netutil"
	"easysend/internal/settings"
	"easysend/internal/transfer"
	"easysend/internal/webshare"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// Start loads the settings and starts every service.
func Start(cfg Config) (*Engine, error) {
	if err := os.MkdirAll(cfg.DataDir, 0o700); err != nil {
		return nil, err
	}
	st, err := settings.Open(cfg.DataDir, cfg.DownloadDir)
	if err != nil {
		return nil, fmt.Errorf("settings: %w", err)
	}
	if cfg.FixedDownloadDir && st.Get().DownloadDir != cfg.DownloadDir {
		if err := st.Update(func(s *settings.Settings) { s.DownloadDir = cfg.DownloadDir }); err != nil {
			return nil, fmt.Errorf("settings: %w", err)
		}
	}
	e := &Engine{cfg: cfg, Settings: st}
	e.Transfers = transfer.NewRegistry(cfg.DataDir, e.changed)

	cert, fp, err := localsend.LoadOrCreateCert(cfg.DataDir)
	if err != nil {
		return nil, fmt.Errorf("certificate: %w", err)
	}
	s := st.Get()
	e.sync, err = foldersync.New(foldersync.Config{
		Dir:      filepath.Join(cfg.DataDir, "sync"),
		Self:     fp,
		Name:     func() string { return e.Settings.Get().DeviceName },
		Client:   func(peer string) *http.Client { return e.node.PinnedClient(peer) },
		Resolve:  e.resolveDevice,
		PeerFP:   localsend.PeerFingerprint,
		OnInvite: e.onSyncInvite,
		OnChange: e.changed,
	})
	if err != nil {
		return nil, err
	}
	e.node, err = localsend.Start(localsend.Config{
		Self:         e.selfInfo,
		Cert:         &cert,
		Fingerprint:  fp,
		Port:         s.Port,
		PIN:          e.receivePIN,
		Discoverable: func() bool { return e.Settings.Get().Discoverable },
		Accept:       e.accept,
		OnText:       e.onNearbyText,
		OnDevices:    e.changed,
		Routes:       e.sync.Routes,
	})
	if err != nil {
		return nil, fmt.Errorf("nearby sharing: %w", err)
	}
	e.web, err = webshare.Start(webshare.Config{
		Port:        s.WebPort,
		Device:      func() string { return e.Settings.Get().DeviceName },
		Transfers:   e.Transfers,
		SaveDir:     func() string { return e.Settings.Get().DownloadDir },
		DropEnabled: func() bool { return e.Settings.Get().BrowserDrop },
		DropPIN:     func() string { return e.Settings.Get().DropPIN },
		DropToken:   func() string { return e.Settings.Get().DropToken },
		OnText:      e.onBrowserText,
		OnReceived:  e.onReceived,
	})
	if err != nil {
		return nil, errors.Join(fmt.Errorf("browser sharing: %w", err), e.node.Close())
	}
	e.applyPublic()
	e.sync.Start()
	diag.Logf("adapters:\n%s", netutil.Describe())
	diag.Logf("links use %s; nearby port %d, browser port %d", e.LANBase(), e.node.Port(), e.web.Port())
	go func() {
		time.Sleep(1500 * time.Millisecond)
		if len(e.node.Devices()) == 0 {
			e.Refresh()
		}
	}()
	return e, nil
}

// Resume reopens the listening sockets, which iOS takes back while the
// app is suspended: call it when the app returns to the foreground.
func (e *Engine) Resume() {
	e.node.Resume()
	e.web.Resume()
	e.changed()
}

// Close stops every service.
func (e *Engine) Close() {
	// Stopping under the lock means keepMapped, which checks for that
	// under the lock, can't store a new mapping after m is read.
	e.mu.Lock()
	if e.stopNAT != nil {
		e.stopNAT()
		e.stopNAT = nil
	}
	m := e.mapping
	e.mapping = nil
	e.mu.Unlock()
	if m != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		_ = m.Remove(ctx)
		cancel()
	}
	e.relayOff()
	e.sync.Close()
	// Shutting down only stops the listeners; a failure is kept for
	// problem reports, as there is nothing left to do about it.
	if err := e.node.Close(); err != nil {
		diag.Logf("close nearby sharing: %v", err)
	}
	if err := e.web.Close(); err != nil {
		diag.Logf("close browser sharing: %v", err)
	}
}

func (e *Engine) changed() {
	if e.cfg.OnChange != nil {
		e.cfg.OnChange()
	}
}

func (e *Engine) notify(title, body string) {
	if e.cfg.Notify != nil && e.Settings.Get().Notifications {
		e.cfg.Notify(title, body)
	}
}

func (e *Engine) selfInfo() localsend.Info {
	model := e.cfg.DeviceModel
	return localsend.Info{Alias: e.Settings.Get().DeviceName, DeviceModel: &model, DeviceType: e.cfg.DeviceType}
}

func (e *Engine) receivePIN() string {
	s := e.Settings.Get()
	if s.RequirePIN {
		return s.PIN
	}
	return ""
}
