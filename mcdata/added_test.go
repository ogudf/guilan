package mcdata

import "testing"

func TestAdded(t *testing.T) {
	if len(added.Items) == 0 {
		t.Fatal("no added items")
	}
	for _, it := range added.Items {
		id, ok := LookupItem(it.Name)
		if !ok || added.IDs[it.Since][it.Name] == 0 || it.Max <= 0 || MaxStack(id) != it.Max {
			t.Errorf("%+v: registered %v", it, ok)
		}
		if lookalike(it.Name) == "" {
			t.Errorf("%s: older versions see nothing", it.Name)
		} else if _, ok := LookupItem(lookalike(it.Name)); !ok {
			t.Errorf("%s: unknown stand-in %s", it.Name, lookalike(it.Name))
		}
	}
}

func TestRenamed(t *testing.T) {
	for old, now := range map[string]string{"grass": "short_grass", "minecraft:chain": "iron_chain",
		"scute": "turtle_scute", "zombie_pigman_spawn_egg": "zombified_piglin_spawn_egg",
		"pottery_shard_archer": "archer_pottery_sherd"} {
		id, ok := LookupItem(old)
		if !ok || ItemName(id) != now {
			t.Errorf("%s: %q, want %s", old, ItemName(id), now)
		}
	}
	if Former(764, "short_grass") != "grass" || Former(765, "grass") != "short_grass" {
		t.Error("Former")
	}
}
