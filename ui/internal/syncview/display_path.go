package syncview

import (
	"easysend/ui/platform"
	"os"
	"path/filepath"
	"strings"
)

// DisplayPath is a folder's path as people know it: from the app's own
// folder on phones ("EasySend/Synced/Photos", as the Files app shows
// it), from "~" on desktops.
func (u *Model) DisplayPath(p string) string {
	base := filepath.Dir(u.Engine.Settings.Get().DownloadDir)
	if !platform.IsDesktop {
		if rel, err := filepath.Rel(base, p); err == nil && !strings.HasPrefix(rel, "..") {
			return filepath.ToSlash(rel)
		}
		return p
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		if rel, err := filepath.Rel(home, p); err == nil && !strings.HasPrefix(rel, "..") {
			return filepath.Join("~", rel)
		}
	}
	return p
}
