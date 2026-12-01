// Package relay lets people on other networks open this device's browser
// links. The relay (relay/, a Cloudflare Worker) only introduces them:
// the browser and this device exchange connection details through it,
// then connect directly (WebRTC) and the files go straight from here to
// the browser. Nothing passes through the relay. Where the two can't
// connect directly the download doesn't start, and the page says why.
package relay

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"time"

	"nhooyr.io/websocket"

	"easysend/internal/diag"
	"easysend/internal/webshare"
)

// Shares is what this device offers: its browser links.
type Shares interface {
	RemoteOpen(token, pin string) (webshare.RemoteShare, error)
	RemoteRead(token string, idx int, off int64, p []byte) (int, error)
	RemoteDownload(token string, idx int, peer string) string
	RemoteBytes(id string, n int64)
	RemoteDone(token, id string, err error)
}

// Config sets up a Client.
type Config struct {
	// Base is the relay's address ("https://easysend-relay.example.dev").
	Base string
	// Device and Secret identify this device to the relay: Device in its
	// links, Secret proving it's the one that claimed Device.
	Device, Secret string
	// Shares answers the browsers.
	Shares Shares
	// OnChange runs when the connection comes up or goes down.
	OnChange func()
}

// Client keeps this device reachable through the relay until its
// context ends.
type Client struct {
	cfg Config
	mu  sync.Mutex
	up  bool
}

// New makes a client; Run connects it.
func New(cfg Config) *Client { return &Client{cfg: cfg} }

// Up reports whether the relay connection is open.
func (c *Client) Up() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.up
}

// URL is the page for a link's token, which a browser opens anywhere.
func (c *Client) URL(token string) string {
	return strings.TrimRight(c.cfg.Base, "/") + "/d/" + c.cfg.Device + "/" + token
}

func (c *Client) setUp(up bool) {
	c.mu.Lock()
	changed := c.up != up
	c.up = up
	c.mu.Unlock()
	if changed && c.cfg.OnChange != nil {
		c.cfg.OnChange()
	}
}

// Run connects, and reconnects after failures, until ctx ends.
func (c *Client) Run(ctx context.Context) {
	wait := time.Second
	for ctx.Err() == nil {
		start := time.Now()
		err := c.session(ctx)
		c.setUp(false)
		if ctx.Err() != nil {
			return
		}
		diag.Logf("relay: disconnected: %v", err)
		if time.Since(start) > time.Minute {
			wait = time.Second
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
		wait = min(wait*2, 30*time.Second)
	}
}

// message is what the relay and this device say to each other: a
// browser arriving (open) or leaving (close), and connection details
// (sig) to or from one.
type message struct {
	T   string          `json:"t"`
	SID string          `json:"sid,omitempty"`
	D   json.RawMessage `json:"d,omitempty"`
}

// maxPeers is how many browsers can be connected at once.
const maxPeers = 8

func (c *Client) session(ctx context.Context) error {
	ws := strings.Replace(strings.TrimRight(c.cfg.Base, "/"), "http", "ws", 1) + "/connect/" + c.cfg.Device
	dctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	conn, _, err := websocket.Dial(dctx, ws, &websocket.DialOptions{HTTPHeader: map[string][]string{"Authorization": {"Bearer " + c.cfg.Secret}}})
	cancel()
	if err != nil {
		return err
	}
	defer conn.CloseNow()
	conn.SetReadLimit(256 << 10)
	c.setUp(true)
	diag.Logf("relay: connected")

	sctx, stop := context.WithCancel(ctx)
	defer stop()
	var wmu sync.Mutex
	send := func(m message) {
		b, _ := json.Marshal(m)
		wmu.Lock()
		defer wmu.Unlock()
		wctx, cancel := context.WithTimeout(sctx, 10*time.Second)
		defer cancel()
		_ = conn.Write(wctx, websocket.MessageText, b)
	}
	go func() { // keep the connection from idling out
		t := time.NewTicker(25 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-sctx.Done():
				return
			case <-t.C:
				wmu.Lock()
				err := conn.Write(sctx, websocket.MessageText, []byte("ping"))
				wmu.Unlock()
				if err != nil {
					conn.CloseNow()
					return
				}
			}
		}
	}()

	peers := map[string]*peer{}
	defer func() {
		for _, p := range peers {
			p.close()
		}
	}()
	for {
		_, raw, err := conn.Read(sctx)
		if err != nil {
			return err
		}
		var m message
		if json.Unmarshal(raw, &m) != nil {
			continue // "pong"
		}
		switch m.T {
		case "sig":
			p := peers[m.SID]
			if p == nil {
				if len(peers) >= maxPeers {
					continue
				}
				sid := m.SID
				p, err = newPeer(sctx, c.cfg.Shares, func(d any) {
					b, _ := json.Marshal(d)
					send(message{T: "sig", SID: sid, D: b})
				})
				if err != nil {
					diag.Logf("relay: browser connection: %v", err)
					continue
				}
				peers[sid] = p
			}
			p.signal(m.D)
		case "close":
			if p := peers[m.SID]; p != nil && !p.connected() {
				p.close()
				delete(peers, m.SID)
			}
		}
		// Connections that ended go.
		for sid, p := range peers {
			if p.done() {
				delete(peers, sid)
			}
		}
	}
}
