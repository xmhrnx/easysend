package wormhole

import (
	"archive/zip"
	"context"
	"easysend/internal/item"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// countingReader reports progress and stops when ctx ends. It lives
// only for one Save call: io.Reader has no way to take a context.
type countingReader struct {
	ctx context.Context //nolint:containedctx // a Reader can't take a context per call; this one lives only for one Save
	r   io.Reader
	fn  func(int64)
}

// errTooBig reports a folder that unpacks to more than its sender
// announced.
var errTooBig = errors.New("the folder is bigger than the sender said")

// Save stores the offered file or folder in dir and returns the path.
func (o *Offer) Save(ctx context.Context, dir string, progress func(n int64)) (string, error) {
	//nolint:gosec // G301: the user's downloads folder, which they browse like any other.
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	r := &countingReader{ctx: ctx, r: o.msg, fn: progress}
	if !o.IsFolder {
		dst := item.Unique(item.SafeJoin(dir, filepath.Base(o.Name)))
		return dst, writeFile(dst, r)
	}
	tmp, err := os.CreateTemp(dir, ".easysend-*.zip")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name()) //nolint:errcheck // best effort: a leftover hidden temp file is harmless
	defer tmp.Close()           //nolint:errcheck // unzip reads the data back through this handle, so a lost write shows up there
	if _, err := io.Copy(tmp, r); err != nil {
		return "", err
	}
	target := item.Unique(item.SafeJoin(dir, o.Name))
	return target, unzip(tmp, target, o.Size)
}

func writeFile(dst string, r io.Reader) error {
	f, err := os.Create(dst) //nolint:gosec // G304: dst is inside the save folder (item.SafeJoin)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, r); err != nil {
		_ = f.Close()      // the copy's error is the one to report
		_ = os.Remove(dst) // best effort: don't leave half a file
		return err
	}
	return f.Close()
}

// unzip unpacks f into target. limit is the size the sender announced
// (and the person accepted): a zip that unpacks to more is refused,
// rather than filling the disk from a small download.
func unzip(f *os.File, target string, limit int64) error {
	st, err := f.Stat()
	if err != nil {
		return err
	}
	zr, err := zip.NewReader(f, st.Size())
	if err != nil {
		return fmt.Errorf("reading the received folder: %w", err)
	}
	left := limit
	for _, zf := range zr.File {
		if zf.FileInfo().IsDir() {
			continue
		}
		n, err := unzipFile(zf, item.SafeJoin(target, zf.Name), left)
		if err != nil {
			return err
		}
		left -= n
	}
	return nil
}

// unzipFile writes one file of a zip to dst, failing with errTooBig when
// it holds more than limit bytes. It returns the bytes written.
func unzipFile(zf *zip.File, dst string, limit int64) (int64, error) {
	//nolint:gosec // G301: a folder in the user's downloads, which they browse like any other.
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return 0, err
	}
	rc, err := zf.Open()
	if err != nil {
		return 0, err
	}
	defer rc.Close()
	// One byte over the limit tells "exactly the limit" from "more".
	lr := &io.LimitedReader{R: rc, N: limit + 1}
	if err := writeFile(dst, lr); err != nil {
		return 0, err
	}
	n := limit + 1 - lr.N
	if n > limit {
		_ = os.Remove(dst) // best effort: the folder is refused anyway
		return n, errTooBig
	}
	return n, nil
}

func (c *countingReader) Read(p []byte) (int, error) {
	if err := c.ctx.Err(); err != nil {
		return 0, err
	}
	n, err := c.r.Read(p)
	if n > 0 && c.fn != nil {
		c.fn(int64(n))
	}
	return n, err
}
