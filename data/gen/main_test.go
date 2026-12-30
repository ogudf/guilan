package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestCamel(t *testing.T) {
	for in, want := range map[string]string{
		"oak_stairs":            "OakStairs",
		"entity.zombie.ambient": "EntityZombieAmbient",
		"0":                     "0",
		"__a-b":                 "AB",
		"":                      "",
	} {
		if got := camel(in); got != want {
			t.Errorf("camel(%q) = %q, want %q", in, got, want)
		}
	}
}

// Running the generator reproduces the committed files.
func TestGenerate(t *testing.T) {
	committed, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	main()
	files, _ := filepath.Glob("*.go")
	if len(files) != 9 {
		t.Fatal("generated", files)
	}
	for _, f := range files {
		got, _ := os.ReadFile(f)
		want, _ := os.ReadFile(filepath.Join(committed, f))
		if !bytes.Equal(got, want) {
			t.Errorf("%s out of date; run go generate ./data", f)
		}
	}
}
