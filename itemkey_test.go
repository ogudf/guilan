package guilan_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/ogudf/guilan"
)

func TestLoadItemKey(t *testing.T) {
	path := filepath.Join(t.TempDir(), "items.key")
	if err := guilan.LoadItemKey(path); err != nil {
		t.Fatal(err)
	}
	first, err := os.ReadFile(path)
	if err != nil || len(first) == 0 {
		t.Fatal("not created", err)
	}
	if err := guilan.LoadItemKey(path); err != nil {
		t.Fatal(err)
	}
	if again, _ := os.ReadFile(path); !bytes.Equal(first, again) {
		t.Fatal("key replaced")
	}
	if guilan.LoadItemKey(filepath.Join(path, "under-a-file")) == nil {
		t.Fatal("impossible path accepted")
	}
}
