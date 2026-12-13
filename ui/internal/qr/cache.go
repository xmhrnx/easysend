package qr

import (
	"image"
	"image/color"
	"time"

	"github.com/skip2/go-qrcode"
	prop "github.com/xmhrnx/giode/v2/ui/styles/properties"
)

// The UI thread owns the cache and GPU handles. Only rasterization runs
// on a worker. A pending entry coalesces repeated layouts.
type codeEntry struct {
	image   image.Image
	readyAt time.Time
}

const qrCached = 4
const qrPixels = 480

// At this size a linear search keeps both the images and keys bounded.
type bitmapCache struct {
	entries []cachedBitmap
}

type cachedBitmap struct {
	text string
	*codeEntry
}

func (c *bitmapCache) get(post func(func()), text string) *codeEntry {
	for _, e := range c.entries {
		if e.text == text {
			return e.codeEntry
		}
	}
	if len(c.entries) == qrCached {
		if img := c.entries[0].image; img != nil {
			prop.ForgetImage(img)
		}
		copy(c.entries, c.entries[1:])
		c.entries = c.entries[:qrCached-1]
	}
	entry := &codeEntry{}
	c.entries = append(c.entries, cachedBitmap{text, entry})
	go func() {
		img := qrImage(text)
		post(func() { entry.image, entry.readyAt = img, time.Now() })
	}()
	return entry
}

func qrImage(text string) image.Image {
	q, err := qrcode.New(text, qrcode.Medium)
	if err != nil {
		return nil
	}
	q.DisableBorder = true
	bm := q.Bitmap()
	n := len(bm)
	if n == 0 {
		return nil
	}
	scale := (qrPixels + n - 1) / n
	rgba := image.NewRGBA(image.Rect(0, 0, n*scale, n*scale))
	dark, light := color.RGBA{0x0B, 0x0C, 0x14, 0xFF}, color.RGBA{0xFF, 0xFF, 0xFF, 0xFF}
	for y, row := range bm {
		for x, on := range row {
			c := light
			if on {
				c = dark
			}
			for py := y * scale; py < (y+1)*scale; py++ {
				for px := x * scale; px < (x+1)*scale; px++ {
					rgba.SetRGBA(px, py, c)
				}
			}
		}
	}
	return rgba
}
