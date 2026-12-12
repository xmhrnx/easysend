package history

import (
	"context"
	"easysend/internal/transfer"
	"easysend/ui/internal/design"
	"easysend/ui/platform"
	"os"
	"path/filepath"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/files"
	"github.com/xmhrnx/giode/v2/system/open"
	"github.com/xmhrnx/giode/v2/system/share"
)

// showReceivedLabel names the action that shows received files.
func showReceivedLabel() string {
	switch {
	case platform.ReceivesToDownloads:
		return design.Tr("Open Downloads")
	case platform.IsDesktop:
		return design.Tr("Show in folder")
	}
	return design.Tr("Show in Files")
}

// savedFiles lists where a transfer's files were saved.
func savedFiles(t transfer.Transfer) []string {
	var out []string
	for _, f := range t.Files {
		if f.Saved != "" {
			out = append(out, f.Saved)
		}
	}
	return out
}

// showReceived shows where a received transfer's files went: Android's
// Downloads, the file itself in its folder on desktops, or the folder.
func (u *Actions) showReceived(t transfer.Transfer) {
	saved := savedFiles(t)
	go func() {
		ctx := context.Background()
		var err error
		switch {
		case platform.ReceivesToDownloads:
			err = files.OpenDownloads(ctx, u.App, "EasySend")
		case len(saved) == 1 && isFile(saved[0]) && platform.IsDesktop:
			err = share.Share(ctx, u.App, share.File{Path: saved[0]}) // reveals it in its folder
		case len(saved) == 1 && !isFile(saved[0]):
			err = open.Folder(ctx, u.App, saved[0]) // a received folder
		case len(saved) > 0:
			err = open.Folder(ctx, u.App, filepath.Dir(saved[0]))
		default:
			err = open.Folder(ctx, u.App, t.Folder)
		}
		if err != nil {
			u.App.Post(func() { u.Toast(giode.ToastError, design.Tr("Couldn't open: {error}", "error", err.Error())) })
		}
	}()
}

func isFile(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}
