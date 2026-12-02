package relay

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/pion/webrtc/v4"

	"easysend/internal/diag"
	"easysend/internal/webshare"
)

// iceServers find this device's public address for the direct
// connection. There's no TURN server: nothing is relayed.
var iceServers = []webrtc.ICEServer{{URLs: []string{"stun:stun.cloudflare.com:3478", "stun:stun.l.google.com:19302"}}}

// peer is one browser's direct connection.
type peer struct {
	pc     *webrtc.PeerConnection
	shares Shares
	send   func(any)

	mu      sync.Mutex
	pending []webrtc.ICECandidateInit // candidates before the offer
	// answered is set once the answer went out; this device's candidates
	// wait for it, so the browser never gets one before the answer.
	answered bool
	outgoing []webrtc.ICECandidateInit
	isUp     atomic.Bool
	ended    atomic.Bool
}

// signal is the connection details a browser sends: its offer and its
// candidates.
type signal struct {
	T   string                   `json:"t"`
	SDP string                   `json:"sdp,omitempty"`
	C   *webrtc.ICECandidateInit `json:"c,omitempty"`
}

func newPeer(ctx context.Context, shares Shares, send func(any)) (*peer, error) {
	pc, err := webrtc.NewPeerConnection(webrtc.Configuration{ICEServers: iceServers})
	if err != nil {
		return nil, err
	}
	p := &peer{pc: pc, shares: shares, send: send}
	pc.OnICECandidate(func(c *webrtc.ICECandidate) {
		if c == nil {
			return
		}
		diag.Logf("relay: offering a %s route", c.Typ)
		init := c.ToJSON()
		p.mu.Lock()
		if !p.answered {
			p.outgoing = append(p.outgoing, init)
			p.mu.Unlock()
			return
		}
		p.mu.Unlock()
		send(signal{T: "ice", C: &init})
	})
	pc.OnICEConnectionStateChange(func(s webrtc.ICEConnectionState) {
		diag.Logf("relay: browser connection %s", s)
	})
	pc.OnConnectionStateChange(func(s webrtc.PeerConnectionState) {
		switch s {
		case webrtc.PeerConnectionStateConnected:
			p.isUp.Store(true)
			diag.Logf("relay: a browser connected directly")
		case webrtc.PeerConnectionStateFailed, webrtc.PeerConnectionStateClosed:
			if s == webrtc.PeerConnectionStateFailed {
				diag.Logf("relay: a browser couldn't connect directly")
			}
			p.close()
		}
	})
	pc.OnDataChannel(func(dc *webrtc.DataChannel) { newChannel(dc, shares).run() })
	// A browser that never connects is let go.
	go func() {
		select {
		case <-ctx.Done():
			p.close()
		case <-time.After(45 * time.Second):
			if !p.isUp.Load() {
				p.close()
			}
		}
	}()
	return p, nil
}

func (p *peer) connected() bool { return p.isUp.Load() }
func (p *peer) done() bool      { return p.ended.Load() }

func (p *peer) close() {
	if p.ended.CompareAndSwap(false, true) {
		_ = p.pc.Close()
	}
}

// signal takes the browser's offer, answering it, or a candidate.
func (p *peer) signal(raw json.RawMessage) {
	var s signal
	if json.Unmarshal(raw, &s) != nil {
		return
	}
	switch s.T {
	case "offer":
		if err := p.pc.SetRemoteDescription(webrtc.SessionDescription{Type: webrtc.SDPTypeOffer, SDP: s.SDP}); err != nil {
			diag.Logf("relay: browser offer: %v", err)
			p.close()
			return
		}
		answer, err := p.pc.CreateAnswer(nil)
		if err == nil {
			err = p.pc.SetLocalDescription(answer)
		}
		if err != nil {
			diag.Logf("relay: answering a browser: %v", err)
			p.close()
			return
		}
		p.send(signal{T: "answer", SDP: answer.SDP})
		p.mu.Lock()
		p.answered = true
		outgoing := p.outgoing
		p.outgoing = nil
		pending := p.pending
		p.pending = nil
		p.mu.Unlock()
		for _, c := range outgoing {
			c := c
			p.send(signal{T: "ice", C: &c})
		}
		for _, c := range pending {
			_ = p.pc.AddICECandidate(c)
		}
	case "ice":
		if s.C == nil {
			return
		}
		if f := strings.Fields(s.C.Candidate); len(f) > 7 {
			diag.Logf("relay: the browser offers a %s route", f[7])
		}
		if p.pc.RemoteDescription() == nil {
			p.mu.Lock()
			p.pending = append(p.pending, *s.C)
			p.mu.Unlock()
			return
		}
		_ = p.pc.AddICECandidate(*s.C)
	}
}

// --- the page's requests -------------------------------------------------

// request is what the page asks for over the data channel.
type request struct {
	Op     string `json:"op"` // hello, get
	Token  string `json:"token,omitempty"`
	PIN    string `json:"pin,omitempty"`
	File   int    `json:"file"`
	Offset int64  `json:"offset"`
	Length int64  `json:"length"`
}

// reply is what this device answers: the share (manifest), a PIN
// prompt, that the link ended, or an error; file contents go as binary
// messages, exactly the bytes asked for, in order.
type reply struct {
	Op     string                `json:"op"`
	Share  *webshare.RemoteShare `json:"share,omitempty"`
	Wrong  bool                  `json:"wrong,omitempty"`
	Locked bool                  `json:"locked,omitempty"`
	Msg    string                `json:"msg,omitempty"`
}

const (
	pieceSize = 16 << 10 // a data channel message: every browser takes it
	maxChunk  = 4 << 20  // the most one request may ask for
	highWater = 1 << 20  // pause sending while this much is queued
	lowWater  = 256 << 10
)

type channel struct {
	dc     *webrtc.DataChannel
	shares Shares
	reqs   chan request
	low    chan struct{}

	token string
	share webshare.RemoteShare
	open  bool
	// downloads are the files being downloaded: Activity entries.
	downloads map[int]string
}

func newChannel(dc *webrtc.DataChannel, shares Shares) *channel {
	return &channel{dc: dc, shares: shares, reqs: make(chan request, 64), low: make(chan struct{}, 1), downloads: map[int]string{}}
}

func (c *channel) run() {
	c.dc.SetBufferedAmountLowThreshold(lowWater)
	c.dc.OnBufferedAmountLow(func() {
		select {
		case c.low <- struct{}{}:
		default:
		}
	})
	c.dc.OnMessage(func(m webrtc.DataChannelMessage) {
		var r request
		if !m.IsString || json.Unmarshal(m.Data, &r) != nil {
			return
		}
		select {
		case c.reqs <- r:
		default: // a page asking far ahead: drop, it asks again
		}
	})
	c.dc.OnClose(func() { close(c.reqs) })
	go c.serve()
}

func (c *channel) reply(r reply) {
	b, _ := json.Marshal(r)
	_ = c.dc.SendText(string(b))
}

// serve answers the requests in order: the data channel is ordered, so
// file bytes arrive in the order they were asked for.
func (c *channel) serve() {
	defer func() {
		for _, id := range c.downloads {
			c.shares.RemoteDone(c.token, id, errors.New("the browser stopped the download"))
		}
	}()
	for r := range c.reqs {
		switch r.Op {
		case "hello":
			sh, err := c.shares.RemoteOpen(r.Token, r.PIN)
			switch {
			case err == nil:
				c.token, c.share, c.open = r.Token, sh, true
				c.reply(reply{Op: "share", Share: &sh})
			case errors.Is(err, webshare.ErrNeedPIN):
				c.reply(reply{Op: "pin"})
			case errors.Is(err, webshare.ErrWrongPIN):
				c.reply(reply{Op: "pin", Wrong: true})
			case errors.Is(err, webshare.ErrPINLocked):
				c.reply(reply{Op: "pin", Locked: true})
			default:
				c.reply(reply{Op: "gone"})
			}
		case "get":
			if !c.open || r.File < 0 || r.File >= len(c.share.Files) || r.Offset < 0 || r.Length <= 0 || r.Length > maxChunk {
				c.reply(reply{Op: "error", Msg: "bad request"})
				continue
			}
			if err := c.sendRange(r); err != nil {
				if id, ok := c.downloads[r.File]; ok {
					delete(c.downloads, r.File)
					c.shares.RemoteDone(c.token, id, err)
				}
				if errors.Is(err, webshare.ErrGone) {
					c.reply(reply{Op: "gone"})
				} else {
					c.reply(reply{Op: "error", Msg: err.Error()})
				}
			}
		}
	}
}

// sendRange sends bytes [Offset, Offset+Length) of a file, or up to its
// end, recording the download as it goes.
func (c *channel) sendRange(r request) error {
	size := c.share.Files[r.File].Size
	end := min(r.Offset+r.Length, size)
	if r.Offset == 0 {
		if _, ok := c.downloads[r.File]; !ok {
			c.downloads[r.File] = c.shares.RemoteDownload(c.token, r.File, "A browser (anywhere)")
		}
	}
	id := c.downloads[r.File]
	buf := make([]byte, pieceSize)
	for off := r.Offset; off < end; {
		n, err := c.shares.RemoteRead(c.token, r.File, off, buf[:min(int64(pieceSize), end-off)])
		if n > 0 {
			for c.dc.BufferedAmount() > highWater {
				select {
				case <-c.low:
				case <-time.After(30 * time.Second):
					return errors.New("the browser stopped taking data")
				}
			}
			if serr := c.dc.Send(buf[:n]); serr != nil {
				return serr
			}
			off += int64(n)
			if id != "" {
				c.shares.RemoteBytes(id, int64(n))
			}
		}
		if err != nil && !(errors.Is(err, io.EOF) && off >= end) {
			if errors.Is(err, io.EOF) {
				return errors.New("the file got shorter while sending")
			}
			return err
		}
	}
	if end >= size && id != "" {
		delete(c.downloads, r.File)
		c.shares.RemoteDone(c.token, id, nil)
	}
	return nil
}
