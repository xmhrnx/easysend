package receive

import (
	"easysend/internal/transfer"
	"testing"
)

func TestReceivedFilters(t *testing.T) {
	for _, tt := range []struct {
		name, filename, text string
		direction            transfer.Direction
		status               transfer.Status
		want                 [5]bool
	}{
		{"file", "report.pdf", "", transfer.Incoming, transfer.Done, [5]bool{allItems: true, files: true}},
		{"folder", "docs/report.pdf", "", transfer.Incoming, transfer.Done, [5]bool{allItems: true, files: true, folders: true}},
		{"photo in folder", `pics\beach.JPG`, "", transfer.Incoming, transfer.Done, [5]bool{allItems: true, files: true, folders: true, photos: true}},
		{"pasted text", "Text message", "abc", transfer.Incoming, transfer.Done, [5]bool{allItems: true, messages: true}},
		{"outgoing", "photo.png", "", transfer.Outgoing, transfer.Done, [5]bool{}},
		{"incomplete", "photo.png", "", transfer.Incoming, transfer.Failed, [5]bool{}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			tr := transfer.Transfer{Direction: tt.direction, Status: tt.status, Text: tt.text, Files: []transfer.File{{Name: tt.filename}}}
			for filter, want := range tt.want {
				if got := matchesReceived(tr, filter); got != want {
					t.Errorf("filter %d = %t, want %t", filter, got, want)
				}
			}
		})
	}
}
