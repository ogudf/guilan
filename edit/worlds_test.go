package edit

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/ogudf/guilan/server"
)

func TestFiles(t *testing.T) {
	dir := t.TempDir()
	os.Mkdir(filepath.Join(dir, "mundo"), 0o755)
	os.Mkdir(filepath.Join(dir, "Invalido"), 0o755)
	os.WriteFile(filepath.Join(dir, "casa.esq"), nil, 0o644)
	if got := files(dir, ""); !slices.Equal(got, []string{"mundo"}) {
		t.Fatal(got)
	}
	if got := files(dir, ".esq"); !slices.Equal(got, []string{"casa"}) {
		t.Fatal(got)
	}
}

func TestWorldLifecycle(t *testing.T) {
	f := newStudio(t)
	f.build()
	f.do(func(*server.World) {
		for _, bad := range []string{"Nome", spawnName} {
			f.m.create(f.p, bad, true)
		}
		f.m.create(f.p, "arena", true)
	})
	f.until("in the new world", func(w *server.World) bool { return f.m.shortName(w) == "arena" })
	f.do(func(w *server.World) {
		f.m.save(f.p)
		f.m.unload(f.p, "arena") // refused with a player inside
		f.m.visit(f.p, spawnName)
	})
	f.until("saved", func(*server.World) bool {
		f.m.mu.Lock()
		defer f.m.mu.Unlock()
		return !f.m.saving["arena"] && slices.Contains(files(filepath.Join(f.m.opt.Dir, "mundos"), ""), "arena")
	})
	f.until("at spawn", func(w *server.World) bool { return f.m.shortName(w) == spawnName })
	f.do(func(*server.World) { f.m.unload(f.p, "arena") })
	f.until("unloaded", func(*server.World) bool { return f.m.find("arena") == nil })
	f.do(func(*server.World) { f.m.visit(f.p, "arena") })
	f.until("loaded again", func(w *server.World) bool { return f.m.shortName(w) == "arena" })
}
