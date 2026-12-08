package webshare

import (
	"easysend/internal/item"
	"easysend/internal/transfer"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
)

func (s *Server) handleFile(w http.ResponseWriter, r *http.Request) {
	sh, ok := s.validShare(w, r)
	if !ok {
		return
	}
	if !unlocked(r, sh.Token, sh.PIN) {
		http.Error(w, "PIN required", http.StatusUnauthorized)
		return
	}
	idx, err := strconv.Atoi(r.PathValue("idx"))
	if err != nil || idx < 0 || idx >= len(sh.Items) {
		http.NotFound(w, r)
		return
	}
	it := sh.Items[idx]
	inline := r.URL.Query().Get("inline") == "1"
	disp := "attachment"
	if inline {
		disp = "inline"
		// A shared HTML or SVG file opened as a preview mustn't run
		// scripts with these pages' origin.
		w.Header().Set("Content-Security-Policy", "sandbox")
	}
	w.Header().Set("Content-Disposition", disp+"; filename*=UTF-8''"+url.PathEscape(it.BaseName()))
	w.Header().Set("Content-Type", it.MIME)
	cw := newDownloadWriter(w, nil)
	defer cw.done()
	// Previews don't count as downloads, nor do HEAD requests (link
	// previews, download managers asking for the size): nothing is sent.
	if inline || r.Method == http.MethodHead {
		// A failure here is the browser's to see; there's no Activity entry.
		_ = serveItem(cw, r, it)
		return
	}
	id := s.cfg.Transfers.Start(transfer.Transfer{
		Direction: transfer.Outgoing, Method: transfer.Browser, Peer: clientName(r),
		Files: []transfer.File{{Name: it.Name, Size: it.Size}}, Status: transfer.Active,
	}, nil)
	cw.fn = func(n int64) { s.cfg.Transfers.AddBytes(id, 0, n) }
	err = serveItem(cw, r, it)
	s.finishDownload(sh.Token, id, err, r)
}

func (s *Server) finishDownload(token, id string, err error, r *http.Request) {
	if err != nil || r.Context().Err() != nil {
		if err == nil {
			err = errors.New("the browser stopped the download")
		}
		s.cfg.Transfers.Finish(id, transfer.Failed, err)
		return
	}
	s.countDownload(token)
	s.cfg.Transfers.Finish(id, transfer.Done, nil)
}

// serveItem sends an item with range support (resumable downloads,
// seeking in videos) through w, which counts the bytes sent.
func serveItem(w *countingWriter, r *http.Request, it item.Item) error {
	if it.Kind == item.Text {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, err := io.WriteString(w, it.Text)
		return err
	}
	f, err := os.Open(it.Path)
	if err != nil {
		http.Error(w, "file not available", http.StatusGone)
		return err
	}
	defer f.Close() //nolint:errcheck // only read from
	st, err := f.Stat()
	if err != nil {
		return err
	}
	http.ServeContent(w, r, it.BaseName(), st.ModTime(), f)
	return nil
}
