package send

import (
	"easysend/internal/item"
	"easysend/ui/internal/design"
	"slices"

	"github.com/xmhrnx/giode/v2"
)

// AddPaths adds files or folders to the selection (drag and drop, "Open
// with", the file manager's context menu) and shows the Send screen.
func (u *Selection) AddPaths(paths []string) {
	go func() {
		var added []item.Item
		var firstErr error
		for _, p := range paths {
			its, err := item.FromPath(p)
			if err != nil && firstErr == nil {
				firstErr = err
			}
			added = append(added, its...)
		}
		u.App.Post(func() {
			u.AddItems(added)
			if firstErr != nil {
				u.Toast(giode.ToastError, design.Tr("Couldn't add: {error}", "error", firstErr.Error()))
			}
		})
	}()
}

func (u *Selection) AddItems(its []item.Item) {
	if len(its) == 0 {
		return
	}
	u.items = append(u.items, its...)
	u.Show()
	u.App.ShowWindow()
}

func (u *Selection) removeItem(id string) {
	giode.AfterLayout(func() {
		for i, it := range u.items {
			if it.ID == id {
				u.items = slices.Delete(u.items, i, i+1)
				return
			}
		}
	})
}

// clearItems empties the active group; with other groups, it goes.
func (u *Selection) clearItems() {
	giode.AfterLayout(func() {
		u.items = nil
		u.dropEmptyGroups()
	})
}

// Sent takes items that were delivered off the send list, unless the
// user keeps the list (Settings → Sending). Items added since stay.
func (u *Selection) Sent(items []item.Item) {
	if u.Engine.Settings.Get().KeepAfterSend {
		return
	}
	done := make(map[string]bool, len(items))
	for _, it := range items {
		done[it.ID] = true
	}
	// From whichever group they're in now: the user may have moved on
	// to another group while they went.
	giode.AfterLayout(func() {
		u.saveGroup()
		for g, items := range u.groups {
			var kept []item.Item
			for _, it := range items {
				if !done[it.ID] {
					kept = append(kept, it)
				}
			}
			u.groups[g] = kept
		}
		u.items = u.groups[u.group]
		u.dropEmptyGroups()
	})
}

// PasteText adds the clipboard's text as an item.
func (u *Selection) PasteText() {
	u.App.ReadClipboard(func(text string) {
		if text == "" {
			u.Toast(giode.ToastInfo, design.Tr("The clipboard has no text"))
			return
		}
		u.AddItems([]item.Item{item.FromText(text)})
		u.Toast(giode.ToastSuccess, design.Tr("Added text from the clipboard"))
	})
}
