package preferences

import (
	"easysend/internal/engine"
	"easysend/ui/internal/design"
	"strconv"

	"github.com/xmhrnx/giode/v2"
)

func (s *Screen) upnpStatus() string {
	st := s.u.Engine.Public()
	switch st.State {
	case engine.PublicReady:
		return design.Tr("Working: reachable at {address} (UPnP).", "address", st.IP+":"+strconv.Itoa(st.Port))
	case engine.PublicWorking:
		return design.Tr("Asking your router…")
	case engine.PublicUnavailable:
		return design.Tr(st.Err)
	case engine.PublicOff:
	}
	return design.Tr("Asks your router (UPnP) to open a port so links work from anywhere.")
}

func version() string {
	if giode.AppVersion != "" {
		return giode.AppVersion
	}
	return "1.0.0"
}
