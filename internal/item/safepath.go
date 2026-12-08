package item

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
)

// SafeJoin turns an untrusted, slash-separated name received from a peer
// into a path inside dir: absolute paths, "..", drive letters and
// characters invalid on Windows are removed, and on Windows a device
// name such as "CON" or "nul.txt" gets a "_" in front.
func SafeJoin(dir, name string) string {
	name = strings.ReplaceAll(name, "\\", "/")
	parts := strings.Split(path.Clean("/"+name), "/")
	clean := make([]string, 0, len(parts))
	for _, p := range parts {
		p = sanitizeComponent(p)
		if p == "" || p == "." || p == ".." {
			continue
		}
		if runtime.GOOS == "windows" && isDeviceName(p) {
			p = "_" + p
		}
		clean = append(clean, p)
	}
	if len(clean) == 0 {
		clean = []string{"file"}
	}
	return filepath.Join(append([]string{dir}, clean...)...)
}

func sanitizeComponent(s string) string {
	s = strings.Map(func(r rune) rune {
		switch r {
		case '<', '>', ':', '"', '|', '?', '*':
			return '_'
		}
		if r < 32 {
			return -1
		}
		return r
	}, s)
	return strings.TrimRight(strings.TrimSpace(s), ".")
}

// isDeviceName reports whether Windows takes name, with or without an
// extension, for a device: writing "NUL.txt" there discards the data,
// and "CON" writes to the console.
func isDeviceName(name string) bool {
	stem, _, _ := strings.Cut(name, ".")
	switch strings.ToUpper(strings.TrimSpace(stem)) {
	case "CON", "PRN", "AUX", "NUL",
		"COM1", "COM2", "COM3", "COM4", "COM5", "COM6", "COM7", "COM8", "COM9",
		"LPT1", "LPT2", "LPT3", "LPT4", "LPT5", "LPT6", "LPT7", "LPT8", "LPT9":
		return true
	}
	return false
}

// Unique returns p, or p with " (2)", " (3)", ... before the extension
// when a file already exists there.
func Unique(p string) string {
	if _, err := os.Lstat(p); os.IsNotExist(err) {
		return p
	}
	ext := filepath.Ext(p)
	base := strings.TrimSuffix(p, ext)
	for i := 2; ; i++ {
		c := fmt.Sprintf("%s (%d)%s", base, i, ext)
		if _, err := os.Lstat(c); os.IsNotExist(err) {
			return c
		}
	}
}

// UniqueTopLevel makes the first path element of a received name unique
// inside dir, so a received folder "Photos" lands in "Photos (2)" when
// "Photos" exists, while every file of the same transfer keeps landing
// in the same renamed folder. renames remembers choices per transfer.
func UniqueTopLevel(dir, name string, renames map[string]string) string {
	full := SafeJoin(dir, name)
	rel, err := filepath.Rel(dir, full)
	if err != nil {
		return Unique(full)
	}
	parts := strings.Split(rel, string(filepath.Separator))
	if len(parts) == 1 {
		return Unique(full)
	}
	top := parts[0]
	if r, ok := renames[top]; ok {
		parts[0] = r
	} else {
		r := filepath.Base(Unique(filepath.Join(dir, top)))
		renames[top] = r
		parts[0] = r
	}
	return filepath.Join(append([]string{dir}, parts...)...)
}
