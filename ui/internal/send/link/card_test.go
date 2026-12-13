package link

import (
	"easysend/internal/engine"
	"testing"
)

func TestBrowserURL(t *testing.T) {
	c := Card{View: engine.ShareView{LANURL: "http://192.168.1.2/s/token"}, Anywhere: true}
	if got := c.url(); got != "" {
		t.Fatalf("showed %q while waiting for the internet link", got)
	}
	c.View.AnywhereURL = "https://example.com/s/token"
	if got := c.url(); got != c.View.AnywhereURL {
		t.Errorf("internet link = %q", got)
	}
	c.Anywhere = false
	if got := c.url(); got != c.View.LANURL {
		t.Errorf("local link = %q", got)
	}
}
