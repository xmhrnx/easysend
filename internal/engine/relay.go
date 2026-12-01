package engine

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"

	"easysend/internal/relay"
	"easysend/internal/settings"
)

// relayBase is EasySend's relay; EASYSEND_RELAY points elsewhere (tests,
// a local relay).
const relayBase = "https://easysend-relay.zahiroddinimehran.workers.dev"

func relayAddress() string {
	if v := os.Getenv("EASYSEND_RELAY"); v != "" {
		return v
	}
	return relayBase
}

// relayOn connects to the relay, if it isn't already.
func (e *Engine) relayOn() {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.relay != nil {
		return
	}
	s := e.Settings.Get()
	if s.RelayID == "" || s.RelaySecret == "" {
		id, secret := randHex(16), randHex(32)
		_ = e.Settings.Update(func(st *settings.Settings) { st.RelayID, st.RelaySecret = id, secret })
		s = e.Settings.Get()
	}
	ctx, cancel := context.WithCancel(context.Background())
	e.relay = relay.New(relay.Config{Base: relayAddress(), Device: s.RelayID, Secret: s.RelaySecret, Shares: e.web, OnChange: e.changed})
	e.stopRelay = cancel
	go e.relay.Run(ctx)
}

// relayOff disconnects from the relay.
func (e *Engine) relayOff() {
	e.mu.Lock()
	stop := e.stopRelay
	e.relay, e.stopRelay = nil, nil
	e.mu.Unlock()
	if stop != nil {
		stop()
	}
}

// relayURL is the page a browser anywhere opens for a link's token, once
// this device can be reached through the relay.
func (e *Engine) relayURL(token string) (string, bool) {
	e.mu.Lock()
	r := e.relay
	e.mu.Unlock()
	if r == nil || !r.Up() {
		return "", false
	}
	return r.URL(token), true
}

func randHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
