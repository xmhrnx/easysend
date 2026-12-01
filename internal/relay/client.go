// Package relay connects this device to EasySend's relay, so people on
// other networks can open its browser links: the relay passes their
// requests here over a WebSocket, and this device streams the answers
// back. Nothing is stored on the relay.
package relay

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"nhooyr.io/websocket"

	"easysend/internal/diag"
)

// Config sets up a Client.
type Config struct {
	// Base is the relay's address ("https://easysend-relay.example.dev").
	Base string
	// Device and Secret identify this device to the relay: Device in its
	// links, Secret proving it's the one that claimed Device.
	Device, Secret string
	// Handler answers the requests: the browser pages.
	Handler http.Handler
	// OnChange runs when the connection comes up or goes down.
	OnChange func()
}

// Client keeps a connection to the relay until its context ends.
type Client struct {
	cfg  Config
	http *http.Client
	mu   sync.Mutex
	up   bool
}

// New makes a client; Run connects it.
func New(cfg Config) *Client {
	return &Client{cfg: cfg, http: &http.Client{}}
}

// Up reports whether the relay connection is open.
func (c *Client) Up() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.up
}

// URL is where the relay serves path of this device's pages.
func (c *Client) URL(path string) string {
	return strings.TrimRight(c.cfg.Base, "/") + "/d/" + c.cfg.Device + path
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

type request struct {
	T  string            `json:"t"`
	ID string            `json:"id"`
	M  string            `json:"m"`
	P  string            `json:"p"`
	Q  string            `json:"q"`
	H  map[string]string `json:"h"`
	B  string            `json:"b"`
}

func (c *Client) session(ctx context.Context) error {
	ws := strings.Replace(strings.TrimRight(c.cfg.Base, "/"), "http", "ws", 1) + "/connect/" + c.cfg.Device
	dctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	conn, _, err := websocket.Dial(dctx, ws, &websocket.DialOptions{HTTPHeader: http.Header{"Authorization": {"Bearer " + c.cfg.Secret}}})
	cancel()
	if err != nil {
		return err
	}
	defer conn.CloseNow()
	conn.SetReadLimit(64 << 10)
	c.setUp(true)
	diag.Logf("relay: connected")

	sctx, stop := context.WithCancel(ctx)
	defer stop()
	go func() { // keep the connection from idling out
		t := time.NewTicker(25 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-sctx.Done():
				return
			case <-t.C:
				if err := conn.Write(sctx, websocket.MessageText, []byte("ping")); err != nil {
					conn.CloseNow()
					return
				}
			}
		}
	}()
	for {
		_, msg, err := conn.Read(sctx)
		if err != nil {
			return err
		}
		var req request
		if json.Unmarshal(msg, &req) != nil || req.T != "req" {
			continue // "pong"
		}
		go c.serve(sctx, req)
	}
}

// allowed matches the relay's own rule: share pages and files only.
var (
	sharePath = regexp.MustCompile(`^/s/[A-Za-z0-9_-]+(/f/\d+|/zip)?$`)
	pinPath   = regexp.MustCompile(`^/s/[A-Za-z0-9_-]+/pin$`)
)

func allowed(method, path string) bool {
	switch {
	case sharePath.MatchString(path):
		return method == http.MethodGet || method == http.MethodHead
	case pinPath.MatchString(path):
		return method == http.MethodPost
	}
	return false
}

// serve answers one request from the relay with the browser pages.
func (c *Client) serve(ctx context.Context, req request) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	w := &writer{c: c, ctx: ctx, cancel: cancel, id: req.ID, header: http.Header{}}
	defer w.finish()
	if !allowed(req.M, req.P) {
		http.NotFound(w, nil)
		return
	}
	target := req.P
	if req.Q != "" {
		target += "?" + req.Q
	}
	r, err := http.NewRequestWithContext(ctx, req.M, target, strings.NewReader(req.B))
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	for k, v := range req.H {
		r.Header.Set(k, v)
	}
	r.RemoteAddr = "relay:0"
	r.RequestURI = target
	c.cfg.Handler.ServeHTTP(w, r)
}

// partSize is how much of a response goes in one POST to the relay,
// under Cloudflare's 100 MB limit on a request's body.
const partSize = 64 << 20

// writer streams a response to the relay in parts.
type writer struct {
	c      *Client
	ctx    context.Context
	cancel context.CancelFunc
	id     string
	header http.Header
	status int

	pipe   *io.PipeWriter
	sent   int64 // bytes in the current part
	done   chan error
	parts  int
	failed error
}

func (w *writer) Header() http.Header { return w.header }

func (w *writer) WriteHeader(code int) {
	if w.status == 0 {
		w.status = code
	}
}

func (w *writer) Write(p []byte) (int, error) {
	if w.failed != nil {
		return 0, w.failed
	}
	if w.status == 0 {
		w.status = http.StatusOK
	}
	n := 0
	for len(p) > 0 {
		if w.pipe == nil {
			w.startPart(false)
		}
		chunk := p
		if room := partSize - w.sent; int64(len(chunk)) > room {
			chunk = chunk[:room]
		}
		k, err := w.pipe.Write(chunk)
		n += k
		w.sent += int64(k)
		if err != nil {
			w.fail(err)
			return n, w.failed
		}
		p = p[k:]
		if w.sent >= partSize {
			if err := w.endPart(); err != nil {
				return n, err
			}
		}
	}
	return n, nil
}

// startPart opens the next POST, its body fed by the pipe.
func (w *writer) startPart(last bool) {
	pr, pw := io.Pipe()
	w.pipe, w.sent, w.done = pw, 0, make(chan error, 1)
	first := w.parts == 0
	w.parts++
	var body io.Reader = pr
	if last {
		body = bytes.NewReader(nil)
		pw.Close()
	}
	req, err := http.NewRequestWithContext(w.ctx, http.MethodPost, strings.TrimRight(w.c.cfg.Base, "/")+"/resp/"+w.c.cfg.Device+"/"+w.id, body)
	if err != nil {
		w.done <- err
		return
	}
	req.Header.Set("Authorization", "Bearer "+w.c.cfg.Secret)
	req.Header.Set("Content-Type", "application/octet-stream")
	if first {
		h := map[string]string{}
		for k, v := range w.header {
			if len(v) > 0 {
				h[strings.ToLower(k)] = v[0]
			}
		}
		hj, _ := json.Marshal(h)
		req.Header.Set("X-Status", itoa(w.status))
		req.Header.Set("X-Headers", string(hj))
	}
	if last {
		req.Header.Set("X-Last", "1")
	}
	go func() {
		resp, err := w.c.http.Do(req)
		if err == nil {
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				err = errors.New("relay answered " + resp.Status)
			}
		}
		if err != nil {
			pr.CloseWithError(err)
		}
		w.done <- err
	}()
}

// endPart finishes the current POST.
func (w *writer) endPart() error {
	if w.pipe == nil {
		return nil
	}
	w.pipe.Close()
	err := <-w.done
	w.pipe = nil
	if err != nil {
		w.fail(err)
		return err
	}
	return nil
}

func (w *writer) fail(err error) {
	if w.failed == nil {
		w.failed = err
		w.cancel() // the browser left: stop reading the file
	}
}

// finish ends the response: the last part tells the relay it's complete.
func (w *writer) finish() {
	if w.failed != nil {
		return
	}
	if w.status == 0 {
		w.status = http.StatusOK
	}
	if w.endPart() != nil {
		return
	}
	w.startPart(true)
	if err := <-w.done; err != nil {
		diag.Logf("relay: finishing a response: %v", err)
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [12]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
