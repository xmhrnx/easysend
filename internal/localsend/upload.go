package localsend

import (
	"context"
	"io"
	"net/http"
	"time"
)

type touchReader struct {
	r     io.Reader
	touch func()
	last  time.Time
}

func (n *Node) handleUpload(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	sid, fid, tok := q.Get("sessionId"), q.Get("fileId"), q.Get("token")
	n.mu.Lock()
	s := n.sessions[sid]
	if s == nil || s.sink == nil {
		n.mu.Unlock()
		http.Error(w, "no session", http.StatusForbidden)
		return
	}
	if want, ok := s.tokens[fid]; !ok || want != tok || !s.pending[fid] {
		n.mu.Unlock()
		http.Error(w, "bad token", http.StatusForbidden)
		return
	}
	s.last = time.Now()
	n.mu.Unlock()

	// No more than the size the user accepted: the sink would otherwise
	// store whatever the sender keeps sending.
	body := &touchReader{r: http.MaxBytesReader(w, r.Body, s.sizes[fid]), touch: func() {
		n.mu.Lock()
		s.last = time.Now()
		n.mu.Unlock()
	}}
	ctx, cancel := context.WithCancel(s.ctx)
	defer cancel()
	stop := context.AfterFunc(r.Context(), cancel)
	defer stop()
	if err := s.sink.Write(ctx, fid, body); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		if s.ctx.Err() != nil {
			n.cancelSession(sid, ErrCanceled)
		}
		return
	}
	if n.fileDone(s, fid) {
		s.sink.Close(nil)
	}
	w.WriteHeader(http.StatusOK)
}

// fileDone records that file fid of s arrived. It reports whether that
// was the last one, ending the session: the sink is then the caller's to
// close. A session canceled meanwhile reports false, its sink closed by
// whoever canceled it.
func (n *Node) fileDone(s *session, fid string) bool {
	n.mu.Lock()
	defer n.mu.Unlock()
	delete(s.pending, fid)
	if len(s.pending) > 0 || n.sessions[s.id] != s {
		return false
	}
	s.cancel()
	delete(n.sessions, s.id)
	return true
}

func (t *touchReader) Read(p []byte) (int, error) {
	n, err := t.r.Read(p)
	if now := time.Now(); now.Sub(t.last) > time.Second {
		t.last = now
		t.touch()
	}
	return n, err
}

func (n *Node) handleCancel(w http.ResponseWriter, r *http.Request) {
	n.cancelSession(r.URL.Query().Get("sessionId"), ErrCanceled)
	w.WriteHeader(http.StatusOK)
}

// cancelSession stops session id (every session when id is "", as
// senders without session IDs ask).
func (n *Node) cancelSession(id string, err error) {
	n.mu.Lock()
	var stop []*session
	for sid, s := range n.sessions {
		if id == "" || sid == id {
			stop = append(stop, s)
			delete(n.sessions, sid)
		}
	}
	n.mu.Unlock()
	for _, s := range stop {
		s.cancel()
		if s.sink != nil {
			s.sink.Close(err)
		}
	}
}

func (n *Node) endSession(id string) {
	n.mu.Lock()
	if s := n.sessions[id]; s != nil {
		s.cancel()
		delete(n.sessions, id)
	}
	n.mu.Unlock()
}
