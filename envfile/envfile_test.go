package envfile

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	data := "# NOPE=1\nNAME = \"a b\" \nPORT='25'\nON=true\nLIST= x, ,y,\nBAD line\nQ=\"\n"
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GAME_PORT", "30")
	e, err := Load(path, "GAME_", map[string]string{"DEF": "d", "NAME": "old"})
	if err != nil {
		t.Fatal(err)
	}
	if e.String("NAME") != "a b" || e.String("DEF") != "d" || e.String("Q") != `"` || e.String("# NOPE") != "" {
		t.Error("strings", e.file)
	}
	if e.Int("PORT") != 30 || e.Int("NAME") != 0 {
		t.Error("int", e.Int("PORT"))
	}
	if !e.Bool("ON") || e.Bool("NAME") {
		t.Error("bool")
	}
	if l := e.List("LIST"); !slices.Equal(l, []string{"x", "y"}) {
		t.Error("list", l)
	}
	if l := e.List("MISSING"); l != nil {
		t.Error("empty list", l)
	}
}

func TestLoadMissingAndUnreadable(t *testing.T) {
	dir := t.TempDir()
	e, err := Load(filepath.Join(dir, "no"), "", map[string]string{"A": "1"})
	if err != nil || e.Int("A") != 1 {
		t.Fatal(e, err)
	}
	if _, err := Load(dir, "", nil); err == nil {
		t.Error("read a directory")
	}
}
