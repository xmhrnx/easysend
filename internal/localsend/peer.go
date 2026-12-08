package localsend

import (
	"crypto/tls"
	"errors"
	"net"
	"net/http"
	"time"
)

// PeerFingerprint is the fingerprint of the certificate the client of r
// presented, or "" when it presented none (LocalSend clients don't).
// With pinned clients on both sides it identifies the device asking.
func PeerFingerprint(r *http.Request) string {
	if r.TLS == nil || len(r.TLS.PeerCertificates) == 0 {
		return ""
	}
	return fingerprint(r.TLS.PeerCertificates[0].Raw)
}

// ErrWrongPeer is a server whose certificate isn't the expected device's.
var ErrWrongPeer = errors.New("localsend: the device's certificate changed")

// PinnedClient talks to the device with fingerprint fp only: the server
// must present that certificate, and this device presents its own, so
// the server knows who asks (see PeerFingerprint). Callers bound each
// request with its context. Clients are kept per device, so their
// connections are reused rather than left idle on every call.
func (n *Node) PinnedClient(fp string) *http.Client {
	n.pinnedMu.Lock()
	defer n.pinnedMu.Unlock()
	if c, ok := n.pinned[fp]; ok {
		return c
	}
	conf := &tls.Config{
		// Self-signed certificates: checked against the fingerprint in
		// VerifyConnection instead of a certificate authority.
		InsecureSkipVerify: true, //nolint:gosec // G402: the certificate is pinned by fingerprint below
		MinVersion:         tls.VersionTLS12,
		// VerifyConnection, unlike VerifyPeerCertificate, also runs on
		// resumed sessions.
		VerifyConnection: func(cs tls.ConnectionState) error {
			if len(cs.PeerCertificates) == 0 || fingerprint(cs.PeerCertificates[0].Raw) != fp {
				return ErrWrongPeer
			}
			return nil
		},
	}
	if n.cfg.Cert != nil {
		conf.Certificates = []tls.Certificate{*n.cfg.Cert}
	}
	c := &http.Client{Transport: &http.Transport{
		TLSClientConfig:     conf,
		DialContext:         (&net.Dialer{Timeout: 3 * time.Second}).DialContext,
		TLSHandshakeTimeout: 4 * time.Second,
		MaxIdleConnsPerHost: 2,
		IdleConnTimeout:     90 * time.Second,
	}}
	n.pinned[fp] = c
	return c
}

// BaseURL is the device's server address, "https://ip:port".
func (d Device) BaseURL() string { return d.scheme() + "://" + d.Addr() }
