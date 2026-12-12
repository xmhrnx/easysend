package send

import (
	"easysend/internal/engine"
	"easysend/internal/item"
	"easysend/internal/transfer"
	"easysend/ui/internal/view"
	"testing"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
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
		t.Error("offer matched a different configuration or method")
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

func offerScreen(t *testing.T) *Screen {
	t.Helper()
	e := &engine.Engine{Transfers: transfer.NewRegistry(t.TempDir(), nil)}
	u := &Selection{Context: &view.Context{Engine: e}, items: []item.Item{item.FromText("hello")}}
	return &Screen{u: u, method: &methodSelector{}, link: newLinkPanel(u)}
}

func TestOffersSurviveTabChanges(t *testing.T) {
	s := offerScreen(t)
	gtx := layout.Context{Now: time.Unix(200, 0), Ops: new(op.Ops)}
	id := s.u.Engine.Transfers.Start(transfer.Transfer{Status: transfer.Waiting}, nil)
	opts, valid := s.link.settings()
	card := &shareCard{}
	s.offers[browser] = offerState{method: browser, items: s.u.items, options: opts, valid: valid, token: "link", card: card}
	s.offers[internet] = offerState{method: internet, items: s.u.items, valid: true, id: id}
	for _, m := range []method{browser, internet, nearby, internet, browser} {
		s.method.selected = m
		gtx.Now = gtx.Now.Add(time.Second)
		s.reconcile(gtx)
		if link := s.offers[browser]; link.token != "link" || link.card != card || !link.ready.IsZero() {
			t.Fatalf("tab %d replaced the browser link", m)
		}
		if code := s.offers[internet]; code.id != id || !code.ready.IsZero() {
			t.Fatalf("tab %d replaced the internet code", m)
		}
	}
}

func TestCanceledCodeStaysStoppedAcrossTabs(t *testing.T) {
	s := offerScreen(t)
	r := s.u.Engine.Transfers
	id := r.Start(transfer.Transfer{Status: transfer.Waiting}, nil)
	s.offers[internet] = offerState{method: internet, items: s.u.items, valid: true, id: id}
	r.Cancel(id)
	gtx := layout.Context{Now: time.Unix(200, 0), Ops: new(op.Ops)}
	s.method.selected = nearby
	s.reconcile(gtx)
	s.method.selected = internet
	s.reconcile(gtx)
	if code := s.offers[internet]; code.id != id || !code.ready.IsZero() {
		t.Fatal("returning to Internet restarted a canceled code")
	}
	s.offers[internet].retry = true
	s.reconcile(gtx)
	if code := s.offers[internet]; code.id != "" || code.ready.IsZero() {
		t.Fatal("explicit retry did not schedule a new code")
	}
}

func TestSelectionChangeWhileNearby(t *testing.T) {
	for _, tt := range []struct {
		name          string
		before, after transfer.Status
	}{
		{"withdraw waiting code", transfer.Waiting, transfer.Canceled},
		{"preserve active transfer", transfer.Active, transfer.Active},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s := offerScreen(t)
			id := s.u.Engine.Transfers.Start(transfer.Transfer{Status: tt.before}, nil)
			s.offers[internet] = offerState{method: internet, items: s.u.items, valid: true, id: id}
			s.u.items = nil
			s.reconcile(layout.Context{Now: time.Now()})
			tr, ok := s.u.Engine.Transfers.Get(id)
			if !ok || tr.Status != tt.after || s.offers[internet].id != "" {
				t.Fatalf("after clearing selection: status %v, retained ID %q", tr.Status, s.offers[internet].id)
			}
		})
	}
}

func TestLinkChangesDoNotRestartInternet(t *testing.T) {
	s := offerScreen(t)
	gtx := layout.Context{Now: time.Unix(200, 0), Ops: new(op.Ops)}
	id := s.u.Engine.Transfers.Start(transfer.Transfer{Status: transfer.Waiting}, nil)
	s.offers[internet] = offerState{method: internet, items: s.u.items, valid: true, id: id}
	s.method.selected = browser
	s.reconcile(gtx)
	s.link.limit.SetSelected(1)
	s.reconcile(gtx)
	if link := s.offers[browser]; link.options.MaxDownloads != 1 || link.ready.IsZero() {
		t.Fatal("link was not rescheduled with updated download limit")
	}
	s.method.selected = internet
	gtx.Now = gtx.Now.Add(time.Second)
	s.reconcile(gtx)
	if s.offers[internet].id != id || s.offers[browser].token != "" {
		t.Fatal("replaced internet code or published a hidden link")
	}
}
