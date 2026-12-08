package webshare

import (
	"easysend/internal/item"
	"easysend/internal/transfer"
	"errors"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"sync"
)

type uploadBatch struct {
	id    string
	files []transfer.File
	// pending holds the files not received yet: true while waiting,
	// false while one is being received.
	pending map[int]bool
	renames map[string]string
	dir     string
	mu      sync.Mutex
}

type beginRequest struct {
	Files []struct {
		Name string `json:"name"`
		Size int64  `json:"size"`
	} `json:"files"`
}

// claim marks file i as being received, so a second request for it is
// refused; it reports false for a file that isn't waiting.
func (b *uploadBatch) claim(i int) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.pending[i] {
		return false
	}
	b.pending[i] = false
	return true
}

// create picks where file i goes and creates it there. Picking and
// creating (exclusively) under one lock keeps two files of a batch with
// the same name, or a file that appeared meanwhile, from being
// overwritten.
func (b *uploadBatch) create(i int) (string, *os.File, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	dst := item.UniqueTopLevel(b.dir, b.files[i].Name, b.renames)
	//nolint:gosec // G301: a folder in the user's downloads, which they browse like any other.
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return "", nil, err
	}
	for {
		//nolint:gosec // G304: dst is inside the save folder (item.SafeJoin); G302: a received file is the user's to open.
		f, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if errors.Is(err, fs.ErrExist) {
			dst = item.Unique(dst)
			continue
		}
		return dst, f, err
	}
}

// received marks file i done and reports whether it was the last.
func (b *uploadBatch) received(i int) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.pending, i)
	return len(b.pending) == 0
}

func (s *Server) dropAllowed(w http.ResponseWriter, r *http.Request) bool {
	token := r.PathValue("token")
	if !s.cfg.DropEnabled() || token != s.cfg.DropToken() {
		s.gone(w)
		return false
	}
	return true
}

func (s *Server) dropUnlocked(w http.ResponseWriter, r *http.Request) bool {
	if !unlocked(r, r.PathValue("token"), s.cfg.DropPIN()) {
		http.Error(w, "PIN required", http.StatusUnauthorized)
		return false
	}
	return true
}
