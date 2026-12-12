package receive

import (
	"easysend/internal/transfer"
	"easysend/ui/internal/design"
	"strings"
)

const (
	allItems = iota
	files
	folders
	photos
	messages
)

func matchesReceived(t transfer.Transfer, filter int) bool {
	if t.Direction != transfer.Incoming || t.Status != transfer.Done {
		return false
	}
	switch filter {
	case allItems:
		return true
	case files:
		return t.Text == "" && len(t.Files) > 0
	case folders, photos:
		if t.Text != "" {
			return false
		}
		for _, f := range t.Files {
			if filter == folders && strings.ContainsAny(f.Name, `/\`) || filter == photos && design.FileIcon(f.Name) == "image" {
				return true
			}
		}
	case messages:
		return t.Text != ""
	}
	return false
}
