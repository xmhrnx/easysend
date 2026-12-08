// Package foldersync keeps a folder the same on several EasySend devices,
// peer to peer: each device indexes its copy, pulls the indexes of the
// devices it shares the folder with, and fetches, deletes or keeps files
// by comparing the two against the last version they agreed on.
package foldersync

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

// Entry is one file of a synced folder as a device knows it.
type Entry struct {
	Size int64 `json:"size,omitempty"`
	// MTime is the file's modification time on this device, in Unix
	// nanoseconds: with Size, how a scan tells the file is unchanged.
	MTime   int64  `json:"mtime,omitempty"`
	Hash    string `json:"hash,omitempty"`
	Deleted bool   `json:"deleted,omitempty"`
	// Changed is when this version came to be, in Unix nanoseconds, and
	// By the device it happened on: they carry over as the version
	// spreads, and decide which of two edits made apart is the newer.
	Changed int64  `json:"changed"`
	By      string `json:"by,omitempty"`
}

// deletedVersion stands for a deleted file in version comparisons.
const deletedVersion = "-"

// version is what two copies are compared by: the content's hash, or
// deletedVersion. Two entries with the same version agree whatever
// their times.
func (e Entry) version() string {
	if e.Deleted {
		return deletedVersion
	}
	return e.Hash
}

// Index is a folder's files by path: slash-separated, relative to the
// folder.
type Index map[string]Entry

// internalDir holds EasySend's temporary files inside a synced folder;
// it's never synced.
const internalDir = ".easysend-sync"

// tombstoneAge is how long a deleted file is remembered, so devices that
// were away still learn about the deletion.
const tombstoneAge = 30 * 24 * time.Hour

// ignored reports whether a file or folder name is left out of syncing:
// EasySend's own and the systems' bookkeeping.
func ignored(name string) bool {
	switch name {
	case internalDir, ".DS_Store", "Thumbs.db", "desktop.ini", ".localized":
		return true
	}
	return strings.HasPrefix(name, "._") // macOS resource forks on foreign disks
}

// scan walks root and returns its index: unchanged files (same size and
// time) keep their entry from prev, others are hashed; files gone since
// prev become deletions. changed reports whether anything differs.
func scan(root string, prev Index, self string, now time.Time) (idx Index, changed bool, err error) {
	s := &scanner{
		root: root, prev: prev, self: self, now: now,
		idx:        make(Index, len(prev)),
		seen:       make(map[string]bool, len(prev)),
		unreadable: map[string]bool{},
	}
	if err := filepath.WalkDir(root, s.visit); err != nil {
		return nil, false, err
	}
	s.forget()
	return s.idx, s.changed, nil
}

// scanner is one scan's progress.
type scanner struct {
	root, self string
	now        time.Time
	prev, idx  Index
	// seen holds the files found; unreadable the files and folders that
	// couldn't be read, whose entries are kept as they were.
	seen, unreadable map[string]bool
	changed          bool
}

// visit is the WalkDir callback: it indexes regular files, and skips
// what isn't synced.
func (s *scanner) visit(p string, d fs.DirEntry, werr error) error {
	if werr != nil {
		if p == s.root {
			return werr
		}
		// A folder that can't be read: keep what was known under it,
		// rather than take its files for deleted.
		if rel, rerr := relPath(s.root, p); rerr == nil {
			s.unreadable[rel] = true
		}
		if d != nil && d.IsDir() {
			return fs.SkipDir
		}
		return nil
	}
	if p == s.root {
		return nil
	}
	if ignored(d.Name()) {
		if d.IsDir() {
			return fs.SkipDir
		}
		return nil
	}
	if d.Type().IsRegular() { // folders are walked; links and devices aren't synced
		s.file(p, d)
	}
	return nil
}

// file indexes the regular file at p, hashing it unless it's unchanged
// since prev.
func (s *scanner) file(p string, d fs.DirEntry) {
	rel, err := relPath(s.root, p)
	if err != nil {
		return
	}
	info, err := d.Info()
	if err != nil {
		s.unreadable[rel] = true
		return
	}
	s.seen[rel] = true
	size, mtime := info.Size(), info.ModTime().UnixNano()
	old, had := s.prev[rel]
	if had && !old.Deleted && old.Size == size && old.MTime == mtime {
		s.idx[rel] = old
		return
	}
	hash, err := hashFile(p)
	if err != nil {
		s.unreadable[rel] = true
		if had {
			s.idx[rel] = old
		}
		return
	}
	s.changed = true
	if had && !old.Deleted && old.Hash == hash {
		// Touched, same content: same version.
		old.Size, old.MTime = size, mtime
		s.idx[rel] = old
		return
	}
	s.idx[rel] = Entry{Size: size, MTime: mtime, Hash: hash, Changed: s.now.UnixNano(), By: s.self}
}

// forget records the files of prev that weren't found as deleted, and
// drops deletions older than tombstoneAge.
func (s *scanner) forget() {
	for rel, old := range s.prev {
		if s.seen[rel] {
			continue
		}
		if underAny(rel, s.unreadable) {
			s.idx[rel] = old
			continue
		}
		if old.Deleted {
			if s.now.Sub(time.Unix(0, old.Changed)) < tombstoneAge {
				s.idx[rel] = old
			} else {
				s.changed = true
			}
			continue
		}
		s.idx[rel] = Entry{Deleted: true, Changed: s.now.UnixNano(), By: s.self}
		s.changed = true
	}
}

// underAny reports whether rel is one of paths or inside one of them.
func underAny(rel string, paths map[string]bool) bool {
	for p := range paths {
		if rel == p || strings.HasPrefix(rel, p+"/") {
			return true
		}
	}
	return false
}

func relPath(root, p string) (string, error) {
	rel, err := filepath.Rel(root, p)
	if err != nil {
		return "", err
	}
	return filepath.ToSlash(rel), nil
}

func hashFile(p string) (string, error) {
	f, err := os.Open(p) //nolint:gosec // p is a file WalkDir found inside the synced folder
	if err != nil {
		return "", err
	}
	defer f.Close() //nolint:errcheck // only read; a failed read is already reported by io.Copy
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// cleanPath checks a path from a peer: relative, slash-separated, inside
// the folder and not in EasySend's own folder. It returns "" otherwise.
func cleanPath(p string) string {
	if p == "" || strings.Contains(p, "\\") || strings.HasPrefix(p, "/") || strings.ContainsRune(p, 0) {
		return ""
	}
	c := path.Clean(p)
	if c != p || c == "." || c == ".." || strings.HasPrefix(c, "../") {
		return ""
	}
	for part := range strings.SplitSeq(c, "/") {
		if !validPart(part) {
			return ""
		}
	}
	return c
}

// validPart reports whether part can be one element of a synced path.
func validPart(part string) bool {
	// A drive or volume name would leave the folder on Windows.
	return part != "" && part != "." && part != ".." && !ignored(part) && !strings.Contains(part, ":")
}
