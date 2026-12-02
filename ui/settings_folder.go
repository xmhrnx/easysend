package ui

import (
	"context"
	"errors"

	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/system/files"

	"easysend/internal/settings"
)

func (s *settingsScreen) pickFolder() {
	go func() {
		dir, err := files.PickFolder(context.Background(), s.u.app, files.FolderOptions{Title: "Where should received files go?", Directory: s.u.eng.Settings.Get().DownloadDir})
		if errors.Is(err, giode.ErrCanceled) {
			return
		}
		s.u.app.Post(func() {
			if err != nil {
				s.u.toast(giode.ToastError, "Couldn't choose the folder: "+err.Error())
				return
			}
			_ = s.u.eng.UpdateSettings(func(st *settings.Settings) { st.DownloadDir = dir })
			s.u.toast(giode.ToastSuccess, "Received files now go to "+dir)
		})
	}()
}
