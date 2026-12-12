package design

import (
	"github.com/xmhrnx/giode/v2"
)

// scrollStyles is the scrollbar look shared by the screens.
var ScrollStyles = giode.Styles{ScrollBar: giode.ScrollBar{Width: 6, ThumbColor: Surface3, TrackColor: "transparent", Inset: 4, AutoHide: true}}

// CompactOr picks a size for phones or for wide windows.
func CompactOr(phone, wide int) int {
	if giode.Compact() {
		return phone
	}
	return wide
}
