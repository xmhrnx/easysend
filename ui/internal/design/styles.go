package design

import (
	"github.com/xmhrnx/giode/v2"
)

// Shared colors. Mixed with theme tokens, they follow light/dark switches.
// Surfaces are neutral dark (or white); the accent only draws lines, text
// and icons.
var (
	Surface2 = giode.Mix("theme.text", "theme.surface", 0.035)
	Surface3 = giode.Mix("theme.text", "theme.surface", 0.07)
	Hover    = giode.Mix("theme.text", "theme.surface", 0.06)
	Pressed  = giode.Mix("theme.text", "theme.surface", 0.1)
	Ring     = giode.Mix("theme.primary", "theme.surface", 0.45)
)

// Line is a color token softened into a hairline outline.
func Line(token string) string { return giode.Mix(token, "theme.surface", 0.45) }

// Text styles.
var (
	Title    = giode.Styles{FontFamily: FontDisplay, FontWeight: giode.FontWeightBold, FontSize: 23, Color: "theme.text"}
	Heading  = giode.Styles{FontFamily: FontText, FontWeight: giode.FontWeightSemiBold, FontSize: 15, Color: "theme.text"}
	Strong   = giode.Styles{FontFamily: FontText, FontWeight: giode.FontWeightSemiBold, FontSize: 14, Color: "theme.text"}
	Muted    = giode.Styles{FontFamily: FontText, FontSize: 13, Color: "theme.muted"}
	Small    = giode.Styles{FontFamily: FontText, FontSize: 12, Color: "theme.muted"}
	Overline = giode.Styles{FontFamily: FontText, FontWeight: giode.FontWeightSemiBold, FontSize: 11, Color: "theme.muted", TextTransform: giode.TextTransformUppercase}
)
