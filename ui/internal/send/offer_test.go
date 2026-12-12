package send

import (
	"easysend/internal/engine"
	"easysend/internal/item"
	"testing"
	"time"
)

func TestAutomaticOffer(t *testing.T) {
	now := time.Unix(200, 0)
	selected := []item.Item{item.FromText("hello")}
	for _, tt := range []struct {
		name   string
		method method
		items  []item.Item
		pin    string
		valid  bool
		want   bool
	}{
		{"nearby stays private", nearby, selected, "", true, false},
		{"empty selection", browser, nil, "", true, false},
		{"missing required PIN", browser, selected, "", false, false},
		{"valid PIN", browser, selected, "1234", true, true},
		{"ordinary link", browser, selected, "", true, true},
		{"internet code", internet, selected, "", true, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			opts := engine.ShareOptions{PIN: tt.pin}
			o := schedule(now, tt.method, tt.items, opts, tt.valid)
			if got := o.ready.After(now); got != tt.want {
				t.Errorf("scheduled = %t, want %t", got, tt.want)
			}
			// Redrawing after creation or manual Stop must not schedule a replacement.
			o.ready = time.Time{}
			if !o.matches(tt.method, tt.items, opts, tt.valid) {
				t.Error("unchanged offer would restart")
			}
		})
	}
}

func TestOfferChanges(t *testing.T) {
	items := []item.Item{item.FromText("note")}
	opts := engine.ShareOptions{Expires: 24 * time.Hour}
	o := schedule(time.Now(), browser, items, opts, true)
	if o.matches(browser, items, engine.ShareOptions{MaxDownloads: 1}, true) || o.matches(internet, items, opts, true) || o.matches(browser, items, opts, false) {
		t.Error("changed options, method or validity must retire the previous offer")
	}
	o.retry = true
	if o.matches(browser, items, opts, true) {
		t.Error("explicit retry ignored")
	}
	o.retry = false
	items[0] = item.FromText("replacement")
	if o.matches(browser, items, opts, true) {
		t.Error("selection mutation changed the snapshot")
	}
}
