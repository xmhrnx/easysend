package engine

import (
	"crypto/sha256"
	"easysend/internal/item"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestRelayServe keeps two links open through a local relay, for a
// browser test to download from: EASYSEND_RELAY set to `wrangler dev` in
// relay/, RELAY_TEST_OUT a file to write the links and the big file's
// hash to.
func TestRelayServe(t *testing.T) {
	t.Parallel()
	out := os.Getenv("RELAY_TEST_OUT")
	if os.Getenv("EASYSEND_RELAY") == "" || out == "" {
		t.Skip("set EASYSEND_RELAY and RELAY_TEST_OUT")
	}
	e := newEngine(t, "Alice")
	dir := t.TempDir()
	big := filepath.Join(dir, "movie.bin")
	sum := writeMovie(t, big)
	it, _ := item.FromFile(big)
	note := item.FromText("Hello from far away")
	open := e.CreateShare([]item.Item{it, note}, ShareOptions{})
	locked := e.CreateShare([]item.Item{it}, ShareOptions{PIN: "4321"})
	url := func(token string) string {
		for range 100 {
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
	links := url(open.Token) + "\n" + url(locked.Token) + "\n" + sum + "\n"
	if err := os.WriteFile(out, []byte(links), 0o600); err != nil { //nolint:gosec // G703: RELAY_TEST_OUT is set by whoever runs this manual test
		t.Fatal(err)
	}
	deadline := time.Now().Add(150 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(out + ".done"); err == nil { //nolint:gosec // G703: RELAY_TEST_OUT is set by whoever runs this manual test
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

// writeMovie writes 40 MiB of varied bytes to p and returns their
// SHA-256, in hex.
func writeMovie(t *testing.T, p string) string {
	t.Helper()
	f, err := os.Create(p) //nolint:gosec // G304: a path in the test's temp dir
	if err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 1<<20)
	h := sha256.New()
	for i := range 40 {
		for j := range buf {
			buf[j] = byte(i*7 + j)
		}
		if _, err := f.Write(buf); err != nil {
			t.Fatal(err)
		}
		h.Write(buf)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(h.Sum(nil))
}
