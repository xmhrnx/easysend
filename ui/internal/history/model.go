package history

import (
	"easysend/internal/transfer"
	"easysend/ui/internal/view"
)

// Actions connects transfer rows to their engine and PIN dialog.
type Actions struct {
	*view.Context
	Reopen func(transfer.Transfer)
}
