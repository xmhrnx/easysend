package selection

import (
	"easysend/internal/item"
	"easysend/ui/internal/design"

	"github.com/xmhrnx/giode/v2"
)

// ReceiveShare adds what another app shared through the system share
// sheet to the selection, and shows the Send screen.
func (u *Model) ReceiveShare(s giode.SharedContent) {
	u.Show()
	if s.Text != "" {
		u.Items = append(u.Items, item.FromText(s.Text))
	}
	if len(s.Files) == 0 {
		return
	}
	go func() {
		var added []item.Item
		for _, f := range s.Files {
			it, err := pickedItem(f)
			f.Close() //nolint:gosec // only read; pickedItem reports a failed copy
			if err != nil {
				name := f.Name
				u.App.Post(func() {
					u.Toast(giode.ToastError, design.Tr("Couldn't read {name}: {error}", "name", name, "error", err.Error()))
				})
				continue
			}
			added = append(added, it)
		}
		u.App.Post(func() { u.AddItems(added) })
	}()
}
