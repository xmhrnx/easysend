package send

import (
	"easysend/internal/engine"
	"easysend/internal/item"
	"easysend/ui/internal/view"
)

// Selection holds the send groups across navigation and language changes.
type Selection struct {
	*view.Context
	Show, Compose, Address func()
	Watch                  func(string, engine.Peer, []item.Item)
	items                  []item.Item
	groups                 [][]item.Item
	group                  int
}
