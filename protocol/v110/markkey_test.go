package v110

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadMarkKey(t *testing.T) {
	old := markKey
	defer func() { markKey = old }()
	path := filepath.Join(t.TempDir(), "item.key")
	if err := LoadMarkKey(path); err != nil {
		t.Fatal(err)
	}
	before := sign("x", 1)
	markKey = make([]byte, markKeySize) // another process
	if err := LoadMarkKey(path); err != nil {
		t.Fatal(err)
	}
	if sign("x", 1) != before {
		t.Fatal("the mark changed with a restart")
	}
	if err := os.WriteFile(path, []byte("short"), 0o600); err != nil {
		t.Fatal(err)
	}
	if LoadMarkKey(path) == nil {
		t.Fatal("accepted a short key")
	}
}
