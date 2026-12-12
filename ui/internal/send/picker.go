package send

import (
	"context"
	"easysend/internal/item"
	"easysend/ui/internal/design"
	"easysend/ui/platform"
	"errors"
	"io"
	"os"
	"path/filepath"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/files"
)

// PickFiles shows the file picker and adds the chosen files.
func (u *Selection) PickFiles() {
	u.pick("noun.files", func(ctx context.Context) ([]giode.PickedFile, error) {
		return files.Pick(ctx, u.App, files.PickOptions{Multiple: true})
	})
}

// pickMedia shows the photo library (the Photos picker on iOS) and adds
// the chosen photos and videos, as their original files.
func (u *Selection) pickMedia() {
	u.pick("noun.photos", func(ctx context.Context) ([]giode.PickedFile, error) {
		return files.PickMedia(ctx, u.App, files.MediaOptions{})
	})
}

// pick runs a picker on a goroutine and adds what was chosen.
func (u *Selection) pick(what string, picker func(context.Context) ([]giode.PickedFile, error)) {
	go func() {
		files, err := picker(context.Background())
		if errors.Is(err, giode.ErrCanceled) {
			return
		}
		if err != nil {
			u.App.Post(func() {
				u.Toast(giode.ToastError, design.Tr("Couldn't open {what}: {error}", "what", design.Tr(what), "error", err.Error()))
			})
			return
		}
		var added []item.Item
		for _, f := range files {
			it, err := pickedItem(f)
			f.Close() //nolint:gosec // only read; pickedItem reports a failed copy
			if err != nil {
				u.App.Post(func() {
					u.Toast(giode.ToastError, design.Tr("Couldn't read {name}: {error}", "name", f.Name, "error", err.Error()))
				})
				continue
			}
			added = append(added, it)
		}
		u.App.Post(func() { u.AddItems(added) })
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
func (u *Selection) pickFolder() {
	go func() {
		dir, err := files.PickFolder(context.Background(), u.App, files.FolderOptions{Title: design.Tr("Choose a folder to send")})
		if errors.Is(err, giode.ErrCanceled) {
			return
		}
		if err != nil {
			u.App.Post(func() {
				u.Toast(giode.ToastError, design.Tr("Couldn't open the folder: {error}", "error", err.Error()))
			})
			return
		}
		u.AddPaths([]string{dir})
	}()
}
