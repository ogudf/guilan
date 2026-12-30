package containers

import (
	"testing"
)

func TestLabel(t *testing.T) {
	it := item("netherite_sword", 1)
	if l := label(107, it); l.Name == nil || l.Name.Plain() != "Espada de Netherita" {
		t.Fatal("old client", l.Name)
	}
	if label(754, it).Name != nil || label(107, item("diamond_sword", 1)).Name != nil {
		t.Fatal("labelled what the client has")
	}
}
