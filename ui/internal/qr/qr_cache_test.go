package qr

import (
	"testing"
	"time"
)

func TestBitmapCache(t *testing.T) {
	posted := make(chan func(), qrCached+1)
	post := func(f func()) { posted <- f }
	var cache bitmapCache
	const url = "https://example.org/s/test"
	first := cache.get(post, url)
	if first != cache.get(post, url) || !first.readyAt.IsZero() {
		t.Fatal("pending request was not shared")
	}
	select {
	case complete := <-posted:
		complete()
	case <-time.After(5 * time.Second):
		t.Fatal("QR worker did not finish")
	}
	if first.image == nil || first.readyAt.IsZero() || cache.get(post, url).image != first.image {
		t.Fatal("rendered image not reused")
	}
	for i := range qrCached {
		cache.get(post, string(rune('a'+i)))
	}
	for range qrCached {
		(<-posted)()
	}
	if len(cache.entries) != qrCached {
		t.Fatalf("retained %d bitmaps", len(cache.entries))
	}
	for _, e := range cache.entries {
		if e.codeEntry == first {
			t.Error("oldest image retained")
		}
	}
}
