package webshare

import (
	"crypto/subtle"
	"easysend/internal/item"
	"easysend/internal/transfer"
	"errors"
	"io"
	"os"
	"path"
	"time"
)

// Remote access: the same shares, opened by a browser on another network
// over a direct (WebRTC) connection instead of these pages. The PIN,
// expiry, download limit and the Activity entries work as for the pages.

// RemoteFile is a shared item as the remote page lists it.
type RemoteFile struct {
	Name string `json:"name"`
	Base string `json:"base"`
	Dir  string `json:"dir,omitempty"`
	MIME string `json:"mime"`
	Kind string `json:"kind"`
	Size int64  `json:"size"`
	Text string `json:"text,omitempty"`
}

// RemoteShare is what the remote page shows.
type RemoteShare struct {
	Device  string       `json:"device"`
	Files   []RemoteFile `json:"files"`
	Expires time.Time    `json:"expires,omitzero"`
}

// Errors opening a share remotely.
var (
	ErrGone      = errors.New("this link has ended")
	ErrNeedPIN   = errors.New("PIN required")
	ErrWrongPIN  = errors.New("wrong PIN")
	ErrPINLocked = errLocked
)

// RemoteOpen checks token and pin and returns the share's contents.
func (s *Server) RemoteOpen(token, pin string) (RemoteShare, error) {
	sh, ok := s.share(token)
	if !ok || sh.Expired() {
		return RemoteShare{}, ErrGone
	}
	if sh.PIN != "" {
		s.mu.Lock()
		locked := s.fails[token] >= 10
		s.mu.Unlock()
		switch {
		case locked:
			return RemoteShare{}, ErrPINLocked
		case pin == "":
			return RemoteShare{}, ErrNeedPIN
		case subtle.ConstantTimeCompare([]byte(pin), []byte(sh.PIN)) != 1:
			s.mu.Lock()
			s.fails[token]++
			s.mu.Unlock()
			return RemoteShare{}, ErrWrongPIN
		}
	}
	s.mu.Lock()
	snap := *sh
	s.mu.Unlock()
	out := RemoteShare{Device: s.cfg.Device(), Expires: snap.Expires}
	for _, it := range snap.Items {
		f := RemoteFile{Name: it.Name, Base: it.BaseName(), MIME: it.MIME, Kind: kindOf(it), Size: it.Size, Text: it.Text}
		if d := path.Dir(it.Name); d != "." {
			f.Dir = d
		}
		out.Files = append(out.Files, f)
	}
	return out, nil
}

// RemoteRead reads item idx of a share at off into p. The caller opened
// the share with RemoteOpen first.
func (s *Server) RemoteRead(token string, idx int, off int64, p []byte) (int, error) {
	sh, ok := s.share(token)
	if !ok || sh.Expired() {
		return 0, ErrGone
	}
	if idx < 0 || idx >= len(sh.Items) {
		return 0, errors.New("no such file")
	}
	it := sh.Items[idx]
	if it.Kind == item.Text {
		if off >= int64(len(it.Text)) {
			return 0, io.EOF
		}
		return copy(p, it.Text[off:]), nil
	}
	f, err := os.Open(it.Path)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	return f.ReadAt(p, off)
}

// RemoteDownload records a download of item idx starting, for Activity;
// RemoteBytes and RemoteDone follow it.
func (s *Server) RemoteDownload(token string, idx int, peer string) string {
	sh, ok := s.share(token)
	if !ok || idx < 0 || idx >= len(sh.Items) {
		return ""
	}
	it := sh.Items[idx]
	return s.cfg.Transfers.Start(transfer.Transfer{
		Direction: transfer.Outgoing, Method: transfer.Browser, Peer: peer,
		Files: []transfer.File{{Name: it.Name, Size: it.Size}}, Status: transfer.Active,
	}, nil)
}

// RemoteBytes records progress of a remote download.
func (s *Server) RemoteBytes(id string, n int64) { s.cfg.Transfers.AddBytes(id, 0, n) }

// RemoteDone finishes a remote download; a completed one counts toward
// the link's download limit.
func (s *Server) RemoteDone(token, id string, err error) {
	if err != nil {
		s.cfg.Transfers.Finish(id, transfer.Failed, err)
		return
	}
	if sh, ok := s.share(token); ok {
		s.mu.Lock()
		sh.Downloads++
		s.mu.Unlock()
	}
	s.cfg.Transfers.Finish(id, transfer.Done, nil)
}
