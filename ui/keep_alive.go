package ui

import (
	"easysend/ui/internal/design"
	"log"
	"runtime"
	"time"

	"github.com/xmhrnx/giode/v2/system/power"
)

// ReceivesInBackground says whether the app should keep receiving after
// it leaves the screen: visible to nearby devices, and not turned off
// in Settings.
func (u *UI) ReceivesInBackground() bool {
	s := u.eng.Settings.Get()
	return s.Discoverable && !s.NoBackground
}

// KeepAliveWhileTransferring keeps the app running (phones: a foreground
// service; desktops: no idle sleep) while transfers are in progress. It
// returns when stop is closed.
func (u *UI) KeepAliveWhileTransferring(stop <-chan struct{}) {
	t := time.NewTicker(2 * time.Second)
	defer t.Stop()
	k := keepAlive{u: u}
	defer k.releaseAll()
	for {
		select {
		case <-stop:
			return
		case <-t.C:
		}
		k.update()
	}
}

// keepAlive is what KeepAliveWhileTransferring holds: the release
// functions of its keep-alives (nil when not held) and whether it keeps
// the screen on.
type keepAlive struct {
	u                *UI
	transfers, ready func()
	screenOn         bool
}

// update takes or lets go of each keep-alive as the app's state asks.
func (k *keepAlive) update() {
	if runtime.GOOS == "ios" {
		k.updateScreen()
	}
	// On Android a foreground service keeps EasySend reachable after
	// it leaves the screen, so requests arrive (and notify) without
	// opening the app.
	k.ready = k.hold(k.ready, runtime.GOOS == "android" && k.u.ReceivesInBackground(), design.Tr("Ready to receive from nearby devices"))
	k.transfers = k.hold(k.transfers, k.transferring(), design.Tr("Transferring files"))
}

// updateScreen keeps the screen on while EasySend serves links. iOS
// freezes EasySend soon after it leaves the screen - the iPhone locking
// itself included - and a frozen app can't serve its links: keep the
// screen on while a link is shared or browser uploads are on, so the
// other device can still reach it.
func (k *keepAlive) updateScreen() {
	serving := len(k.u.eng.Shares()) > 0 || k.u.eng.Settings.Get().BrowserDrop
	if serving == k.screenOn {
		return
	}
	if err := power.KeepScreenOn(k.u.app, serving); err != nil {
		log.Printf("keep screen on: %v", err)
		return
	}
	k.screenOn = serving
}

// transferring reports whether any transfer is still going.
func (k *keepAlive) transferring() bool {
	for _, t := range k.u.eng.Transfers.List() {
		if !t.Status.Finished() {
			return true
		}
	}
	return false
}

// hold takes a keep-alive showing reason (translated) when want is true and none is
// held (release is nil), lets go of it when want is false, and returns
// the release function now held.
func (k *keepAlive) hold(release func(), want bool, reason string) func() {
	switch {
	case want && release == nil:
		r, err := power.KeepAlive(k.u.app, reason)
		if err != nil {
			log.Printf("keep alive: %v", err)
			return nil
		}
		return r
	case !want && release != nil:
		release()
		return nil
	}
	return release
}

// releaseAll lets go of every keep-alive held.
func (k *keepAlive) releaseAll() {
	if k.transfers != nil {
		k.transfers()
	}
	if k.ready != nil {
		k.ready()
	}
}
