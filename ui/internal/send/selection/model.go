package selection

import (
	"easysend/internal/engine"
	"easysend/internal/item"
	"easysend/ui/internal/view"
)

// Model holds the send groups across navigation and language changes.
type Model struct {
	*view.Context
	Show, Compose, Address func()
	Watch                  func(string, engine.Peer, []item.Item)
	Items                  []item.Item
	groups                 [][]item.Item
	group                  int
}
