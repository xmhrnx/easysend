package engine

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
	"time"

	"easysend/internal/item"
)

// TestRelayServe keeps two links open through a local relay, for a
// browser test to download from: EASYSEND_RELAY set to `wrangler dev` in
// relay/, RELAY_TEST_OUT a file to write the links and the big file's
// hash to.
func TestRelayServe(t *testing.T) {
	out := os.Getenv("RELAY_TEST_OUT")
	if os.Getenv("EASYSEND_RELAY") == "" || out == "" {
		t.Skip("set EASYSEND_RELAY and RELAY_TEST_OUT")
	}
	e := newEngine(t, "Alice")
	dir := t.TempDir()
	big := filepath.Join(dir, "movie.bin")
	f, _ := os.Create(big)
	buf := make([]byte, 1<<20)
	h := sha256.New()
	for i := 0; i < 40; i++ {
		for j := range buf {
			buf[j] = byte(i*7 + j)
		}
		f.Write(buf)
		h.Write(buf)
	}
	f.Close()
	it, _ := item.FromFile(big)
	note := item.FromText("Hello from far away")
	open := e.CreateShare([]item.Item{it, note}, ShareOptions{})
	locked := e.CreateShare([]item.Item{it}, ShareOptions{PIN: "4321"})
	url := func(token string) string {
		for i := 0; i < 100; i++ {
			for _, s := range e.Shares() {
				if s.Token == token && s.AnywhereURL != "" {
					return s.AnywhereURL
				}
			}
			time.Sleep(100 * time.Millisecond)
		}
		t.Fatal("relay never connected")
		return ""
	}
	os.WriteFile(out, []byte(url(open.Token)+"\n"+url(locked.Token)+"\n"+hex.EncodeToString(h.Sum(nil))+"\n"), 0o644)
	deadline := time.Now().Add(150 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(out + ".done"); err == nil {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	for _, tr := range e.Transfers.List() {
		t.Logf("activity: %s %v %d/%d", tr.Peer, tr.Status, tr.Done, tr.Total)
	}
	for _, s := range e.Shares() {
		t.Logf("share %s downloads %d", s.Token[:4], s.Downloads)
	}
}
