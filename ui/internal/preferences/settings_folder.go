package preferences

import (
	"context"
	"easysend/internal/settings"
	"easysend/ui/internal/design"
	"errors"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/files"
)

func (s *Screen) pickFolder() {
	go func() {
		dir, err := files.PickFolder(context.Background(), s.u.App, files.FolderOptions{Title: design.Tr("Where should received files go?"), Directory: s.u.Engine.Settings.Get().DownloadDir})
		if errors.Is(err, giode.ErrCanceled) {
			return
		}
		s.u.App.Post(func() {
			if err != nil {
				s.u.Toast(giode.ToastError, design.Tr("Couldn't choose the folder: {error}", "error", err.Error()))
				return
			}
			s.u.UpdateSettings(func(st *settings.Settings) { st.DownloadDir = dir })
			s.u.Toast(giode.ToastSuccess, design.Tr("Received files now go to {folder}", "folder", dir))
		})
	}()
}
