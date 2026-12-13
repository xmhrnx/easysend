package send

import (
	"easysend/internal/engine"
	"easysend/internal/item"
	"easysend/internal/transfer"
	"easysend/ui/internal/send/link"
	"slices"
	"time"

	"gioui.org/layout"
	"github.com/xmhrnx/giode/v2/ui/components/kit"
)

// Hold a snapshot, since removing an item edits the selection in place.
// A stopped, expired or failed offer stays stopped until an explicit retry
// or a new selection. Layout can run more than once for the same frame.
type offerState struct {
	method    method
	items     []item.Item
	options   engine.ShareOptions
	valid     bool
	retry     bool
	ready     time.Time
	token, id string
	card      *link.Card // Keep the same controls while switching tabs.
}

func (o *offerState) matches(m method, items []item.Item, options engine.ShareOptions, valid bool) bool {
	return !o.retry && o.method == m && o.valid == valid && o.options == options &&
		slices.EqualFunc(o.items, items, func(a, b item.Item) bool { return a.ID == b.ID })
}

// Withdraw retires a link or pending code. Active transfers finish independently.
func (s *Screen) Withdraw() {
	e := s.u.Engine
	for i := range s.offers {
		s.offers[i].withdraw(e)
	}
}

func (o *offerState) withdraw(e *engine.Engine) {
	if o.token != "" {
		e.StopShare(o.token)
	}
	if o.id != "" {
		if t, ok := e.Transfers.Get(o.id); ok && t.Status == transfer.Waiting {
			e.Transfers.Cancel(o.id)
		}
	}
	*o = offerState{}
}

// schedule coalesces consecutive picker events and PIN edits. Invalid
// options must never fall back to an unprotected link.
func schedule(now time.Time, m method, items []item.Item, opts engine.ShareOptions, valid bool) offerState {
	o := offerState{method: m, items: slices.Clone(items), options: opts, valid: valid}
	if m != nearby && valid && len(items) > 0 {
		delay := 180 * time.Millisecond
		if opts.PIN != "" {
			delay = 500 * time.Millisecond
		}
		o.ready = now.Add(delay)
	}
	return o
}

// Keep a published offer for each method, even while Nearby is selected.
// A changed selection invalidates both. Link options affect only the browser.
func (s *Screen) reconcile(gtx layout.Context) {
	selected := s.route(s.method.selected)
	for _, m := range [...]method{internet, browser} {
		o := &s.offers[m]
		if m != selected && o.method == nearby {
			continue
		}
		opts, valid := engine.ShareOptions{}, true
		if m == browser {
			opts, valid = s.link.Settings()
		}
		if !o.matches(m, s.u.Items, opts, valid) {
			o.withdraw(s.u.Engine)
			if m == selected {
				*o = schedule(gtx.Now, m, s.u.Items, opts, valid)
			}
		}
	}
	if selected == nearby {
		return
	}
	o := &s.offers[selected]
	if o.ready.IsZero() {
		return
	}
	if gtx.Now.Before(o.ready) {
		kit.RequestFrameAt(gtx, o.ready)
		return
	}
	o.ready = time.Time{}
	if selected == browser {
		o.token = s.u.Engine.CreateShare(o.items, o.options).Token
	} else {
		o.id = s.u.Engine.SendInternet(o.items)
		s.u.Watch(o.id, engine.Peer{}, o.items)
	}
}

// Both browser entry points use the same live link and access settings.
func (s *Screen) route(tab method) method {
	if tab == internet && s.audience.Second {
		return browser
	}
	return tab
}
