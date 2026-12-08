package natmap

import (
	"context"
	"fmt"
	"net"
	"strings"
	"time"
)

var searchTargets = []string{
	"urn:schemas-upnp-org:device:InternetGatewayDevice:1",
	"urn:schemas-upnp-org:device:InternetGatewayDevice:2",
	"urn:schemas-upnp-org:service:WANIPConnection:1",
}

func discover(ctx context.Context) (*gateway, error) {
	var lc net.ListenConfig
	conn, err := lc.ListenPacket(ctx, "udp4", ":0")
	if err != nil {
		return nil, fmt.Errorf("opening a socket for router discovery: %w", err)
	}
	defer conn.Close() //nolint:errcheck // only read from after the searches went out
	// Stop reading as soon as ctx is canceled, not only at its deadline.
	stop := context.AfterFunc(ctx, func() {
		conn.SetReadDeadline(time.Now()) //nolint:errcheck,gosec // fails only on a closed socket, which ends the read anyway
	})
	defer stop()
	dst := &net.UDPAddr{IP: net.IPv4(239, 255, 255, 250), Port: 1900}
	for _, st := range searchTargets {
		msg := "M-SEARCH * HTTP/1.1\r\nHOST: 239.255.255.250:1900\r\nST: " + st + "\r\nMAN: \"ssdp:discover\"\r\nMX: 2\r\n\r\n"
		// A lost search is like an unanswered one: the reads below time out.
		_, _ = conn.WriteTo([]byte(msg), dst)
	}
	deadline := time.Now().Add(3 * time.Second)
	if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
		deadline = d
	}
	if err := conn.SetReadDeadline(deadline); err != nil {
		return nil, fmt.Errorf("router discovery: %w", err)
	}
	buf := make([]byte, 4096)
	tried := map[string]bool{}
	for {
		n, _, err := conn.ReadFrom(buf)
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			return nil, ErrNoGateway
		}
		loc := header(string(buf[:n]), "location")
		if loc == "" || tried[loc] {
			continue
		}
		tried[loc] = true
		if gw, err := describe(ctx, loc); err == nil {
			return gw, nil
		}
	}
}

func header(resp, name string) string {
	for line := range strings.SplitSeq(resp, "\r\n") {
		k, v, ok := strings.Cut(line, ":")
		if ok && strings.EqualFold(strings.TrimSpace(k), name) {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
