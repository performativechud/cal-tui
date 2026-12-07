package store

import "testing"

// TestLockExcludesSecondInstance checks a second process-level lock fails until
// the first is released.
func TestLockExcludesSecondInstance(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	unlock, err := Lock()
	if err != nil {
		t.Fatalf("first Lock: %v", err)
	}
	if _, err := Lock(); err == nil {
		t.Fatal("second Lock succeeded, want it refused")
	}
	unlock()
	unlock2, err := Lock()
	if err != nil {
		t.Fatalf("Lock after release: %v", err)
	}
	unlock2()
}
