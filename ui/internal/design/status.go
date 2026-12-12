package design

import (
	"easysend/internal/item"
	"easysend/internal/transfer"
)

// StatusText describes a transfer's state in a few words.
func StatusText(t transfer.Transfer) string {
	switch t.Status {
	case transfer.Waiting:
		return waitingText(t)
	case transfer.Active:
		return progressText(t)
	case transfer.Done:
		if t.Direction == transfer.Incoming {
			return Tr("Received · {size}", "size", item.HumanSize(t.Total))
		}
		return Tr("Sent · {size}", "size", item.HumanSize(t.Total))
	case transfer.Canceled:
		return Tr("Canceled")
	case transfer.Declined:
		return Tr("Declined")
	case transfer.Failed:
	}
	if t.Error != "" {
		return Tr(t.Error)
	}
	return Tr("Failed")
}

// waitingText says what a transfer that hasn't started is waiting for.
func waitingText(t transfer.Transfer) string {
	if t.Method == transfer.Internet && t.Direction == transfer.Outgoing {
		if t.Code == "" {
			return Tr("Creating code…")
		}
		return Tr("Waiting for the receiver…")
	}
	if t.Direction == transfer.Outgoing {
		return Tr("Waiting for {name} to accept…", "name", t.Peer)
	}
	return Tr("Connecting…")
}

// progressText is how far a running transfer is, its speed and the time left.
func progressText(t transfer.Transfer) string {
	s := Tr("{done} of {total}", "done", item.HumanSize(t.Done), "total", item.HumanSize(t.Total))
	if t.Speed > 0 {
		s += " · " + item.HumanSize(int64(t.Speed)) + "/s"
		if eta := t.ETA(); eta > 0 {
			s += " · " + Tr("{time} left", "time", item.HumanDuration(eta))
		}
	}
	return s
}
