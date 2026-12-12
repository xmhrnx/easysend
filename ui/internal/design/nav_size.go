package design

import (
	"github.com/xmhrnx/giode/v2"
)

// The floating tab bar's size, and how far it sits from the edges.
const (
	NavHeight = 68 // the pill: items and padding
	NavRadius = 26
	NavMargin = 12 // from the sides, and from the bottom without a home indicator
)

// keyboardInset is the smallest bottom inset taken for an on-screen
// keyboard rather than a home indicator or gesture bar (at most ~48 dp).
const keyboardInset = 120

// NavBottom is the gap between the bar and the window's bottom edge:
// just above the home indicator or gesture bar, where there is one, and
// above the keyboard while it's up (on iOS it's part of the bottom
// inset; Android shrinks the window instead).
func NavBottom() int {
	b := giode.SafeArea().Bottom
	if b >= keyboardInset {
		return b + NavMargin/2
	}
	return max(NavMargin, b-12)
}

// NavClearance is the space a page leaves at its end so its last
// content can scroll up out from under the floating bar.
func NavClearance() int {
	return NavHeight + NavBottom() + 20
}
