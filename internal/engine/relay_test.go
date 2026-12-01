package engine

import (
	"context"
	"crypto/sha256"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"easysend/internal/item"
)

// TestRelayEndToEnd runs against a local relay: EASYSEND_RELAY set to
// `wrangler dev` in relay/.
func TestRelayEndToEnd(t *testing.T) {
	if os.Getenv("EASYSEND_RELAY") == "" {
		t.Skip("set EASYSEND_RELAY to a running relay")
	}
	e := newEngine(t, "Alice")
	dir := t.TempDir()
	big := filepath.Join(dir, "movie.bin")
	f, _ := os.Create(big)
	buf := make([]byte, 1<<20)
	h := sha256.New()
	for i := 0; i < 150; i++ { // over two parts of 64 MiB
		for j := range buf {
			buf[j] = byte(i + j)
		}
		f.Write(buf)
		h.Write(buf)
	}
	f.Close()
	want := h.Sum(nil)
	it, _ := item.FromFile(big)
	v := e.CreateShare([]item.Item{it}, ShareOptions{})
	deadline := time.Now().Add(10 * time.Second)
	for v.AnywhereURL == "" && time.Now().Before(deadline) {
		time.Sleep(100 * time.Millisecond)
		for _, s := range e.Shares() {
			if s.Token == v.Token {
				v = s
			}
		}
	}
	if v.AnywhereURL == "" {
		t.Fatal("relay never connected")
	}
	t.Log(v.AnywhereURL)

	// The page.
	resp, err := http.Get(v.AnywhereURL)
	if err != nil {
		t.Fatal(err)
	}
	page, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || !strings.Contains(string(page), "movie.bin") {
		t.Fatalf("page: %d %.300s", resp.StatusCode, page)
	}
	// The file, whole.
	start := time.Now()
	resp, err = http.Get(v.AnywhereURL + "/f/0")
	if err != nil {
		t.Fatal(err)
	}
	g := sha256.New()
	n, err := io.Copy(g, resp.Body)
	resp.Body.Close()
	if err != nil || n != 150<<20 || string(g.Sum(nil)) != string(want) {
		t.Fatalf("file: %d bytes, err %v, length header %q", n, err, resp.Header.Get("Content-Length"))
	}
	t.Logf("150 MiB through the relay in %v, Content-Length %s", time.Since(start), resp.Header.Get("Content-Length"))
	// A range, as a resumed download asks.
	req, _ := http.NewRequest("GET", v.AnywhereURL+"/f/0", nil)
	req.Header.Set("Range", "bytes=100-199")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	part, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 206 || len(part) != 100 || part[0] != byte(100) {
		t.Fatalf("range: %d, %d bytes", resp.StatusCode, len(part))
	}
	// Nothing else of the device is reachable.
	for _, p := range []string{"/r/" + e.Settings.Get().DropToken, "/", "/s/" + v.Token + "/../../r/x"} {
		resp, err := http.Get(strings.TrimSuffix(v.AnywhereURL, "/s/"+v.Token) + p)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode != 404 {
				t.Fatalf("%s reachable: %d", p, resp.StatusCode)
			}
		}
	}

	// A PIN-protected link: the form, a wrong PIN, the right one.
	locked := e.CreateShare([]item.Item{it}, ShareOptions{PIN: "4321"})
	var lurl string
	for i := 0; i < 50 && lurl == ""; i++ {
		for _, s := range e.Shares() {
			if s.Token == locked.Token {
				lurl = s.AnywhereURL
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	jar, _ := cookiejar.New(nil)
	cl := &http.Client{Jar: jar}
	resp, _ = cl.Get(lurl)
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if !strings.Contains(string(b), `action="`+locked.Token+`/pin"`) {
		t.Fatalf("PIN form: %.400s", b)
	}
	resp, _ = cl.PostForm(lurl+"/pin", url.Values{"pin": {"0000"}})
	b, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	if !strings.Contains(string(b), "isn&#39;t right") {
		t.Fatalf("wrong PIN: %d %s", resp.StatusCode, b[strings.Index(string(b), "<body>"):])
	}
	resp, _ = cl.PostForm(lurl+"/pin", url.Values{"pin": {"4321"}})
	b, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || !strings.Contains(string(b), "movie.bin") || resp.Request.URL.String() != lurl {
		t.Fatalf("right PIN: %d at %s: %.300s", resp.StatusCode, resp.Request.URL, b)
	}

	// The sender goes away: an offline page, not an error.
	e.StopShare(v.Token)
	e.StopShare(locked.Token)
	time.Sleep(time.Second)
	resp, err = http.Get(v.AnywhereURL)
	if err != nil {
		t.Fatal(err)
	}
	b, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 503 || !strings.Contains(string(b), "offline") {
		t.Fatalf("offline: %d %.200s", resp.StatusCode, b)
	}
	_ = context.Background
}
