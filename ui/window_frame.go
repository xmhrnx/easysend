package ui

import (
	"easysend/ui/platform"

	"gioui.org/layout"
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/titlebar"
)

// NativeFrame styles the system's window frame to match the app: its
// colors, following light and dark, and rounded corners. On macOS the
// app runs up under a transparent title bar that keeps only the traffic
// lights, as Safari and Finder do.
func NativeFrame() giode.NativeFrame {
	f := giode.NativeFrame{
		Appearance: giode.FrameAppearanceTheme,
		TitleBar:   "theme.surface", // the sidebar's color, which runs up to it
		TitleText:  "theme.text",
		Border:     "theme.border",
		Corners:    giode.FrameCornersRound,
	}
	if platform.MacWindowControls {
		f.ContentUnderTitleBar = true
		f.HideTitle = true
	}
	return f
}

// windowFrame is, on macOS, the strip across the top of the window under
// the transparent title bar: it holds the traffic lights' place and drags
// the window. Elsewhere the system's title bar does both.
type windowFrame struct {
	bar *titlebar.TitleBar
}

func newWindowFrame(u *UI) *windowFrame {
	if !platform.MacWindowControls {
		return nil
	}
	return &windowFrame{bar: giode.TitleBar(u.app, "", giode.Styles{Background: "transparent", Height: titleBarHeight}).
		Variant(giode.TitleBarMac).NativeButtons()}
}

func (f *windowFrame) Layout(gtx layout.Context) layout.Dimensions { return f.bar.Layout(gtx) }

// titleBarHeight is the strip's height, in dp: the native title bar's,
// which the traffic lights line up with.
const titleBarHeight = 28
