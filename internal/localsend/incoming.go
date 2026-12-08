package localsend

import (
	"context"
	"io"
	"time"
)

// session is an incoming transfer. Its fields other than id, sender,
// sizes, ctx and cancel are guarded by Node.mu; sink is set once, before
// any upload is let in. Whoever removes a session from Node.sessions
// closes its sink, so it's closed exactly once.
type session struct {
	id      string
	sender  string
	sizes   map[string]int64 // declared file sizes, by file ID
	tokens  map[string]string
	pending map[string]bool
	sink    Sink
	// ctx lives as long as the session, across its upload requests, and
	// is what its sink's writes are canceled by.
	ctx    context.Context //nolint:containedctx // the session outlives any one request; see above
	cancel context.CancelFunc
	last   time.Time
}

// Incoming is a transfer offered by a peer.
type Incoming struct {
	Sender Device
	Files  []FileMeta
	// Cancel stops the transfer from this side.
	Cancel func()
}

// Sink receives the files of an accepted transfer.
type Sink interface {
	// Write stores the content of file id, read from r.
	Write(ctx context.Context, id string, r io.Reader) error
	// Close ends the transfer: err is nil when every file arrived.
	Close(err error)
}
