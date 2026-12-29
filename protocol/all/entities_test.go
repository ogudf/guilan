package all_test

import (
	"testing"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
)

// Every mob and every 1.17 entity type must show up in every version, maybe as
// a stand-in.
func TestEveryEntityEveryVersion(t *testing.T) {
	// Not spawned with a generic packet, invisible, or absent without stand-in.
	skip := map[string]bool{"player": true, "painting": true, "experience_orb": true, "marker": true,
		"block_display": true, "item_display": true, "text_display": true, "interaction": true,
		"ominous_item_spawner": true,
		"cushion":              true} // 26.3, hidden before it
	missing := map[string][]int32{}
	for n := int32(107); n <= 779; n++ {
		codec, ok := protocol.NewCodec(n)
		if !ok {
			continue
		}
		for _, name := range mcdata.EntityNames() {
			if skip[name] {
				continue
			}
			id := mcdata.EntityID(name)
			var pk protocol.Packet = &protocol.SpawnEntity{EntityID: 9, Type: id}
			if _, living := mcdata.EntityHealth(id); living {
				pk = &protocol.SpawnLiving{EntityID: 9, Type: id}
			}
			out, err := codec.Encode(protocol.StatePlay, pk)
			if err != nil {
				t.Fatal(n, name, err)
			}
			if len(out) == 0 {
				missing[name] = append(missing[name], n)
			}
			_, err = codec.Encode(protocol.StatePlay, &protocol.SetPassengers{EntityID: 9, Passengers: []int32{10}})
			if err != nil {
				t.Fatal(n, err)
			}
		}
	}
	for name, v := range missing {
		t.Errorf("%s not spawned by %v", name, v)
	}
}

// The newer types must reach each version with an ID of its own.
func TestNewerEntityIDs(t *testing.T) {
	wire := func(n int32, name string) int32 {
		codec, _ := protocol.NewCodec(n)
		out, err := codec.Encode(protocol.StatePlay, &protocol.SpawnLiving{EntityID: 9, Type: mcdata.EntityID(name)})
		if err != nil || len(out) == 0 {
			t.Fatal(n, name, err)
		}
		r := protocol.Reader{B: out[0]}
		r.VarInt() // packet
		r.VarInt() // entity
		r.UUID()
		return r.VarInt()
	}
	for _, n := range []int32{759, 760, 761, 762, 763, 764, 765, 766, 767, 775} {
		seen := map[int32]string{}
		for _, name := range []string{"allay", "frog", "tadpole", "warden", "zombie", "pig", "villager", "wolf"} {
			id := wire(n, name)
			if other := seen[id]; other != "" {
				t.Fatal(n, name, "and", other, "share", id)
			}
			seen[id] = name
		}
		if wire(n, "allay") != 0 && n < 775 {
			t.Error(n, "allay", wire(n, "allay"))
		}
	}
}

// The other packets the server sends for entities encode in every version.
func TestEntityPacketsEveryVersion(t *testing.T) {
	name := protocol.T("nome")
	meta := protocol.Metadata{Flags: protocol.FlagGlowing, Pose: protocol.PoseSleeping, CustomName: &name, Health: 20,
		Item: protocol.Stack(mcdata.ItemID("snowball"), 1)}
	packets := []protocol.Packet{
		&protocol.EntityEquipment{EntityID: 9, Items: []protocol.EquipmentItem{{Item: protocol.Stack(mcdata.ItemID("stone"), 1)}}},
		&protocol.SetPassengers{EntityID: 9, Passengers: []int32{10}}, &protocol.SetPassengers{EntityID: 9},
		&protocol.EntityStatus{EntityID: 9, Status: protocol.StatusDeath}, &protocol.EntityHurt{EntityID: 9, SourceID: 10},
		&protocol.EntityTeleport{EntityID: 9}, &protocol.EntityVelocity{EntityID: 9}, &protocol.EntityHeadLook{EntityID: 9},
		&protocol.EntityMove{EntityID: 9, HasPos: true, HasRot: true}, &protocol.DestroyEntities{IDs: []int32{9}},
	}
	for kind := protocol.KindOther; kind <= protocol.KindTNT; kind++ {
		packets = append(packets, &protocol.EntityMetadata{EntityID: 9, Kind: kind, Meta: meta})
	}
	for n := int32(107); n <= 779; n++ {
		codec, ok := protocol.NewCodec(n)
		if !ok {
			continue
		}
		for _, pk := range packets {
			if out, err := codec.Encode(protocol.StatePlay, pk); err != nil || len(out) == 0 {
				t.Fatalf("%d: %T: %d %v", n, pk, len(out), err)
			}
		}
	}
}
