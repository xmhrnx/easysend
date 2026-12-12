package send

import (
	"easysend/internal/item"

	"github.com/xmhrnx/giode/v2"
)

// The send list is split into groups, to send different things to
// different devices: tapping a device sends the group on screen, and the
// next group can be put together while it goes. u.items is the active
// group; u.groups holds them all, with the active one's entry stale
// until saveGroup.

// saveGroup stores the active group's items in u.groups.
func (u *Selection) saveGroup() {
	if len(u.groups) == 0 {
		u.groups = [][]item.Item{nil}
		u.group = 0
	}
	u.groups[u.group] = u.items
}

// groupCount is how many groups there are (at least one).
func (u *Selection) groupCount() int { return max(1, len(u.groups)) }

// groupItems is group i's items.
func (u *Selection) groupItems(i int) []item.Item {
	if i == u.group {
		return u.items
	}
	return u.groups[i]
}

// newGroup starts an empty group and makes it the active one.
func (u *Selection) newGroup() {
	giode.AfterLayout(func() {
		u.saveGroup()
		u.groups = append(u.groups, nil)
		u.group = len(u.groups) - 1
		u.items = nil
	})
}

// selectGroup makes group i the active one; an empty group left behind
// goes.
func (u *Selection) selectGroup(i int) {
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
func (u *Selection) dropEmptyGroups() {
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
