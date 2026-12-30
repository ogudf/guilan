package mcdata

import (
	"slices"
	"testing"
)

func TestEntities(t *testing.T) {
	warden, ok := LookupEntity("minecraft:warden")
	if !ok || warden <= EntityIceBall || !slices.Contains(EntityNames(), "warden") {
		t.Fatal("newer types not registered", warden)
	}
	if h, ok := EntityHealth(warden); !ok || h != 500 {
		t.Error(h, ok)
	}
	if h, ok := EntityHealth(EntityID("zombie")); !ok || h != 20 {
		t.Error(h, ok)
	}
	if _, ok := EntityHealth(EntityID("arrow")); ok {
		t.Error("an arrow has no health")
	}
	if to, ok := EntityFallback(warden); !ok || EntityName(to) != "iron_golem" {
		t.Error("fallback", to, ok)
	}
	if _, ok := EntityFallback(EntityID("zombie")); ok {
		t.Error("zombie needs no stand-in")
	}
}

// Every chain of stand-ins ends in a known type.
func TestFallbacksExist(t *testing.T) {
	for from, to := range oldFallback {
		if _, ok := LookupEntity(to); !ok {
			t.Errorf("%s falls back to the unknown %q", from, to)
		}
	}
}

func TestResolveEntity(t *testing.T) {
	// A version that only has boats: an acacia chest boat goes through chest_boat.
	only := func(id int32) (int32, bool) { return 7, id == EntityID("boat") }
	if w, ok := ResolveEntity(EntityID("acacia_chest_boat"), only); !ok || w != 7 {
		t.Fatal(w, ok)
	}
	if _, ok := ResolveEntity(EntityID("zombie"), only); ok {
		t.Fatal("resolved without a stand-in")
	}
}
