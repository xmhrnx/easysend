package wormhole

import (
	"context"
	"errors"
	"io"
	"strings"

	ww "github.com/psanford/wormhole-william/wormhole"
)

// Receive connects with code and returns the offer; Save or Reject it.
func Receive(ctx context.Context, o Options, code string) (*Offer, error) {
	code = NormalizeCode(code)
	msg, err := o.client().Receive(ctx, code)
	if err != nil {
		return nil, err
	}
	of := &Offer{Name: msg.Name, Size: msg.UncompressedBytes64, Files: msg.FileCount, msg: msg}
	switch msg.Type {
	case ww.TransferText:
		of.IsText = true
	case ww.TransferDirectory:
		of.IsFolder = true
	case ww.TransferFile:
		of.Files = 1
	default:
		// The library refuses other offers before this, but a new kind
		// is safest saved as one file.
		of.Files = 1
	}
	return of, nil
}

// Reject declines the offer.
func (o *Offer) Reject() error { return o.msg.Reject() }

// ReadText returns a text message.
func (o *Offer) ReadText() (string, error) {
	// Wormhole has already decoded the entire text offer into memory.
	// A fixed-size reader here would silently discard the end of a message.
	if o.msg.Type != ww.TransferText {
		return "", errors.New("expected a text offer")
	}
	var text strings.Builder
	text.Grow(o.msg.TransferBytes)
	_, err := io.Copy(&text, o.msg)
	return text.String(), err
}
