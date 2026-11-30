package ui

import (
	"strconv"

	"github.com/xmhrnx/giode"

	"easysend/internal/item"
)

// The send list is split into groups, to send different things to
// different devices: tapping a device sends the group on screen, and the
// next group can be put together while it goes. u.items is the active
// group; u.groups holds them all, with the active one's entry stale
// until saveGroup.

// saveGroup stores the active group's items in u.groups.
func (u *UI) saveGroup() {
	if len(u.groups) == 0 {
		u.groups = [][]item.Item{nil}
		u.group = 0
	}
	u.groups[u.group] = u.items
}

// groupCount is how many groups there are (at least one).
func (u *UI) groupCount() int { return max(1, len(u.groups)) }

// groupItems is group i's items.
func (u *UI) groupItems(i int) []item.Item {
	if i == u.group {
		return u.items
	}
	return u.groups[i]
}

// newGroup starts an empty group and makes it the active one.
func (u *UI) newGroup() {
	giode.AfterLayout(func() {
		u.saveGroup()
		u.groups = append(u.groups, nil)
		u.group = len(u.groups) - 1
		u.items = nil
	})
}

// selectGroup makes group i the active one; an empty group left behind
// goes.
func (u *UI) selectGroup(i int) {
	giode.AfterLayout(func() {
		if i == u.group || i >= len(u.groups) {
			return
		}
		u.saveGroup()
		u.group = i
		u.items = u.groups[i]
		u.dropEmptyGroups()
	})
}

// dropEmptyGroups removes empty groups other than the active one.
func (u *UI) dropEmptyGroups() {
	if len(u.groups) == 0 {
		return
	}
	u.saveGroup()
	kept := u.groups[:0]
	active := 0
	for i, g := range u.groups {
		if len(g) == 0 && i != u.group {
			continue
		}
		if i == u.group {
			active = len(kept)
		}
		kept = append(kept, g)
	}
	u.groups, u.group = kept, active
	// An emptied active group gives way to another with something in it.
	if len(u.items) == 0 && len(u.groups) > 1 {
		u.groups = append(u.groups[:u.group], u.groups[u.group+1:]...)
		u.group = min(u.group, len(u.groups)-1)
		u.items = u.groups[u.group]
	}
}

// groupName names group i for the user.
func groupName(i int) string { return "Group " + strconv.Itoa(i+1) }

// groupTabs are the groups, to switch between, and the button for a new
// one. Nothing to show for one group: it's just the send list.
func (p *selectionPanel) groupTabs() giode.Element {
	n := p.u.groupCount()
	if n < 2 {
		return nil
	}
	tabs := make([]giode.Element, 0, n)
	for i := 0; i < n; i++ {
		i := i
		items := p.u.groupItems(i)
		tab := giode.Keyed("sendgroup", strconv.Itoa(i), func() *giode.PressableElement {
			return giode.Pressable(func(giode.PressState) giode.Element { return giode.Box(giode.Styles{}) })
		})
		active := i == p.u.group
		tab.Label(groupName(i)).OnClick(func(giode.ClickEvent) { p.u.selectGroup(i) })
		tab.Content(func(ps giode.PressState) giode.Element {
			border, fg, bg := "theme.border", "theme.muted", "transparent"
			switch {
			case active:
				border, fg = "theme.primary", "theme.primary"
			case ps.Pressed:
				bg, fg = colPressed, "theme.text"
			case ps.Hovered:
				fg = "theme.text"
			}
			return giode.Row(giode.Styles{Gap: 6, Align: giode.AlignCenter, Padding: giode.SymmetricInset(12, 6), BorderRadius: 99,
				BorderWidth: 1, BorderColor: giode.Color(border), Background: giode.Color(bg)},
				giode.Text(groupName(i), giode.Styles{FontFamily: fontText, FontWeight: giode.FontWeightMedium, FontSize: 13, Color: giode.Color(fg)}),
				giode.Text(strconv.Itoa(len(items)), giode.Styles{FontFamily: fontText, FontSize: 12, Color: "theme.muted"}))
		})
		tabs = append(tabs, tab)
	}
	return giode.Row(giode.Styles{Width: -1, Gap: 8, Align: giode.AlignCenter, Wrap: giode.WrapWrap}, tabs...)
}
