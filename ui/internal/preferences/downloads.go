package preferences

import (
	"context"
	"easysend/ui/internal/design"
	"easysend/ui/platform"
	"os"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/files"
	"github.com/xmhrnx/giode/v2/system/open"
)

// openReceivedFolder opens the folder received files go to.
func (u *Actions) openReceivedFolder() {
	go func() {
		ctx := context.Background()
		var err error
		if platform.ReceivesToDownloads {
			err = files.OpenDownloads(ctx, u.App, "EasySend")
		} else {
			dir := u.Engine.Settings.Get().DownloadDir
			if err = os.MkdirAll(dir, 0o755); err == nil { //nolint:gosec // the user's own received-files folder, readable like Downloads
				err = open.Folder(ctx, u.App, dir)
			}
		}
		if err != nil {
			u.App.Post(func() {
				u.Toast(giode.ToastError, design.Tr("Couldn't open the folder: {error}", "error", err.Error()))
			})
		}
	}()
}
