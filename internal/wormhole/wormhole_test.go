package wormhole

import (
	"archive/zip"
	"easysend/internal/item"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestNormalizeCode(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ in, want string }{
		{" 7 Guitarist Revenge ", "7-guitarist-revenge"},
		{"wormhole-transfer:3-able-baker", "3-able-baker"},
	} {
		if got := NormalizeCode(c.in); got != c.want {
			t.Errorf("%q: %q", c.in, got)
		}
	}
}

func TestEntries(t *testing.T) {
	t.Parallel()
	items := []item.Item{{Name: "Pics/a.jpg", Group: "Pics"}, {Name: "Pics/s/b.jpg", Group: "Pics"}}
	if folderName(items) != "Pics" {
		t.Fatal(folderName(items))
	}
	e := entries(items)
	if e[0].Path != "a.jpg" || e[1].Path != "s/b.jpg" {
		t.Fatal(e)
	}
	mixed := []item.Item{{Name: "a.txt"}, {Name: "Text.txt"}}
	if folderName(mixed) != "EasySend (2 files)" || entries(mixed)[0].Path != "a.txt" {
		t.Fatal(folderName(mixed))
	}
}

func TestUnzipLimit(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	zpath := filepath.Join(dir, "in.zip")
	zf, err := os.Create(zpath) //nolint:gosec // G304: the test's own temp folder
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(zf)
	for _, name := range []string{"a.txt", "../b.txt"} {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte("12345")); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := unzip(zf, filepath.Join(dir, "ok"), 10); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "ok", "b.txt")); err != nil {
		t.Fatal(err)
	}
	if err := unzip(zf, filepath.Join(dir, "big"), 9); !errors.Is(err, errTooBig) {
		t.Fatalf("over the announced size: %v", err)
	}
	if err := zf.Close(); err != nil {
		t.Fatal(err)
	}
}
