package selection

import (
	"easysend/internal/engine"
	"easysend/internal/item"
	"easysend/ui/internal/design"
	"github.com/xmhrnx/giode/v2"
)

// SendTo sends the selection to a nearby device.
func (u *Model) SendTo(p engine.Peer) {
	if len(u.Items) == 0 {
		u.Toast(giode.ToastInfo, design.Tr("Choose something to send first"))
		return
	}
	items := append([]item.Item(nil), u.Items...)
	id := u.Engine.SendNearby(p.Device, items, "")
	u.Watch(id, p, items)
	what := ""
	if u.GroupCount() > 1 {
		what = groupName(u.group) + ": "
	}
	u.Toast(giode.ToastInfo, what+design.Tr("Waiting for {name} to accept…", "name", p.Alias))
}
