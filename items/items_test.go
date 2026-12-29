package items

import (
	"flag"
	"math"
	"os"
	"testing"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/world"
)

var update = flag.Bool("update", false, "rewrite guides/COBERTURA.md")

func TestReport(t *testing.T) {
	const path = "../guides/COBERTURA.md"
	if *update {
		if err := os.WriteFile(path, []byte(Report()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, _ := os.ReadFile(path)
	if string(got) != Report() {
		t.Fatal("guides/COBERTURA.md is stale: go test ./items -run Report -update")
	}
}

func stack(n string, count int) protocol.ItemStack { return protocol.Stack(mcdata.ItemID(n), count) }

func ench(it protocol.ItemStack, n string, l int) protocol.ItemStack {
	it.Enchants = append(it.Enchants, protocol.Enchant{ID: n, Level: int16(l)})
	return it
}

func near(t *testing.T, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-6 {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestCatalog(t *testing.T) {
	for _, n := range []string{"chest", "barrel", "shulker_box", "furnace", "crafting_table", "hopper", "redstone", "lever",
		"oak_door", "oak_boat", "minecart", "tnt_minecart", "zombie_spawn_egg", "command_block", "barrier", "debug_stick", "bedrock"} {
		if _, ok := Sanitize(stack(n, 1)); ok {
			t.Fatal("allowed", n)
		}
	}
	// A sample of items games commonly hand out.
	for _, n := range []string{"iron_sword", "bow", "arrow", "white_wool", "red_wool", "shears", "tnt", "golden_apple", "fishing_rod",
		"snowball", "crossbow", "cobweb", "oak_planks", "mace", "wind_charge", "goat_horn", "echo_shard", "bone", "copper_sword",
		"iron_spear", "shield", "leather_helmet", "chainmail_boots", "ender_pearl", "blaze_rod", "feather", "nether_star",
		"lightning_rod", "ice_ball", "icicle", "flint_and_steel"} {
		if _, ok := ByName(n); !ok {
			t.Fatal("missing", n)
		}
	}
	seen := map[int32]bool{}
	for _, i := range Editor() {
		if seen[i.ID] {
			t.Fatal("duplicate", i.Name)
		}
		seen[i.ID] = true
		it := stack(i.Name, 1)
		ClassOf(it)
		UseOf(it)
		if _, ok := BlockOf(it); i.Kind == Block && !ok {
			t.Fatal("no block", i.Name)
		}
	}
	for n := range potions {
		for _, e := range potionEffects(n) {
			mcdata.EffectID(e.Name)
		}
	}
}

func TestCombat(t *testing.T) {
	sword := ench(stack("diamond_sword", 1), "sharpness", 5)
	r := Melee(MeleeInput{Weapon: sword, Charge: 1, FallDistance: 1})
	near(t, r.Damage, 7*1.5+3)
	if !r.Critical || r.Sweep != 0 {
		t.Fatal(r)
	}
	if !Melee(MeleeInput{Weapon: stack("iron_axe", 1), Charge: 1}).BreakShield {
		t.Fatal("axe")
	}
	var armor []protocol.ItemStack
	for _, p := range []string{"helmet", "chestplate", "leggings", "boots"} {
		armor = append(armor, ench(stack("diamond_"+p, 1), "protection", 4))
	}
	// 20 points, toughness 8, EPF 16.
	near(t, Defend(armor, 10, DamageMelee, 0, 0), 10*(1-(20-10.0/4)/25)*(1-16.0/25))
	near(t, Defend(nil, 10, DamageFall, 1, 0), 8)
}

func TestSanitize(t *testing.T) {
	it := ench(ench(ench(stack("diamond_sword", 64), "sharpness", 100), "smite", 3), "power", 2)
	it.Extra = protocol.Compound{"AttributeModifiers": "x"}
	it.Tag = "x"
	out, ok := Sanitize(it)
	if !ok || out.Count != 1 || len(out.Enchants) != 1 || out.Enchants[0].Level != 5 || out.Extra != nil || out.Tag != "" {
		t.Fatalf("%+v", out)
	}
	p := stack("splash_potion", 1)
	p.Extra = protocol.Compound{PotionKey: "minecraft:strong_harming", "CustomPotionEffects": 1}
	out, _ = Sanitize(p)
	if len(out.Extra) != 1 || PotionEffects(out)[0].Level != 2 || !ClassOf(out).Has(ClassRanged|ClassControl) {
		t.Fatal(out.Extra)
	}
	if LoadoutVersion([]protocol.ItemStack{stack("mace", 1), stack("goat_horn", 1)}) != 767 {
		t.Fatal("version")
	}
}

func TestShots(t *testing.T) {
	s, ok := ArrowShot(ench(stack("bow", 1), "power", 5), stack("arrow", 1), 20)
	if !ok || s.HitDamage(s.Speed) != 15 {
		t.Fatal(s)
	}
	if UseOf(stack("golden_apple", 1)).Action != UseEat || UseOf(stack("cobblestone", 1)).Action != UsePlace {
		t.Fatal("use")
	}
	for left, want := range map[int]string{60: "3.0s", 2: "0.1s", 1: "0.1s"} {
		if got := FuseLabel(left).Text; got != want {
			t.Fatal(left, got)
		}
	}
}

func TestBlocks(t *testing.T) {
	if a, b := BreakTicks(mcdata.State("cobblestone"), protocol.ItemStack{}), BreakTicks(mcdata.State("cobblestone"), stack("iron_pickaxe", 1)); a != 200 || b != 10 {
		t.Fatal(a, b)
	}
	w := world.New()
	floor := protocol.BlockPos{Y: 10}
	w.SetBlock(floor, mcdata.State("cobblestone"))
	sets, ok := PlaceBlock(w, stack("red_bed", 1), PlaceContext{Against: floor, Face: 1})
	if !ok || len(sets) != 2 || mcdata.Property(sets[1].State, "part") != "head" {
		t.Fatal(sets)
	}
	a := mcdata.State("respawn_anchor")
	if _, _, boom := Activate(a, protocol.ItemStack{}); boom {
		t.Fatal("empty anchor")
	}
	charged, used, _ := Activate(a, stack("glowstone", 1))
	if _, _, boom := Activate(charged, protocol.ItemStack{}); !used || !boom {
		t.Fatal("anchor")
	}
	fire, boom, ok := Ignite(w, floor, 1)
	if !ok || boom || mcdata.BlockName(fire.State) != "fire" {
		t.Fatal("fire", fire)
	}
	w.SetBlock(floor, mcdata.State("tnt"))
	if _, boom, _ := Ignite(w, floor, 1); !boom {
		t.Fatal("tnt")
	}
}

func TestBlast(t *testing.T) {
	w := world.New()
	planks, obsidian := protocol.BlockPos{X: 1}, protocol.BlockPos{X: -1}
	w.SetBlock(planks, mcdata.State("oak_planks"))
	w.SetBlock(obsidian, mcdata.State("obsidian"))
	half := func() float64 { return .5 }
	at := protocol.Vec3{X: .5, Y: .5, Z: .5}
	got := Blast(w, at, PowerTNT, half, func(protocol.BlockPos) bool { return true })
	if len(got) != 1 || got[0] != planks {
		t.Fatal(got)
	}
	if n := Blast(w, at, PowerTNT, half, func(protocol.BlockPos) bool { return false }); n != nil {
		t.Fatal("map block destroyed")
	}
}

func TestFluids(t *testing.T) {
	w := world.New()
	for x := range int32(21) {
		for z := range int32(21) {
			w.SetBlock(protocol.BlockPos{X: x - 10, Z: z - 10}, mcdata.State("cobblestone"))
		}
	}
	bound := int32(100)
	f := &Fluids{World: w, Allow: func(p protocol.BlockPos) bool { return p.Y > 0 && p.X <= bound }}
	src := protocol.BlockPos{Y: 1}
	count := func() (n int) {
		for x := range int32(21) {
			for z := range int32(21) {
				if mcdata.BlockName(w.Block(protocol.BlockPos{X: x - 10, Y: 1, Z: z - 10})) == "water" {
					n++
				}
			}
		}
		return
	}
	run := func() {
		for range 300 {
			f.Tick()
		}
	}
	if !f.Pour(src, "water") {
		t.Fatal("pour")
	}
	run()
	if n := count(); n != 113 { // diamond of radius 7
		t.Fatal("spread", n)
	}
	if _, ok := f.Fill(src); !ok {
		t.Fatal("fill")
	}
	run()
	if n := count(); n != 0 {
		t.Fatal("drain", n)
	}
	bound = 0
	f.Pour(src, "water")
	run()
	if mcdata.BlockName(w.Block(protocol.BlockPos{X: 1, Y: 1})) != "air" {
		t.Fatal("left the allowed area")
	}
}
