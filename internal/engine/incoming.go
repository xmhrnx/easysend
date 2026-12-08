package engine

import (
	"context"
	"easysend/internal/diag"
	"easysend/internal/item"
	"easysend/internal/localsend"
	"easysend/internal/transfer"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sync"

	"github.com/xmhrnx/giode/v2/ui/i18n"
)

// sink saves the files of an accepted nearby transfer.
type sink struct {
	e       *Engine
	id      string
	dir     string
	index   map[string]int
	names   map[string]string
	mu      sync.Mutex
	renames map[string]string
}

// ctxReader stops a copy once its transfer is canceled (ctxErr is the
// context's Err) and reports each chunk read to fn.
type ctxReader struct {
	ctxErr func() error
	r      io.Reader
	fn     func(int64)
}

func (e *Engine) newSink(in localsend.Incoming) *sink {
	s := &sink{e: e, dir: e.Settings.Get().DownloadDir, index: map[string]int{}, names: map[string]string{}, renames: map[string]string{}}
	files := make([]transfer.File, len(in.Files))
	for i, f := range in.Files {
		s.index[f.ID] = i
		s.names[f.ID] = f.FileName
		files[i] = transfer.File{Name: f.FileName, Size: f.Size}
	}
	cancel := func() {
		if in.Cancel != nil {
			in.Cancel()
		}
	}
	s.id = e.Transfers.Start(transfer.Transfer{Direction: transfer.Incoming, Method: transfer.Nearby, Peer: in.Sender.Alias, Files: files, Status: transfer.Active, Folder: s.dir}, cancel)
	return s
}

func (s *sink) Write(ctx context.Context, id string, r io.Reader) error {
	i, ok := s.index[id]
	if !ok {
		return errors.New("unknown file")
	}
	// Choosing a free name and creating the file happen together, across
	// transfers: several can arrive at once, into the same folder.
	s.e.saveMu.Lock()
	s.mu.Lock()
	dst := item.UniqueTopLevel(s.dir, s.names[id], s.renames)
	s.mu.Unlock()
	f, err := createNew(dst)
	s.e.saveMu.Unlock()
	if err != nil {
		return err
	}
	_, err = io.Copy(f, &ctxReader{ctxErr: ctx.Err, r: r, fn: func(n int64) { s.e.Transfers.AddBytes(s.id, i, n) }})
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(dst) //nolint:errcheck,gosec // best-effort cleanup of a partial file; the copy error is what's reported
		return err
	}
	s.e.Transfers.Update(s.id, func(t *transfer.Transfer) { t.Files[i].Saved = dst })
	return nil
}

func (s *sink) Close(err error) {
	switch {
	case err == nil:
		s.e.Transfers.Finish(s.id, transfer.Done, nil)
		if t, ok := s.e.Transfers.Get(s.id); ok {
			s.e.onReceived(t)
		}
	case localsend.IsCanceled(err):
		s.e.Transfers.Finish(s.id, transfer.Canceled, nil)
	default:
		s.e.Transfers.Finish(s.id, transfer.Failed, err)
	}
}

// createNew creates the file at p, and its folder, failing if it exists.
// Received files are the user's own, in their downloads folder, opened by
// other apps: they get the usual permissions, not app-private ones.
func createNew(p string) (*os.File, error) {
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil { //nolint:gosec // G301: a folder of received files in the user's downloads, see above
		return nil, err
	}
	return os.OpenFile(p, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o644) //nolint:gosec // G304,G302: p is item.UniqueTopLevel inside the download folder; usual file permissions, see above
}

func (c *ctxReader) Read(p []byte) (int, error) {
	if err := c.ctxErr(); err != nil {
		return 0, err
	}
	n, err := c.r.Read(p)
	if n > 0 {
		c.fn(int64(n))
	}
	return n, err
}

// onReceived finishes a completed incoming transfer: publishes its files
// (in the background: they may be large) and tells the user.
func (e *Engine) onReceived(t transfer.Transfer) {
	go func() {
		if e.cfg.Publish != nil {
			e.publish(t)
		}
		e.notify(i18n.Intl("Received from {name}", "name", t.Peer), t.Title()+" · "+item.HumanSize(t.Total))
	}()
}

// publish hands each saved file of t to Config.Publish and records where
// it went. A failure leaves the file where it was saved.
func (e *Engine) publish(t transfer.Transfer) {
	ctx := context.Background()
	for i, f := range t.Files {
		if f.Saved == "" {
			continue
		}
		var files []string
		_ = filepath.WalkDir(f.Saved, func(p string, d fs.DirEntry, err error) error {
			if err == nil && d.Type().IsRegular() {
				files = append(files, p)
			}
			return nil
		})
		var last string
		for _, p := range files {
			dst, err := e.cfg.Publish(ctx, p)
			if err != nil {
				e.Transfers.Update(t.ID, func(t *transfer.Transfer) { t.Error = i18n.Intl("Kept in app storage: {error}", "error", err.Error()) })
				continue
			}
			if err := os.Remove(p); err != nil {
				diag.Logf("publish: remove %s: %v", p, err)
			}
			last = dst
		}
		if last != "" {
			if len(files) > 1 {
				if err := os.RemoveAll(f.Saved); err != nil { // the emptied folder
					diag.Logf("publish: remove %s: %v", f.Saved, err)
				}
			}
			e.Transfers.Update(t.ID, func(t *transfer.Transfer) { t.Files[i].Saved = last })
		}
	}
}
