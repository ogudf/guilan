package edit

import (
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"

	"github.com/ogudf/guilan/mcdata"
)

func TestBox(t *testing.T) {
	b := newBox(pos{X: 2, Y: 300, Z: 5}, pos{X: 1, Y: -3, Z: 7})
	if x, y, z := b.size(); x != 2 || y != 304 || z != 3 || b.volume() != 2*304*3 {
		t.Fatal(x, y, z)
	}
	if c := b.clampY(); c.min.Y != 0 || c.max.Y != 255 {
		t.Fatal(c)
	}
	seen := map[pos]bool{}
	for i := range b.volume() {
		if at := b.at(i); b.contains(at) {
			seen[at] = true
		}
	}
	if len(seen) != int(b.volume()) || b.contains(pos{X: 3}) {
		t.Fatal("at does not cover the box", len(seen))
	}
}

func TestClipFile(t *testing.T) {
	stone := mcdata.State("stone")
	get := func(at pos) uint16 {
		if at.X == 0 {
			return stone
		}
		return 0
	}
	c := copyClip(get, box{pos{}, pos{X: 2, Y: 1, Z: 1}}, pos{X: 1})
	if c.value(0, 0, 0) != stone || c.value(1, 0, 0) != 0 || c.region(pos{X: 10}).min.X != 9 {
		t.Fatalf("%+v", c)
	}
	path := filepath.Join(t.TempDir(), "sub", "a.esq")
	if err := c.save(path); err != nil {
		t.Fatal(err)
	}
	got, err := loadClip(path)
	if err != nil || got.offset != c.offset || got.sx != 3 {
		t.Fatal(got, err)
	}
	for i := range c.states {
		if got.states[i] != c.states[i] {
			t.Fatal("block", i)
		}
	}
	if _, err := loadClip(path + ".none"); !isMissing(err) {
		t.Fatal(err)
	}
	for name, body := range map[string]string{
		"not gzip":     "",
		"not json":     "x",
		"empty size":   `{"size":[0,1,1]}`,
		"too tall":     `{"size":[1,2000,1]}`,
		"far offset":   `{"size":[1,1,1],"offset":[2000000,0,0]}`,
		"unknown":      `{"size":[1,1,1],"palette":["nope"],"runs":[[1,0]]}`,
		"short":        `{"size":[2,1,1],"palette":["stone"],"runs":[[1,0]]}`,
		"long":         `{"size":[1,1,1],"palette":["stone"],"runs":[[2,0]]}`,
		"palette over": `{"size":[1,1,1],"palette":["stone"],"runs":[[1,5]]}`,
	} {
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		if name == "not gzip" {
			f.WriteString("plain")
		} else {
			z := gzip.NewWriter(f)
			z.Write([]byte(body))
			z.Close()
		}
		f.Close()
		if _, err := loadClip(path); err == nil {
			t.Error("accepted", name)
		}
	}
}
