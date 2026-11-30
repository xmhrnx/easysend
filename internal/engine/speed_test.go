package engine

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"easysend/internal/item"
	"easysend/internal/settings"
	"easysend/internal/transfer"
)

func TestSpeedLoopback(t *testing.T) {
	if os.Getenv("SPEED") == "" {
		t.Skip("set SPEED=1")
	}
	a, b := newEngine(t, "A"), newEngine(t, "B")
	_ = b.UpdateSettings(func(s *settings.Settings) { s.AutoAccept = settings.AcceptEveryone })
	dev, err := a.AddByAddress(context.Background(), "127.0.0.1:"+strconv.Itoa(b.Self().Port))
	if err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(t.TempDir(), "big.bin")
	f, _ := os.Create(src)
	buf := make([]byte, 1<<20)
	for i := range buf {
		buf[i] = byte(i * 7)
	}
	for i := 0; i < 1024; i++ {
		f.Write(buf)
	}
	f.Close()
	it, _ := item.FromFile(src)
	start := time.Now()
	id := a.SendNearby(dev, []item.Item{it}, "")
	for {
		tr, _ := a.Transfers.Get(id)
		if tr.Status.Finished() {
			if tr.Status != transfer.Done {
				t.Fatal(tr.Status)
			}
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	d := time.Since(start)
	t.Logf("1 GiB in %v = %.0f MB/s", d, 1024/d.Seconds())
}

func TestSpeedManyFiles(t *testing.T) {
	if os.Getenv("SPEED") == "" {
		t.Skip("set SPEED=1")
	}
	a, b := newEngine(t, "A"), newEngine(t, "B")
	_ = b.UpdateSettings(func(s *settings.Settings) { s.AutoAccept = settings.AcceptEveryone })
	dev, err := a.AddByAddress(context.Background(), "127.0.0.1:"+strconv.Itoa(b.Self().Port))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	buf := make([]byte, 256<<10)
	var items []item.Item
	for i := 0; i < 400; i++ {
		p := filepath.Join(dir, "photo"+strconv.Itoa(i)+".jpg")
		_ = os.WriteFile(p, buf, 0o644)
		it, _ := item.FromFile(p)
		items = append(items, it)
	}
	start := time.Now()
	id := a.SendNearby(dev, items, "")
	for {
		tr, _ := a.Transfers.Get(id)
		if tr.Status.Finished() {
			if tr.Status != transfer.Done {
				t.Fatal(tr.Status)
			}
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	d := time.Since(start)
	n, _ := os.ReadDir(b.Settings.Get().DownloadDir)
	t.Logf("400 x 256 KiB in %v = %.0f MB/s, %d files received", d, 100/d.Seconds(), len(n))
}
