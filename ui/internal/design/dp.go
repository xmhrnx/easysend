package design

import prop "github.com/xmhrnx/giode/v2/ui/styles/properties"

func Width(v int) prop.Width   { return prop.Width(v) }
func Height(v int) prop.Height { return prop.Height(v) }

// Pct converts a fraction to a WidthPct (at least 1, so the bar shows).
func Pct(v float32) prop.WidthPct {
	p := min(max(int(v*100+0.5), 1), 100)
	return prop.WidthPct(p)
}
