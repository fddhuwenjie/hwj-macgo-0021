package tests

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSelfCheckDataDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), `nested`, `data`)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf(`mkdir all: %v`, err)
	}
	probe := filepath.Join(dir, `.selfcheck`)
	if err := os.WriteFile(probe, []byte(`ok`), 0o600); err != nil {
		t.Fatalf(`write probe: %v`, err)
	}
	if _, err := os.Stat(probe); err != nil {
		t.Fatalf(`stat probe: %v`, err)
	}
	if err := os.Remove(probe); err != nil {
		t.Fatalf(`remove probe: %v`, err)
	}
}
