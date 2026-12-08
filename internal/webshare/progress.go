package webshare

import (
	"io"
	"net/http"
	"time"
)

// stallTimeout ends a browser transfer that moved no data for this long,
// so a client that stops reading or sending can't hold a connection and
// an open file forever. A timeout for the whole request would cut off
// big files on slow links instead.
const stallTimeout = 2 * time.Minute

type countingWriter struct {
	http.ResponseWriter
	fn func(int64)
	// rc, when set, pushes the connection's write deadline back on
	// every write (see stallTimeout).
	rc *http.ResponseController
}

type nopRW struct{ io.Writer }

// newDownloadWriter wraps a response for a download: it counts the
// bytes sent and gives up when the browser stops taking them. Call
// done when the response is written.
func newDownloadWriter(w http.ResponseWriter, count func(int64)) *countingWriter {
	return &countingWriter{ResponseWriter: w, fn: count, rc: http.NewResponseController(w)}
}

func (c *countingWriter) Write(p []byte) (int, error) {
	if c.rc != nil {
		// Fails only where deadlines aren't supported; then there's none.
		_ = c.rc.SetWriteDeadline(time.Now().Add(stallTimeout))
	}
	n, err := c.ResponseWriter.Write(p)
	if c.fn != nil && n > 0 {
		c.fn(int64(n))
	}
	return n, err
}

// done clears the write deadline: net/http keeps it on the connection
// for the next request otherwise.
func (c *countingWriter) done() {
	if c.rc != nil {
		_ = c.rc.SetWriteDeadline(time.Time{}) // not supported: nothing was set
	}
}

func (nopRW) Header() http.Header { return http.Header{} }
func (nopRW) WriteHeader(int)     {}

// stallReader reads a request body, giving up when the browser stops
// sending (see stallTimeout). net/http resets the read deadline for the
// connection's next request.
type stallReader struct {
	r  io.Reader
	rc *http.ResponseController
}

func (s stallReader) Read(p []byte) (int, error) {
	// Fails only where deadlines aren't supported; then there's none.
	_ = s.rc.SetReadDeadline(time.Now().Add(stallTimeout))
	return s.r.Read(p)
}
