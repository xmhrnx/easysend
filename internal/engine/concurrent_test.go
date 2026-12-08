package engine

import (
	"context"
	"easysend/internal/item"
	"easysend/internal/settings"
	"easysend/internal/transfer"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"testing"
)

// TestConcurrentSends sends to one device twice at once, and from a
// second device meanwhile: every transfer goes through, and files with
// the same name all land, side by side.
func TestConcurrentSends(t *testing.T) {
	t.Parallel()
	a, b, c := newEngine(t, "Alice"), newEngine(t, "Bob"), newEngine(t, "Carol")
	_ = b.UpdateSettings(func(s *settings.Settings) { s.AutoAccept = settings.AcceptEveryone })
	addr := "127.0.0.1:" + strconv.Itoa(b.Self().Port)
	devA, err := a.AddByAddress(context.Background(), addr)
	if err != nil {
		t.Fatal(err)
	}
	devC, err := c.AddByAddress(context.Background(), addr)
	if err != nil {
		t.Fatal(err)
	}
	mk := func(content string) item.Item {
		p := filepath.Join(t.TempDir(), "report.pdf")
		data := make([]byte, 4<<20) // big enough to overlap
		copy(data, content)
		if err := os.WriteFile(p, data, 0o600); err != nil {
			t.Fatal(err)
		}
		it, _ := item.FromFile(p)
		return it
	}
	type send struct {
		e  *Engine
		id string
	}
	sends := []send{
		{a, a.SendNearby(devA, []item.Item{mk("one")}, "")},
		{a, a.SendNearby(devA, []item.Item{mk("two")}, "")},
		{c, c.SendNearby(devC, []item.Item{mk("three")}, "")},
	}
	for _, s := range sends {
		waitFor(t, func() bool { tr, _ := s.e.Transfers.Get(s.id); return tr.Status.Finished() })
		if tr, _ := s.e.Transfers.Get(s.id); tr.Status != transfer.Done {
			t.Fatalf("%+v", tr)
		}
	}
	entries, _ := os.ReadDir(b.Settings.Get().DownloadDir)
	var got []string
	for _, e := range entries {
		b, _ := os.ReadFile(filepath.Join(b.Settings.Get().DownloadDir, e.Name()))
		got = append(got, e.Name()+"="+string(b[:5]))
	}
	sort.Strings(got)
	if len(got) != 3 {
		t.Fatalf("want 3 files, got %v", got)
	}
	t.Log(got)
}
