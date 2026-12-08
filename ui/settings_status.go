package ui

import (
	"easysend/internal/engine"
	"strconv"

	"github.com/xmhrnx/giode/v2"
)

func (s *settingsScreen) upnpStatus() string {
	st := s.u.eng.Public()
	switch st.State {
	case engine.PublicReady:
		return tr("Working: reachable at {address} (UPnP).", "address", st.IP+":"+strconv.Itoa(st.Port))
	case engine.PublicWorking:
		return tr("Asking your router…")
	case engine.PublicUnavailable:
		return tr(st.Err)
	case engine.PublicOff:
	}
	return tr("Asks your router (UPnP) to open a port so links work from anywhere.")
}

func version() string {
	if giode.AppVersion != "" {
		return giode.AppVersion
	}
	return "1.0.0"
}
