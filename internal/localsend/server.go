package localsend

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

const sessionIdle = 2 * time.Minute

// maxSessions is how many incoming transfers can run at once.
const maxSessions = 16

func (n *Node) handlePrepare(w http.ResponseWriter, r *http.Request) {
	if pin := n.pin(); pin != "" && r.URL.Query().Get("pin") != pin {
		http.Error(w, "PIN required", http.StatusUnauthorized)
		return
	}
	var req prepareRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<20)).Decode(&req); err != nil || len(req.Files) == 0 {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	sender := Device{Info: req.Info, IP: remoteIP(r)}
	n.addDevice(sender)

	if text, ok := textMessage(req.Files); ok {
		if n.cfg.OnText == nil || !n.cfg.OnText(r.Context(), sender, text) {
			http.Error(w, "declined", http.StatusForbidden)
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}

	files := fileList(req.Files)
	s := n.newSession(sender.Fingerprint, files)
	if s == nil {
		http.Error(w, "blocked by other sessions", http.StatusConflict)
		return
	}

	sink := n.accept(r.Context(), s, Incoming{Sender: sender, Files: files, Cancel: func() { n.cancelSession(s.id, ErrCanceled) }})
	if sink == nil {
		n.endSession(s.id)
		http.Error(w, "declined", http.StatusForbidden)
		return
	}
	resp, ok := n.openSession(s, sink, files)
	if !ok || r.Context().Err() != nil {
		// Canceled while the user was deciding, or the sender gave up.
		if ok {
			n.cancelSession(s.id, ErrCanceled)
		} else {
			sink.Close(ErrCanceled)
		}
		http.Error(w, "declined", http.StatusForbidden)
		return
	}
	go n.watchIdle(s)
	writeJSON(w, resp)
}

// newSession registers an incoming transfer of files, or returns nil when
// too many are running. Several transfers run at once - another file from
// the same sender, or files from someone else - each its own session,
// where LocalSend turns away all but one. Abandoned ones make room.
func (n *Node) newSession(sender string, files []FileMeta) *session {
	n.mu.Lock()
	var stale []*session
	for id, s := range n.sessions {
		// A session without a sink is still waiting for the user to
		// answer: its prepare-upload handler ends it if need be.
		if s.sink != nil && time.Since(s.last) >= sessionIdle {
			stale = append(stale, s)
			delete(n.sessions, id)
		}
	}
	var s *session
	if len(n.sessions) < maxSessions {
		ctx, cancel := context.WithCancel(context.Background())
		s = &session{id: newToken(), sender: sender, sizes: map[string]int64{}, tokens: map[string]string{}, pending: map[string]bool{}, ctx: ctx, cancel: cancel, last: time.Now()}
		for _, f := range files {
			s.sizes[f.ID] = f.Size
		}
		n.sessions[s.id] = s
	}
	n.mu.Unlock()
	for _, old := range stale {
		old.cancel()
		old.sink.Close(ErrCanceled)
	}
	return s
}

// openSession hands the accepted session its sink and issues the
// upload tokens. It reports false when the session was canceled while the
// user was deciding; the sink is then the caller's to close.
func (n *Node) openSession(s *session, sink Sink, files []FileMeta) (prepareResponse, bool) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.sessions[s.id] != s {
		return prepareResponse{}, false
	}
	s.sink = sink
	s.last = time.Now()
	resp := prepareResponse{SessionID: s.id, Files: map[string]string{}}
	for _, f := range files {
		tok := newToken()
		s.tokens[f.ID] = tok
		s.pending[f.ID] = true
		resp.Files[f.ID] = tok
	}
	return resp, true
}

// accept asks the user about an offer, giving up when the sender does
// (reqCtx ends) or the session is canceled.
func (n *Node) accept(reqCtx context.Context, s *session, in Incoming) Sink {
	if n.cfg.Accept == nil {
		return nil
	}
	waitCtx, waitCancel := context.WithCancel(s.ctx)
	defer waitCancel()
	stop := context.AfterFunc(reqCtx, waitCancel)
	defer stop()
	return n.cfg.Accept(waitCtx, in)
}

// watchIdle ends a session the sender abandoned.
func (n *Node) watchIdle(s *session) {
	t := time.NewTicker(15 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-s.ctx.Done():
			return
		case <-t.C:
			n.mu.Lock()
			idle := time.Since(s.last) > sessionIdle
			n.mu.Unlock()
			if idle {
				n.cancelSession(s.id, ErrCanceled)
				return
			}
		}
	}
}

func (n *Node) pin() string {
	if n.cfg.PIN == nil {
		return ""
	}
	return n.cfg.PIN()
}

// fileList is the offered files, by name, with their IDs filled in.
func fileList(byID map[string]FileMeta) []FileMeta {
	files := make([]FileMeta, 0, len(byID))
	for id, f := range byID {
		f.ID = id
		files = append(files, f)
	}
	sortFiles(files)
	return files
}

func textMessage(files map[string]FileMeta) (string, bool) {
	if len(files) != 1 {
		return "", false
	}
	for _, f := range files {
		if strings.HasPrefix(f.FileType, "text/") && f.Preview != "" && int64(len(f.Preview)) >= f.Size {
			return f.Preview, true
		}
	}
	return "", false
}
