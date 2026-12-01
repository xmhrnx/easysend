package localsend

import (
	"context"
	"net/http"
	"net/url"
	"sync"
	"time"

	"easysend/internal/item"
)

// SendEvents reports a send's progress.
type SendEvents struct {
	// Accepted runs once the receiver accepted.
	Accepted func()
	// Progress reports n more bytes of items[i].
	Progress func(i int, n int64)
}

// Send offers items to dev and uploads them once accepted. pin is sent
// when the receiver asks for one (ErrPINRequired otherwise).
func (n *Node) Send(ctx context.Context, dev Device, items []item.Item, pin string, ev SendEvents) error {
	req := prepareRequest{Info: n.Self(), Files: map[string]FileMeta{}}
	for _, it := range items {
		fm := FileMeta{ID: it.ID, FileName: it.Name, Size: it.Size, FileType: it.MIME}
		if it.Kind == item.Text {
			fm.Preview = it.Text
		}
		req.Files[it.ID] = fm
	}
	u := dev.url("/prepare-upload")
	if pin != "" {
		u += "?pin=" + url.QueryEscape(pin)
	}
	// The receiver may take a while to answer: the user decides.
	var resp prepareResponse
	if err := n.postJSON(ctx, u, req, &resp); err != nil {
		return err
	}
	if ev.Accepted != nil {
		ev.Accepted()
	}
	if resp.SessionID == "" {
		// 204: delivered with the offer (a text message).
		if ev.Progress != nil {
			for i, it := range items {
				ev.Progress(i, it.Size)
			}
		}
		return nil
	}
	// Several files at once: each file costs a round trip, a new file on
	// the receiver (scanned there, on Windows) and a connection warming
	// up, which one after another left the network idle between small
	// files. Every file is still its own upload, as LocalSend expects.
	upCtx, stop := context.WithCancel(ctx)
	defer stop()
	sem := make(chan struct{}, parallelUploads)
	var (
		wg       sync.WaitGroup
		errMu    sync.Mutex
		firstErr error
	)
	for i, it := range items {
		tok, ok := resp.Files[it.ID]
		if !ok {
			continue // the receiver skipped this file
		}
		select {
		case sem <- struct{}{}:
		case <-upCtx.Done():
		}
		if upCtx.Err() != nil {
			break
		}
		wg.Add(1)
		go func(i int, it item.Item, tok string) {
			defer wg.Done()
			defer func() { <-sem }()
			err := n.upload(upCtx, dev, resp.SessionID, it, tok, func(k int64) {
				if ev.Progress != nil {
					ev.Progress(i, k)
				}
			})
			if err != nil {
				errMu.Lock()
				if firstErr == nil {
					firstErr = err
				}
				errMu.Unlock()
				stop()
			}
		}(i, it, tok)
	}
	wg.Wait()
	if ctx.Err() != nil {
		n.cancelRemote(dev, resp.SessionID)
		return ErrCanceled
	}
	return firstErr
}

// parallelUploads is how many files of a send go up at once.
const parallelUploads = 4

func (n *Node) cancelRemote(dev Device, sid string) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, dev.url("/cancel")+"?sessionId="+url.QueryEscape(sid), nil)
	if err != nil {
		return
	}
	if resp, err := n.client.Do(req); err == nil {
		resp.Body.Close()
	}
}
