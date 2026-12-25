package memtrim

import "testing"

func TestDue(t *testing.T) {
	t.Parallel()
	const mb = 1 << 20
	var tr trimmer
	for i, step := range []struct {
		total uint64
		want  bool
		why   string
	}{
		{100 * mb, false, "busy starting up"},
		{101 * mb, true, "quiet after startup"},
		{102 * mb, false, "nothing new to release"},
		{150 * mb, false, "busy with a transfer"},
		{200 * mb, false, "still busy"},
		{200 * mb, true, "quiet after the transfer"},
		{200 * mb, false, "already released"},
	} {
		if got := tr.due(step.total); got != step.want {
			t.Errorf("step %d (%s): due = %v, want %v", i, step.why, got, step.want)
		}
	}

	// Slow, steady allocation is released now and then, not every time.
	releases := 0
	for total := uint64(200 * mb); total < 264*mb; total += mb {
		if tr.due(total) {
			releases++
		}
	}
	if releases != 3 {
		t.Errorf("released %d times over 63 MB of slow allocation, want 3", releases)
	}
}
