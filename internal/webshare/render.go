package webshare

import (
	"embed"
	"encoding/base64"
	"html/template"
)

//go:embed pages/*.html
var pageFS embed.FS

// The pages link relatively and carry the logo inline, so they work
// wherever they're served from: this device's address, or under a
// relay's path for people elsewhere.
var pages = template.Must(template.New("").Funcs(template.FuncMap{
	"logo": func() template.URL {
		//nolint:gosec // G203: the logo is a constant in this package, not input.
		return template.URL("data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(logoSVG)))
	},
}).ParseFS(pageFS, "pages/*.html"))
