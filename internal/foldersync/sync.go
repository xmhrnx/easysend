package foldersync

import (
	"context"
	"crypto/sha256"
	"easysend/internal/diag"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

// syncFolder runs one round for a folder: scan it, then pull every
// device it's shared with that can be reached.
func (m *Manager) syncFolder(ctx context.Context, f *folder) {
	if !f.run.TryLock() {
		return
	}
	defer f.run.Unlock()

	peers, scanned, ok := m.scanFolder(f)
	if !ok {
		return
	}
	fetched := false
	for _, p := range peers {
		n, err := m.pull(ctx, f, p)
		fetched = fetched || n > 0
		m.notePeer(f, p.FP, err)
	}
	m.finishRound(f)

	// Changes made here, or fetched from one device, reach the others
	// at once rather than at their next round.
	if scanned || fetched {
		for _, p := range peers {
			if base, ok := m.address(p); ok {
				go m.sendChanged(ctx, p.FP, base, f.ID)
			}
		}
	}
}

// scanFolder starts a round: it indexes the folder and returns the
// devices to pull from and whether the folder changed here. ok is false
// when the folder is no longer synced or can't be read.
func (m *Manager) scanFolder(f *folder) (peers []Peer, scanned, ok bool) {
	m.mu.Lock()
	if _, still := m.folders[f.ID]; !still {
		m.mu.Unlock()
		return nil, false, false
	}
	prev := f.st.Local
	peers = append([]Peer(nil), f.Peers...)
	f.status.Syncing, f.status.Done, f.status.Total = true, 0, 0
	m.mu.Unlock()
	m.changed()

	idx, scanned, err := scan(f.Root, prev, m.cfg.Self, time.Now())
	m.mu.Lock()
	if err != nil {
		f.status.Syncing, f.status.Err = false, "Can't read the folder: "+err.Error()
		m.mu.Unlock()
		m.changed()
		return nil, false, false
	}
	f.status.Err = ""
	f.st.Local = idx
	if scanned {
		m.persist(f)
	}
	m.mu.Unlock()
	return peers, scanned, true
}

// notePeer records how pulling from the device fp went.
func (m *Manager) notePeer(f *folder, fp string, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	ps := f.status.Peers[fp]
	switch {
	case errors.Is(err, errOffline):
		ps.Online, ps.Err = false, ""
	case err != nil:
		ps.Online, ps.Err = true, err.Error()
	default:
		ps.Online, ps.Err, ps.LastSync = true, "", time.Now()
	}
	f.status.Peers[fp] = ps
}

// finishRound ends a round, counting what the folder now holds.
func (m *Manager) finishRound(f *folder) {
	m.mu.Lock()
	f.status.Syncing = false
	f.status.LastSync = time.Now()
	f.status.Files, f.status.Bytes = 0, 0
	for _, e := range f.st.Local {
		if !e.Deleted {
			f.status.Files++
			f.status.Bytes += e.Size
		}
	}
	m.mu.Unlock()
	m.changed()
}

var errOffline = errors.New("offline")

// pull brings a folder up to date with one device and returns how many
// files it fetched or removed.
func (m *Manager) pull(ctx context.Context, f *folder, p Peer) (int, error) {
	base, ok := m.address(p)
	if !ok {
		return 0, errOffline
	}
	ictx, cancel := context.WithTimeout(ctx, 30*time.Second)
	remote, err := m.fetchIndex(ictx, p.FP, base, f.ID)
	cancel()
	if err != nil {
		if _, ok := errors.AsType[*statusError](err); ok {
			return 0, err // reachable, but turned us away
		}
		return 0, errOffline
	}
	acts, agreed := m.planPull(f, p, base, remote)
	if len(acts) == 0 {
		return 0, nil
	}
	n, err := m.apply(ctx, f, p, base, acts, agreed)
	m.mu.Lock()
	m.persist(f)
	m.mu.Unlock()
	return n, err
}

// planPull compares the folder with a device's index and returns what
// to do, with the versions the two agreed on (to update under m.mu).
func (m *Manager) planPull(f *folder, p Peer, base string, remote Index) ([]action, map[string]string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if base != p.Addr {
		// Remember where it was, for when discovery doesn't find it.
		for i := range f.Peers {
			if f.Peers[i].FP == p.FP {
				f.Peers[i].Addr = base
			}
		}
		if err := m.saveFolders(); err != nil {
			// Only a hint: the next round, or discovery, finds it again.
			diag.Logf("sync: save the folder list: %v", err)
		}
	}
	agreed := f.st.Base[p.FP]
	if agreed == nil {
		agreed = map[string]string{}
		f.st.Base[p.FP] = agreed
	}
	acts := plan(f.st.Local, remote, agreed)
	for _, a := range acts {
		if a.kind != agree {
			f.status.Total++
		}
	}
	return acts, agreed
}

// apply carries out a pull's actions and returns how many files it
// fetched or removed, and the first failure.
func (m *Manager) apply(ctx context.Context, f *folder, p Peer, base string, acts []action, agreed map[string]string) (int, error) {
	n := 0
	var firstErr error
	for _, a := range acts {
		if err := ctx.Err(); err != nil {
			return n, err // closing: the rest waits for the next run
		}
		var err error
		switch a.kind {
		case agree:
			m.mu.Lock()
			agreed[a.path] = a.remote.version()
			m.mu.Unlock()
			continue
		case fetch, keepBoth:
			err = m.fetch(ctx, f, p, base, a)
		case remove:
			err = m.remove(f, a)
		}
		m.mu.Lock()
		f.status.Done++
		if err == nil {
			agreed[a.path] = a.remote.version()
			n++
		}
		m.mu.Unlock()
		m.changed()
		if err != nil && firstErr == nil {
			firstErr = fmt.Errorf("%s: %w", a.path, err)
		}
	}
	return n, firstErr
}

// errChangedHere is a file that changed on this device while syncing:
// it's left for the next round to compare again.
var errChangedHere = errors.New("changed on this device meanwhile")

// fetch downloads a peer's version of a file, through a temporary file
// checked against its hash, over this device's copy (kept aside first as
// a conflict copy for keepBoth). Every path goes through an os.Root, so
// a link inside the folder can't lead a write outside it.
func (m *Manager) fetch(ctx context.Context, f *folder, p Peer, base string, a action) error {
	root, err := os.OpenRoot(f.Root)
	if err != nil {
		return err
	}
	defer root.Close() //nolint:errcheck // a directory handle: nothing is written through it
	if err := root.MkdirAll(internalDir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Join(f.Root, internalDir), "*.part")
	if err != nil {
		return err
	}
	tmpRel := filepath.Join(internalDir, filepath.Base(tmp.Name()))
	defer root.Remove(tmpRel) //nolint:errcheck // after a download that worked it's already gone, renamed into place
	if err := m.download(ctx, tmp, p, base, f.ID, a); err != nil {
		return err
	}

	rel := filepath.FromSlash(a.path)
	m.mu.Lock()
	local, had := f.st.Local[a.path]
	m.mu.Unlock()
	if !onDisk(root, rel, local, had) {
		return errChangedHere
	}
	if a.kind == keepBoth {
		copyRel, err := m.conflictName(root, a.path)
		if err != nil {
			return err
		}
		if err := root.Rename(rel, filepath.FromSlash(copyRel)); err != nil {
			return err
		}
		m.mu.Lock()
		e := local
		e.Changed, e.By = time.Now().UnixNano(), m.cfg.Self
		f.st.Local[copyRel] = e
		m.mu.Unlock()
	}
	if err := root.MkdirAll(filepath.Dir(rel), 0o755); err != nil {
		return err
	}
	if err := root.Rename(tmpRel, rel); err != nil {
		return err
	}
	if a.remote.MTime != 0 {
		mt := time.Unix(0, a.remote.MTime)
		// Keeping the peer's time is a courtesy: the entry below records
		// whatever time the file ends up with.
		_ = root.Chtimes(rel, mt, mt)
	}
	info, err := root.Stat(rel)
	if err != nil {
		return err
	}
	m.mu.Lock()
	f.st.Local[a.path] = Entry{Size: info.Size(), MTime: info.ModTime().UnixNano(), Hash: a.remote.Hash, Changed: a.remote.Changed, By: a.remote.By}
	m.mu.Unlock()
	return nil
}

// download writes the peer's version of a file into tmp, closing it,
// and checks it is the version its index announced.
func (m *Manager) download(ctx context.Context, tmp *os.File, p Peer, base, id string, a action) (err error) {
	defer func() { err = errors.Join(err, tmp.Close()) }()
	ctx, cancel := context.WithTimeout(ctx, 24*time.Hour)
	defer cancel()
	body, err := m.fetchFile(ctx, p.FP, base, id, a.path)
	if err != nil {
		return err
	}
	defer body.Close()
	h := sha256.New()
	// No more than the announced size, so a peer can't fill the disk.
	n, err := io.Copy(io.MultiWriter(tmp, h), io.LimitReader(body, a.remote.Size+1))
	if err != nil {
		return err
	}
	if n != a.remote.Size || hex.EncodeToString(h.Sum(nil)) != a.remote.Hash {
		return errors.New("changed on the other device while downloading")
	}
	return nil
}

// remove deletes this device's copy of a file the peer deleted, unless
// it changed here meanwhile, and folders left empty by it.
func (m *Manager) remove(f *folder, a action) error {
	root, err := os.OpenRoot(f.Root)
	if err != nil {
		return err
	}
	defer root.Close() //nolint:errcheck // a directory handle: nothing is written through it
	rel := filepath.FromSlash(a.path)
	m.mu.Lock()
	local, had := f.st.Local[a.path]
	m.mu.Unlock()
	if !onDisk(root, rel, local, had) {
		return errChangedHere
	}
	if err := root.Remove(rel); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	for dir := path.Dir(a.path); dir != "."; dir = path.Dir(dir) {
		if root.Remove(filepath.FromSlash(dir)) != nil { // only succeeds when empty
			break
		}
	}
	m.mu.Lock()
	f.st.Local[a.path] = Entry{Deleted: true, Changed: a.remote.Changed, By: a.remote.By}
	m.mu.Unlock()
	return nil
}

// onDisk reports whether the file at rel is still the one the index
// knows: absent for no entry or a deletion, else a regular file of the
// same size and time.
func onDisk(root *os.Root, rel string, e Entry, had bool) bool {
	info, err := root.Lstat(rel)
	if !had || e.Deleted {
		return errors.Is(err, fs.ErrNotExist)
	}
	return err == nil && info.Mode().IsRegular() && info.Size() == e.Size && info.ModTime().UnixNano() == e.MTime
}

// conflictName is a free name for this device's version of a file both
// devices edited: "report (conflict, Silver Fox 2026-11-20 14.05).pdf".
func (m *Manager) conflictName(root *os.Root, rel string) (string, error) {
	dir, name := path.Split(rel)
	ext := path.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	device := strings.Map(func(r rune) rune {
		if strings.ContainsRune(`/\:*?"<>|`, r) || r < 32 {
			return -1
		}
		return r
	}, m.name())
	label := fmt.Sprintf("conflict, %s %s", device, time.Now().Format("2006-01-02 15.04"))
	for i := 1; ; i++ {
		n := fmt.Sprintf("%s (%s)%s", stem, label, ext)
		if i > 1 {
			n = fmt.Sprintf("%s (%s %d)%s", stem, label, i, ext)
		}
		c := dir + n
		_, err := root.Lstat(filepath.FromSlash(c))
		if errors.Is(err, fs.ErrNotExist) {
			return c, nil
		}
		if err != nil {
			// Not knowing whether a name is free would otherwise loop
			// forever.
			return "", err
		}
	}
}
