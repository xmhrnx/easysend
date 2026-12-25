// Package memtrim returns memory to the system once the app goes quiet.
//
// Go collects garbage when the heap has grown enough since the last
// collection. An idle app hardly allocates, so what startup, a transfer or a
// look through the screens left behind would stay with the process for as
// long as it sits in the tray.
package memtrim

import (
	"runtime/debug"
	"runtime/metrics"
	"time"
)

const (
	// interval is how often allocation is looked at.
	interval = 15 * time.Second
	// quietBytes is the most an idle app allocates in an interval.
	quietBytes = 2 << 20
	// worthBytes is how much must have been allocated since the last
	// release for another to be worth a collection.
	worthBytes = 16 << 20
)

// Run releases memory whenever the app goes quiet, until stop is closed.
func Run(stop <-chan struct{}) {
	t := time.NewTicker(interval)
	defer t.Stop()
	sample := []metrics.Sample{{Name: "/gc/heap/allocs:bytes"}}
	var tr trimmer
	for {
		select {
		case <-stop:
			return
		case <-t.C:
		}
		metrics.Read(sample)
		if tr.due(sample[0].Value.Uint64()) {
			debug.FreeOSMemory()
		}
	}
}

// trimmer decides when to release memory, from the total bytes allocated.
type trimmer struct {
	last     uint64 // the total at the previous look
	released uint64 // the total at the last release
}

// due reports whether to release memory now, total being the bytes
// allocated since the app started: the last interval was quiet, and enough
// was allocated since the last release.
func (t *trimmer) due(total uint64) bool {
	quiet := total-t.last < quietBytes
	t.last = total
	if !quiet || total-t.released < worthBytes {
		return false
	}
	t.released = total
	return true
}
