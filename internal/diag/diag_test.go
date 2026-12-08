package diag

import (
	"strings"
	"testing"
)

//nolint:paralleltest // checks the package-level log, which anything logging alongside would change
func TestKeepsLatest(t *testing.T) {
	for i := range keep + 10 {
		Logf("line %d", i)
	}
	got := strings.Split(Lines(), "\n")
	if len(got) != keep || !strings.HasSuffix(got[len(got)-1], "line 409") || !strings.HasSuffix(got[0], "line 10") {
		t.Fatalf("%d lines, first %q, last %q", len(got), got[0], got[len(got)-1])
	}
}
