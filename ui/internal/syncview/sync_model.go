package syncview

import (
	"easysend/ui/internal/view"

	"github.com/xmhrnx/giode/v2"
)

// Model owns the sync sheets, including those opened from other pages.
type Model struct {
	*view.Context
	Show        func()
	newFolder   *newFolderDialog
	syncDevices *syncDevicesDialog
	confirm     *confirmDialog
}

func (m *Model) Sheets() []giode.Element {
	return []giode.Element{m.newFolder, m.syncDevices, m.confirm}
}
