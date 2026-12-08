package webshare

import (
	"archive/zip"
	"easysend/internal/item"
	"easysend/internal/transfer"
	"errors"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
)

func start(t *testing.T) (*Server, string, string) {
	t.Helper()
	dl := t.TempDir()
	reg := transfer.NewRegistry(t.TempDir(), nil)
	s, err := Start(Config{
		Port: 0, Device: func() string { return "Test" }, Transfers: reg,
		SaveDir:     func() string { return dl },
		DropEnabled: func() bool { return true }, DropPIN: func() string { return "" },
		DropToken: func() string { return "droptok" },
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	})
	return s, "http://127.0.0.1:" + strconv.Itoa(s.Port()), dl
}

// do sends a request and returns the status and body.
func do(t *testing.T, c *http.Client, method, u, contentType, body string) (int, string) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), method, u, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	resp, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, string(b)
}

func get(t *testing.T, c *http.Client, u string) (int, string) {
	t.Helper()
	return do(t, c, http.MethodGet, u, "", "")
}

func shareFile(t *testing.T, s *Server, pin string) Share {
	t.Helper()
	p := filepath.Join(t.TempDir(), "hello.txt")
	if err := os.WriteFile(p, []byte("hello world"), 0o600); err != nil {
		t.Fatal(err)
	}
	it, err := item.FromFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return s.Add(Share{Items: []item.Item{it, item.FromText("note")}, PIN: pin})
}

func TestShareDownloadWithPIN(t *testing.T) {
	t.Parallel()
	s, base, _ := start(t)
	sh := shareFile(t, s, "1234")

	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	c := &http.Client{Jar: jar}
	if code, body := get(t, c, base+"/s/"+sh.Token); code != 200 || !strings.Contains(body, "Protected link") {
		t.Fatalf("want PIN page: %d", code)
	}
	if code, _ := get(t, c, base+"/s/"+sh.Token+"/f/0"); code != 401 {
		t.Fatalf("download without PIN: %d", code)
	}
	form := url.Values{"pin": {"1234"}}.Encode()
	if _, body := do(t, c, http.MethodPost, base+"/s/"+sh.Token+"/pin", "application/x-www-form-urlencoded", form); !strings.Contains(body, "hello.txt") {
		t.Fatal("share page missing file")
	}
	if code, body := get(t, c, base+"/s/"+sh.Token+"/f/0"); code != 200 || body != "hello world" {
		t.Fatalf("%d %q", code, body)
	}
	_, z := get(t, c, base+"/s/"+sh.Token+"/zip")
	zr, err := zip.NewReader(strings.NewReader(z), int64(len(z)))
	if err != nil || len(zr.File) != 2 {
		t.Fatalf("zip: %v", err)
	}
	// Neither counts: nothing is sent.
	do(t, c, http.MethodHead, base+"/s/"+sh.Token+"/f/0", "", "")
	do(t, c, http.MethodHead, base+"/s/"+sh.Token+"/zip", "", "")
	if got := s.Shares()[0].Downloads; got != 2 {
		t.Fatalf("downloads %d", got)
	}
	s.Remove(sh.Token)
	if code, _ := get(t, c, base+"/s/"+sh.Token); code != http.StatusGone {
		t.Fatal(code)
	}
}

func TestPINLocksAfterTries(t *testing.T) {
	t.Parallel()
	s, base, _ := start(t)
	sh := shareFile(t, s, "1234")
	// Guesses sent together still count against the limit.
	c := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}
	var wg sync.WaitGroup
	for i := range 3 * maxPINTries {
		wg.Go(func() {
			form := url.Values{"pin": {strconv.Itoa(5000 + i)}}.Encode()
			do(t, c, http.MethodPost, base+"/s/"+sh.Token+"/pin", "application/x-www-form-urlencoded", form)
		})
	}
	wg.Wait()
	s.mu.Lock()
	got := s.fails[sh.Token]
	s.mu.Unlock()
	if got != maxPINTries {
		t.Fatalf("counted %d wrong PINs", got)
	}
	if _, err := s.RemoteOpen(sh.Token, "1234"); !errors.Is(err, ErrPINLocked) {
		t.Fatalf("right PIN after lock: %v", err)
	}
}

func begin(t *testing.T, base, files string) string {
	t.Helper()
	code, body := do(t, http.DefaultClient, http.MethodPost, base+"/r/droptok/begin", "application/json", `{"files":`+files+`}`)
	if code != http.StatusOK {
		t.Fatal(code, body)
	}
	parts := strings.Split(body, `"batch":"`)
	if len(parts) != 2 {
		t.Fatal(body)
	}
	return strings.Split(parts[1], `"`)[0]
}

func TestDropUpload(t *testing.T) {
	t.Parallel()
	_, base, dl := start(t)
	batch := begin(t, base, `[{"name":"../a.txt","size":3}]`)
	if code, _ := do(t, http.DefaultClient, http.MethodPost, base+"/r/droptok/file?batch="+batch+"&i=0", "application/octet-stream", "abc"); code != http.StatusOK {
		t.Fatal(code)
	}
	got, err := os.ReadFile(filepath.Join(dl, "a.txt")) //nolint:gosec // G304: the test's own temp folder
	if err != nil || string(got) != "abc" {
		t.Fatal(err, string(got))
	}
	if code, _ := get(t, http.DefaultClient, base+"/r/wrong"); code != http.StatusGone {
		t.Fatal(code)
	}
}

func TestDropUploadLimits(t *testing.T) {
	t.Parallel()
	_, base, dl := start(t)
	batch := begin(t, base, `[{"name":"a.txt","size":3},{"name":"a.txt","size":3}]`)
	up := func(i int, body string) int {
		code, _ := do(t, http.DefaultClient, http.MethodPost, base+"/r/droptok/file?batch="+batch+"&i="+strconv.Itoa(i), "application/octet-stream", body)
		return code
	}
	if code := up(0, "abc"); code != http.StatusOK {
		t.Fatal(code)
	}
	if code := up(0, "abc"); code != http.StatusBadRequest {
		t.Fatalf("file sent twice: %d", code)
	}
	// More than announced: refused and not kept.
	if code := up(1, "abcdef"); code != http.StatusInternalServerError {
		t.Fatalf("oversized file: %d", code)
	}
	entries, err := os.ReadDir(dl)
	if err != nil || len(entries) != 1 || entries[0].Name() != "a.txt" {
		t.Fatal(err, entries)
	}
}
