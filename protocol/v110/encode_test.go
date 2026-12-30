package v110

import (
	"testing"

	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110/v110test"
)

var releases = map[int32]string{107: "1.9", 108: "1.9.2", 109: "1.9.2", 110: "1.9.4"}

// Every clientbound packet must parse with the schema of each version.
func TestSchema(t *testing.T) { v110test.Schema(t, releases) }

// A descendant changes its own copy of the dialect only.
func TestDescendant(t *testing.T) {
	d := New()
	Drop[p.CollectItem](d, p.StatePlay)
	d.Meta.Insert(5)
	d.Meta.NoGravity = 5
	if d.Meta.HandState != 6 || d.Meta.Mob != 11 || d.Meta.Silent != 4 {
		t.Errorf("%+v", d.Meta)
	}
	out, err := codec(110).Encode(p.StatePlay, &p.CollectItem{})
	if err != nil || len(out) != 1 || New().Meta.NoGravity != -1 {
		t.Error("the parent changed", err)
	}
}
