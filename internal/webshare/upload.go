package webshare

import (
	"easysend/internal/transfer"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strconv"
)

func (s *Server) handleDrop(w http.ResponseWriter, r *http.Request) {
	if !s.dropAllowed(w, r) {
		return
	}
	token := r.PathValue("token")
	if !unlocked(r, token, s.cfg.DropPIN()) {
		s.renderPIN(w, token+"/pin", "")
		return
	}
	s.render(w, "drop", pageData{Device: s.cfg.Device(), Token: token})
}

func (s *Server) handleBegin(w http.ResponseWriter, r *http.Request) {
	if !s.dropAllowed(w, r) || !s.dropUnlocked(w, r) {
		return
	}
	var req beginRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil || len(req.Files) == 0 {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	b := &uploadBatch{pending: map[int]bool{}, renames: map[string]string{}, dir: s.cfg.SaveDir()}
	for i, f := range req.Files {
		if f.Size < 0 {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		b.files = append(b.files, transfer.File{Name: f.Name, Size: f.Size})
		b.pending[i] = true
	}
	b.id = s.cfg.Transfers.Start(transfer.Transfer{Direction: transfer.Incoming, Method: transfer.Browser, Peer: clientName(r), Files: b.files, Status: transfer.Active, Folder: b.dir}, nil)
	s.mu.Lock()
	s.batch[b.id] = b
	s.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	// A failed write means the browser left; it'll show the upload failed.
	_ = json.NewEncoder(w).Encode(map[string]string{"batch": b.id})
}

func (s *Server) handleUpload(w http.ResponseWriter, r *http.Request) {
	if !s.dropAllowed(w, r) || !s.dropUnlocked(w, r) {
		return
	}
	s.mu.Lock()
	b, ok := s.batch[r.URL.Query().Get("batch")]
	s.mu.Unlock()
	i, err := strconv.Atoi(r.URL.Query().Get("i"))
	if !ok || err != nil {
		http.Error(w, "unknown upload", http.StatusBadRequest)
		return
	}
	if !b.claim(i) {
		http.Error(w, "unknown file", http.StatusBadRequest)
		return
	}
	// No more than the size announced in begin, which is what the
	// person on this device sees coming.
	body := stallReader{r: http.MaxBytesReader(w, r.Body, b.files[i].Size), rc: http.NewResponseController(w)}
	dst, err := s.saveUpload(b, i, body)
	if err != nil {
		s.cfg.Transfers.Finish(b.id, transfer.Failed, err)
		s.dropBatch(b.id)
		http.Error(w, "upload failed", http.StatusInternalServerError)
		return
	}
	s.cfg.Transfers.Update(b.id, func(t *transfer.Transfer) { t.Files[i].Saved = dst })
	if b.received(i) {
		s.cfg.Transfers.Finish(b.id, transfer.Done, nil)
		s.dropBatch(b.id)
		if t, ok := s.cfg.Transfers.Get(b.id); ok && s.cfg.OnReceived != nil {
			s.cfg.OnReceived(t)
		}
	}
	w.WriteHeader(http.StatusOK)
}

func (s *Server) dropBatch(id string) {
	s.mu.Lock()
	delete(s.batch, id)
	s.mu.Unlock()
}

// saveUpload stores file i of b from body and returns where it went; a
// file not received in full is removed.
func (s *Server) saveUpload(b *uploadBatch, i int, body io.Reader) (string, error) {
	dst, f, err := b.create(i)
	if err != nil {
		return "", err
	}
	count := func(n int64) { s.cfg.Transfers.AddBytes(b.id, i, n) }
	_, err = io.Copy(&countingWriter{ResponseWriter: nopRW{f}, fn: count}, body)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		_ = os.Remove(dst) // best effort: the copy's error is the one to report
		return "", err
	}
	return dst, nil
}

func (s *Server) handleText(w http.ResponseWriter, r *http.Request) {
	if !s.dropAllowed(w, r) || !s.dropUnlocked(w, r) {
		return
	}
	b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil || len(b) == 0 {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	if s.cfg.OnText != nil {
		s.cfg.OnText(clientName(r), string(b))
	}
	w.WriteHeader(http.StatusOK)
}
