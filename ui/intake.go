package ui

import (
	"context"
	"easysend/internal/item"
	"easysend/ui/platform"
	"errors"
	"io"
	"os"
	"path/filepath"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/files"
)

// AddPaths adds files or folders to the selection (drag and drop, "Open
// with", the file manager's context menu) and shows the Send screen.
func (u *UI) AddPaths(paths []string) {
	go func() {
		var added []item.Item
		var firstErr error
		for _, p := range paths {
			its, err := item.FromPath(p)
			if err != nil && firstErr == nil {
				firstErr = err
			}
			added = append(added, its...)
		}
		u.app.Post(func() {
			u.addItems(added)
			if firstErr != nil {
				u.toast(giode.ToastError, tr("Couldn't add: {error}", "error", firstErr.Error()))
			}
		})
	}()
}

func (u *UI) addItems(its []item.Item) {
	if len(its) == 0 {
		return
	}
	u.items = append(u.items, its...)
	u.current = screenSend
	u.app.ShowWindow()
}

func (u *UI) removeItem(id string) {
	giode.AfterLayout(func() {
		for i, it := range u.items {
			if it.ID == id {
				u.items = append(u.items[:i], u.items[i+1:]...)
				return
			}
		}
	})
}

// clearItems empties the active group; with other groups, it goes.
func (u *UI) clearItems() {
	giode.AfterLayout(func() {
		u.items = nil
		u.dropEmptyGroups()
	})
}

// sent takes items that were delivered off the send list, unless the
// user keeps the list (Settings → Sending). Items added since stay.
func (u *UI) sent(items []item.Item) {
	if u.eng.Settings.Get().KeepAfterSend {
		return
	}
	done := make(map[string]bool, len(items))
	for _, it := range items {
		done[it.ID] = true
	}
	// From whichever group they're in now: the user may have moved on
	// to another group while they went.
	giode.AfterLayout(func() {
		u.saveGroup()
		for g, items := range u.groups {
			var kept []item.Item
			for _, it := range items {
				if !done[it.ID] {
					kept = append(kept, it)
				}
			}
			u.groups[g] = kept
		}
		u.items = u.groups[u.group]
		u.dropEmptyGroups()
	})
}

// pickFiles shows the file picker and adds the chosen files.
func (u *UI) pickFiles() {
	u.pick("noun.files", func(ctx context.Context) ([]giode.PickedFile, error) {
		return files.Pick(ctx, u.app, files.PickOptions{Multiple: true})
	})
}

// pickMedia shows the photo library (the Photos picker on iOS) and adds
// the chosen photos and videos, as their original files.
func (u *UI) pickMedia() {
	u.pick("noun.photos", func(ctx context.Context) ([]giode.PickedFile, error) {
		return files.PickMedia(ctx, u.app, files.MediaOptions{})
	})
}

// pick runs a picker on a goroutine and adds what was chosen.
func (u *UI) pick(what string, picker func(context.Context) ([]giode.PickedFile, error)) {
	go func() {
		files, err := picker(context.Background())
		if errors.Is(err, giode.ErrCanceled) {
			return
		}
		if err != nil {
			u.app.Post(func() {
				u.toast(giode.ToastError, tr("Couldn't open {what}: {error}", "what", tr(what), "error", err.Error()))
			})
			return
		}
		var added []item.Item
		for _, f := range files {
			it, err := pickedItem(f)
			f.Close() //nolint:gosec // only read; pickedItem reports a failed copy
			if err != nil {
				u.app.Post(func() {
					u.toast(giode.ToastError, tr("Couldn't read {name}: {error}", "name", f.Name, "error", err.Error()))
				})
				continue
			}
			added = append(added, it)
		}
		u.app.Post(func() { u.addItems(added) })
	}()
}

// pickedItem turns a picked file into an item; files without a path
// (phones) are copied to the outbox first, so they can be read again.
func pickedItem(f giode.PickedFile) (item.Item, error) {
	if f.Path != "" {
		return item.FromFile(f.Path)
	}
	dir := filepath.Join(platform.DataDir(), "outbox", item.NewID())
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return item.Item{}, err
	}
	dst := item.SafeJoin(dir, f.Name)
	out, err := os.Create(dst) //nolint:gosec // dst is SafeJoin'ed into the app's own outbox
	if err != nil {
		return item.Item{}, err
	}
	if _, err := io.Copy(out, f); err != nil {
		out.Close() //nolint:errcheck,gosec // the copy already failed; that's the error to report
		return item.Item{}, err
	}
	if err := out.Close(); err != nil {
		return item.Item{}, err
	}
	return item.FromFile(dst)
}

// pickFolder shows the folder picker and adds every file inside.
func (u *UI) pickFolder() {
	go func() {
		dir, err := files.PickFolder(context.Background(), u.app, files.FolderOptions{Title: tr("Choose a folder to send")})
		if errors.Is(err, giode.ErrCanceled) {
			return
		}
		if err != nil {
			u.app.Post(func() { u.toast(giode.ToastError, tr("Couldn't open the folder: {error}", "error", err.Error())) })
			return
		}
		u.AddPaths([]string{dir})
	}()
}

// pasteText adds the clipboard's text as an item.
func (u *UI) pasteText() {
	u.app.ReadClipboard(func(text string) {
		if text == "" {
			u.toast(giode.ToastInfo, tr("The clipboard has no text"))
			return
		}
		u.addItems([]item.Item{item.FromText(text)})
		u.toast(giode.ToastSuccess, tr("Added text from the clipboard"))
	})
}
