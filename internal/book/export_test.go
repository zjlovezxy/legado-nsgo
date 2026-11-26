package book

import (
	"path/filepath"
	"testing"

	"legado-nsgo/internal/store"
)

// OpenTestStore opens a throwaway SQLite database inside the test's temp dir.
func OpenTestStore(t *testing.T) (*store.Store, error) {
	t.Helper()
	dir := t.TempDir()
	return store.Open(filepath.Join(dir, "test.db"))
}
