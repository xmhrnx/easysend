package webshare

import (
	"context"
	"easysend/internal/diag"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"time"
)

// Start listens on cfg.Port, or any free port when it's taken.
func Start(cfg Config) (*Server, error) {
	s := &Server{cfg: cfg, shares: map[string]*Share{}, fails: map[string]int{}, batch: map[string]*uploadBatch{}}
	s.srv = &http.Server{
		Handler: s.routes(), ReadHeaderTimeout: 20 * time.Second,
		// Bodies have no overall timeout, so big files on slow links get
		// through; uploads and downloads end when they stall instead
		// (see stallTimeout).
		IdleTimeout: 2 * time.Minute,
		// Every connection, before any request: tells "nothing reached
		// this device" from "it connected but the request didn't come".
		ConnState: func(c net.Conn, st http.ConnState) {
			if st == http.StateNew {
				diag.Logf("browser: connection from %s", c.RemoteAddr())
			}
		},
	}
	if err := s.listen(cfg.Port); err != nil {
		return nil, err
	}
	return s, nil
}

// listen opens the listener on port (any free port when it's taken) and
// serves on it.
func (s *Server) listen(port int) error {
	var lc net.ListenConfig
	// All interfaces: the pages are for other devices on the network.
	ln, err := lc.Listen(context.Background(), "tcp", ":"+strconv.Itoa(port))
	if err != nil {
		diag.Logf("browser: TCP port %d unavailable (%v); using another", port, err)
		ln, err = lc.Listen(context.Background(), "tcp", ":0")
		if err != nil {
			diag.Logf("browser: no TCP port: %v", err)
			return fmt.Errorf("browser pages: listen: %w", err)
		}
	}
	addr, ok := ln.Addr().(*net.TCPAddr)
	if !ok {
		_ = ln.Close() // nothing was served on it
		return fmt.Errorf("browser pages: unexpected listener address %v", ln.Addr())
	}
	s.port.Store(int32(addr.Port)) //nolint:gosec // G115: a TCP port fits in 16 bits
	s.ln = ln
	diag.Logf("browser: listening on TCP %d", s.Port())
	go func() {
		// Serve ends when the listener closes, by Resume or Close.
		if err := s.srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) && !errors.Is(err, net.ErrClosed) {
			diag.Logf("browser: serving stopped: %v", err)
		}
	}()
	return nil
}

// Resume replaces the listener, which iOS takes back from a suspended
// app (see localsend.Node.Resume). Open links keep their addresses as
// long as the port is free again, which it normally is.
func (s *Server) Resume() {
	s.lnMu.Lock()
	defer s.lnMu.Unlock()
	if s.ln != nil {
		_ = s.ln.Close()
	}
	// listen logs why it failed; the pages stay down until the next Resume.
	_ = s.listen(s.Port())
}

// Port is the listening port.
func (s *Server) Port() int { return int(s.port.Load()) }

// Close stops the server.
func (s *Server) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	return s.srv.Shutdown(ctx)
}
