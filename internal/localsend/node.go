package localsend

import (
	"context"
	"crypto/tls"
	"easysend/internal/diag"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

// Config sets up a Node.
type Config struct {
	// Self returns this device's current alias, model and type; the node
	// fills in the fingerprint, port and protocol.
	Self func() Info
	// Cert is the TLS certificate; nil serves plain HTTP.
	Cert *tls.Certificate
	// Fingerprint identifies this device.
	Fingerprint string
	// Port to listen on (0: the LocalSend default, -1: any); another is
	// chosen when it's taken.
	Port int
	// PIN returns the PIN senders must give, or "" for none.
	PIN func() string
	// Discoverable reports whether to answer discovery.
	Discoverable func() bool
	// Accept decides on an offered transfer, blocking until the user
	// answers. It returns a nil Sink to decline.
	Accept func(ctx context.Context, in Incoming) Sink
	// OnText decides on a text message (a text-only transfer), blocking
	// until the user answers like Accept; false declines it.
	OnText func(ctx context.Context, from Device, text string) bool
	// OnDevices runs after the device list changes.
	OnDevices func()
	// Routes adds EasySend's own endpoints (folder sync) to the server,
	// beside the LocalSend ones. Handlers learn who's asking with
	// PeerFingerprint.
	Routes func(mux *http.ServeMux)
}

// Node is a LocalSend peer: a server for incoming transfers, discovery and
// a client for sending.
type Node struct {
	cfg      Config
	sockMu   sync.Mutex // guards ln and disc, which Resume replaces
	ln       net.Listener
	srv      *http.Server
	client   *http.Client
	port     atomic.Int32 // Resume may change it
	protocol string

	mu      sync.Mutex
	devices map[string]*Device
	// sessions are the incoming transfers, by ID: several at once, from
	// one sender or several.
	sessions map[string]*session

	disc   *discovery
	closed bool // guarded by sockMu: Resume does nothing after Close

	pinnedMu sync.Mutex
	pinned   map[string]*http.Client // PinnedClient's clients, by fingerprint
}

// Protocols a node serves, as Info.Protocol spells them.
const (
	protoHTTP  = "http"
	protoHTTPS = "https"
)

// Start listens and begins discovery.
func Start(cfg Config) (*Node, error) {
	n := &Node{cfg: cfg, devices: map[string]*Device{}, sessions: map[string]*session{}, pinned: map[string]*http.Client{}, protocol: protoHTTP}
	if cfg.Cert != nil {
		n.protocol = protoHTTPS
	}
	port := cfg.Port
	switch {
	case port == 0:
		port = DefaultPort
	case port < 0:
		port = 0 // any free port (tests)
	}
	n.client = newClient()
	// No read or write timeout: uploads run as long as the file takes, and
	// prepare-upload waits for the user to answer. Idle keep-alive
	// connections are closed, though, so peers can't pile them up.
	n.srv = &http.Server{Handler: n.routes(), ReadHeaderTimeout: 15 * time.Second, IdleTimeout: 2 * time.Minute}
	if err := n.listen(port); err != nil {
		return nil, err
	}
	n.disc = startDiscovery(n)
	return n, nil
}

// listen opens the TCP listener on port (any free port when it's taken)
// and serves on it.
func (n *Node) listen(port int) error {
	// Every interface: peers on the local network connect to whichever
	// address of this device they found.
	var lc net.ListenConfig
	ln, err := lc.Listen(context.Background(), "tcp", ":"+strconv.Itoa(port))
	if err != nil {
		diag.Logf("nearby: TCP port %d unavailable (%v); using another", port, err)
		ln, err = lc.Listen(context.Background(), "tcp", ":0")
		if err != nil {
			return fmt.Errorf("no TCP port to listen on: %w", err)
		}
	}
	addr, ok := ln.Addr().(*net.TCPAddr)
	if !ok {
		ln.Close() //nolint:errcheck,gosec // closing a listener we're abandoning; the address error is what's reported
		return fmt.Errorf("listener has a %T address, not TCP", ln.Addr())
	}
	n.port.Store(int32(addr.Port)) //nolint:gosec // G115: a TCP port fits in 16 bits
	diag.Logf("nearby: listening on TCP %d (%s)", n.Port(), n.protocol)
	if n.cfg.Cert != nil {
		// Clients may present their own certificate (EasySend does, for
		// folder sync); it isn't required, and LocalSend's don't.
		ln = tls.NewListener(ln, &tls.Config{Certificates: []tls.Certificate{*n.cfg.Cert}, MinVersion: tls.VersionTLS12, ClientAuth: tls.RequestClientCert})
	}
	n.ln = ln
	go func() {
		if err := n.srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) && !errors.Is(err, net.ErrClosed) {
			diag.Logf("nearby: server stopped: %v", err)
		}
	}()
	return nil
}

// Resume replaces the listener and discovery's socket. iOS takes the
// sockets of a suspended app back, so after it comes to the foreground
// nothing would answer on the old ones: senders get "connection
// refused". Transfers already connected keep their own connections.
func (n *Node) Resume() {
	n.sockMu.Lock()
	defer n.sockMu.Unlock()
	if n.closed {
		return
	}
	if n.ln != nil {
		n.ln.Close() //nolint:errcheck,gosec // the old socket is dead or about to be replaced; nothing to do on failure
	}
	if err := n.listen(n.Port()); err != nil {
		diag.Logf("nearby: %v", err)
		n.ln = nil
	}
	n.disc.close()
	n.disc = startDiscovery(n)
	diag.Logf("nearby: sockets reopened after resuming")
}

func (n *Node) discovery() *discovery {
	n.sockMu.Lock()
	defer n.sockMu.Unlock()
	return n.disc
}

func newClient() *http.Client {
	tr := &http.Transport{
		// Peers use self-signed certificates, as in LocalSend.
		TLSClientConfig:     &tls.Config{InsecureSkipVerify: true}, //nolint:gosec // G402: peers use self-signed certificates; LocalSend checks none either
		DialContext:         (&net.Dialer{Timeout: 3 * time.Second}).DialContext,
		TLSHandshakeTimeout: 4 * time.Second,
		MaxIdleConnsPerHost: 4,
	}
	return &http.Client{Transport: tr}
}

// Close stops the node: discovery, the server and the incoming
// transfers, which end canceled.
func (n *Node) Close() error {
	n.sockMu.Lock()
	n.closed = true
	disc := n.disc
	n.sockMu.Unlock()
	disc.close()
	// Before the shutdown: it waits for handlers, and prepare-upload ones
	// may be waiting for the user.
	n.cancelSession("", ErrCanceled)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	var err error
	if n.srv.Shutdown(ctx) != nil {
		// Still busy after the grace period: a handler that ignores its
		// context, or a connection a peer opened but hasn't used yet,
		// which Shutdown waits seconds for. Cut them off.
		err = n.srv.Close()
	}
	n.client.CloseIdleConnections()
	n.pinnedMu.Lock()
	for _, c := range n.pinned {
		c.CloseIdleConnections()
	}
	n.pinnedMu.Unlock()
	if err != nil {
		return fmt.Errorf("stopping the server: %w", err)
	}
	return nil
}

// Port is the port the node listens on.
func (n *Node) Port() int { return int(n.port.Load()) }

// Protocol is "https" or "http".
func (n *Node) Protocol() string { return n.protocol }

// Self returns this device's full info.
func (n *Node) Self() Info {
	info := n.cfg.Self()
	info.Version = ProtocolVer
	info.Fingerprint = n.cfg.Fingerprint
	info.Port = n.Port()
	info.Protocol = n.protocol
	return info
}
