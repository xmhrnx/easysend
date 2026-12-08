package natmap

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type xmlService struct {
	ServiceType string `xml:"serviceType"`
	ControlURL  string `xml:"controlURL"`
}

type xmlDevice struct {
	Services []xmlService `xml:"serviceList>service"`
	Devices  []xmlDevice  `xml:"deviceList>device"`
}

type xmlRoot struct {
	URLBase string    `xml:"URLBase"`
	Device  xmlDevice `xml:"device"`
}

func describe(ctx context.Context, loc string) (*gateway, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, loc, nil)
	if err != nil {
		return nil, err
	}
	resp, err := (&http.Client{Timeout: 4 * time.Second}).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("router description: %s", resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("reading the router description: %w", err)
	}
	gw, err := parseDescription(loc, body)
	if err != nil {
		return nil, err
	}
	gw.localIP = localIPFor(ctx, req.URL.Host)
	return gw, nil
}

func parseDescription(loc string, body []byte) (*gateway, error) {
	var root xmlRoot
	if err := xml.Unmarshal(body, &root); err != nil {
		return nil, fmt.Errorf("parsing the router description: %w", err)
	}
	svc := findService(root.Device)
	if svc == nil {
		return nil, errors.New("router has no WAN connection service")
	}
	base := root.URLBase
	if base == "" {
		base = loc
	}
	bu, err := url.Parse(base)
	if err != nil {
		return nil, err
	}
	cu, err := bu.Parse(svc.ControlURL)
	if err != nil {
		return nil, err
	}
	return &gateway{controlURL: cu.String(), serviceType: svc.ServiceType}, nil
}

func findService(d xmlDevice) *xmlService {
	for i, s := range d.Services {
		if strings.Contains(s.ServiceType, "WANIPConnection") || strings.Contains(s.ServiceType, "WANPPPConnection") {
			return &d.Services[i]
		}
	}
	for _, c := range d.Devices {
		if s := findService(c); s != nil {
			return s
		}
	}
	return nil
}

// localIPFor is this device's address on the way to host ("ip" or
// "ip:port"), the one to map the port to: connecting a UDP socket picks
// the route without sending anything.
func localIPFor(ctx context.Context, host string) string {
	if _, _, err := net.SplitHostPort(host); err != nil {
		host = net.JoinHostPort(host, "80")
	}
	var d net.Dialer
	c, err := d.DialContext(ctx, "udp4", host)
	if err != nil {
		return ""
	}
	defer c.Close() //nolint:errcheck // nothing was sent on the socket
	ua, ok := c.LocalAddr().(*net.UDPAddr)
	if !ok {
		return ""
	}
	return ua.IP.String()
}
