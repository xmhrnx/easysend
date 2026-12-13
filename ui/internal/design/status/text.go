package status

import (
	"easysend/internal/item"
	"easysend/internal/transfer"
	"easysend/ui/internal/design"
)

// Text describes a transfer's state in a few words.
func Text(t transfer.Transfer) string {
	switch t.Status {
	case transfer.Waiting:
		return waitingText(t)
	case transfer.Active:
		return progressText(t)
	case transfer.Done:
		if t.Direction == transfer.Incoming {
			return design.Tr("Received · {size}", "size", item.HumanSize(t.Total))
		}
		return design.Tr("Sent · {size}", "size", item.HumanSize(t.Total))
	case transfer.Canceled:
		return design.Tr("Canceled")
	case transfer.Declined:
		return design.Tr("Declined")
	case transfer.Failed:
	}
	if t.Error != "" {
		return design.Tr(t.Error)
	}
	return design.Tr("Failed")
}

// waitingText says what a transfer that hasn't started is waiting for.
func waitingText(t transfer.Transfer) string {
	if t.Method == transfer.Internet && t.Direction == transfer.Outgoing {
		if t.Code == "" {
			return design.Tr("Creating code…")
		}
		return design.Tr("Waiting for the receiver…")
	}
	if t.Direction == transfer.Outgoing {
		return design.Tr("Waiting for {name} to accept…", "name", t.Peer)
	}
	return design.Tr("Connecting…")
}

// progressText is how far a running transfer is, its speed and the time left.
func progressText(t transfer.Transfer) string {
	s := design.Tr("{done} of {total}", "done", item.HumanSize(t.Done), "total", item.HumanSize(t.Total))
	if t.Speed > 0 {
		s += " · " + item.HumanSize(int64(t.Speed)) + "/s"
		if eta := t.ETA(); eta > 0 {
			s += " · " + design.Tr("{time} left", "time", item.HumanDuration(eta))
		}
	}
	return s
}
