package ui

import (
	"embed"

	"github.com/xmhrnx/giode/v2"
)

//go:embed icons
var iconFS embed.FS

// LoadIcons registers the embedded icon set.
func LoadIcons() error { return giode.RegisterIconsFS(iconFS, "icons") }
