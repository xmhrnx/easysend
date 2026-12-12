package preferences

import (
	"easysend/internal/settings"

	"github.com/xmhrnx/giode/v2"
)

// accent is a metallic tone the user can pick. Solid draws lines, text and
// icons on dark surfaces, To on light ones; From and To paint the swatch in
// the picker.
type accent struct {
	Name     string
	From, To string
	Solid    string
}

var accents = []accent{
	{"Gold", "#E0C894", "#A88A52", "#C8A96B"},
	{"Rose gold", "#E3C3B4", "#A47665", "#C79A87"},
	{"Amber", "#E6C595", "#AE8152", "#CDA06A"},
	{"Champagne", "#E8DEC8", "#AE9D7E", "#CBBB98"},
	{"Bronze", "#D5B394", "#86654A", "#B08A67"},
}

func currentAccent(s settings.Settings) accent {
	if s.Accent >= 0 && s.Accent < len(accents) {
		return accents[s.Accent]
	}
	return accents[0]
}

// ApplyTheme sets the palettes and the mode from the settings.
func ApplyTheme(s settings.Settings, systemDark bool) {
	a := currentAccent(s)
	giode.SetPalette(giode.ModeDark, giode.Palette{
		Primary: a.Solid, Accent: a.Solid, Secondary: a.Solid,
		Background: "#0A0A0B", Surface: "#141416", Text: "#EDEDEF", Muted: "#8E8E96", Border: "#26262B",
		OnPrimary: "#0A0A0B", Success: "#8CC08A", Warning: "#E0A85A", Danger: "#E07A66", Info: "#A1A1AA",
	})
	giode.SetPalette(giode.ModeLight, giode.Palette{
		Primary: a.To, Accent: a.To, Secondary: a.To,
		Background: "#F4F4F6", Surface: "#FFFFFF", Text: "#18181B", Muted: "#6B6B74", Border: "#E4E4E8",
		OnPrimary: "#FFFFFF", Success: "#4C8A4A", Warning: "#A8681A", Danger: "#B9442E", Info: "#52525B",
	})
	dark := systemDark
	switch s.Theme {
	case settings.ThemeDark:
		dark = true
	case settings.ThemeLight:
		dark = false
	case settings.ThemeSystem:
		// systemDark, as set above.
	}
	if dark {
		giode.SetMode(giode.ModeDark)
	} else {
		giode.SetMode(giode.ModeLight)
	}
}
