package netutil

import (
	"net"
	"strings"
	"sync"
	"time"
)

// vpnNames are parts of the names of VPN and tunnel adapters.
var vpnNames = []string{
	"tun", "tap", "utun", "wg", "wireguard", "vpn", "ppp", "ipsec", "tailscale", "zerotier", "zt",
	"nordlynx", "proton", "mullvad", "expressvpn", "openvpn", "anyconnect", "globalprotect", "pangp",
	"fortinet", "forticlient", "cisco", "surfshark", "windscribe", "cloudflare", "warp",
}

// isVPNName reports whether an adapter's name looks like a VPN's.
func isVPNName(name string) bool {
	n := strings.ToLower(name)
	for _, v := range vpnNames {
		if strings.Contains(n, v) {
			return true
		}
	}
	return false
}

var vpnCache struct {
	sync.Mutex
	at time.Time
	on bool
}

// VPNOn reports whether this device's traffic goes through a VPN: the
// adapter carrying the default route is a VPN's. Such VPNs often hide
// the local network, so nearby devices can't see each other. A VPN that
// only carries some traffic (split tunneling) doesn't count. Results are
// reused for netsTTL: the UI asks every frame.
func VPNOn() bool {
	vpnCache.Lock()
	defer vpnCache.Unlock()
	if !vpnCache.at.IsZero() && time.Since(vpnCache.at) < netsTTL {
		return vpnCache.on
	}
	vpnCache.on, vpnCache.at = vpnOn(), time.Now()
	return vpnCache.on
}

func vpnOn() bool {
	route := routeIPv4()
	if len(route) == 0 {
		return false
	}
	ifaces, err := net.Interfaces()
	if err != nil {
		return false // Android denies the list: can't tell
	}
	for _, ifc := range ifaces {
		addrs, _ := ifc.Addrs()
		for _, a := range addrs {
			if ipn, ok := a.(*net.IPNet); ok && ipn.IP.Equal(route[0]) {
				return isVPNName(ifc.Name)
			}
		}
	}
	return false
}
