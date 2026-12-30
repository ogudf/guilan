package server

import (
	"testing"
)

func TestHealthHiddenFromOthers(t *testing.T) {
	viewer := &Player{Entity: &Entity{}}
	e := &Entity{maxHealth: 30}
	e.meta.Health, e.meta.Absorption = 3, 4
	if m := viewer.metadataOf(e).Meta; m.Health != 30 || m.Absorption != 0 {
		t.Errorf("seen health %v absorption %v, want 30 and 0", m.Health, m.Absorption)
	}
	if m := (&Player{Entity: e}).metadataOf(e).Meta; m.Health != 3 || m.Absorption != 4 {
		t.Errorf("own health %v absorption %v, want 3 and 4", m.Health, m.Absorption)
	}
	e.meta.Health = 0
	if m := viewer.metadataOf(e).Meta; m.Health != 0 {
		t.Errorf("dead entity seen with health %v", m.Health)
	}
}
