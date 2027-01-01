// Package v110test checks the packets of the chain of codecs against the
// minecraft-data schema of each version, independently of the encoders: a small
// ProtoDef interpreter reads testdata/RELEASE.json of the calling package.
package v110test

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
)

type schema struct {
	types    map[string]any
	ids      map[int32]string
	switches map[string]any
}

// readFile reads a file, or what is at path.gz.
func readFile(path string) ([]byte, error) {
	b, err := os.ReadFile(path)
	if !errors.Is(err, fs.ErrNotExist) {
		return b, err
	}
	f, err := os.Open(path + ".gz")
	if err != nil {
		return nil, err
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		return nil, err
	}
	return io.ReadAll(z)
}

func loadSchema(t *testing.T, release string) *schema {
	b, err := readFile("testdata/" + release + ".json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Types map[string]any
		Play  struct {
			ToClient struct{ Types map[string]any }
		}
	}
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	s := &schema{types: f.Types, ids: map[int32]string{}}
	for k, v := range f.Play.ToClient.Types {
		s.types[k] = v
	}
	s.fallingDust()
	fields := s.types["packet"].([]any)[1].([]any)
	mapper := fields[0].(map[string]any)["type"].([]any)[1].(map[string]any)["mappings"].(map[string]any)
	s.switches = fields[1].(map[string]any)["type"].([]any)[1].(map[string]any)["fields"].(map[string]any)
	for k, v := range mapper {
		id, _ := strconv.ParseInt(k, 0, 32)
		s.ids[int32(id)] = v.(string)
	}
	return s
}

// fallingDust adds what minecraft-data omits before 1.13: falling dust (46),
// whose factory in the client reads a block state like that of block (37).
func (s *schema) fallingDust() {
	def, _ := s.types["packet_world_particles"].([]any)
	if len(def) != 2 {
		return
	}
	for _, f := range def[1].([]any) {
		field := f.(map[string]any)
		if l, ok := field["type"].([]any); ok && field["name"] == "data" && l[0] == "switch" {
			fields := l[1].(map[string]any)["fields"].(map[string]any)
			if block, ok := fields["37"]; ok {
				fields["46"] = block
			}
		}
	}
}

type scope struct {
	vals   map[string]any
	parent *scope
}

// find resolves a compareTo path: "../" goes up, "a/b" enters a bitfield.
func (s *scope) find(path string) any {
	for strings.HasPrefix(path, "../") {
		s, path = s.parent, path[3:]
	}
	head, rest, nested := strings.Cut(path, "/")
	for ; s != nil; s = s.parent {
		if v, ok := s.vals[head]; ok {
			if nested {
				return v.(map[string]any)[rest]
			}
			return v
		}
	}
	return nil
}

func (s *schema) read(r *p.Reader, typ any, sc *scope, arg any) any {
	if r.Err != nil {
		return nil
	}
	name, ok := typ.(string)
	if ok {
		switch name {
		case "void":
			return nil
		case "varint":
			return int64(r.VarInt())
		case "varlong":
			return r.VarLong()
		case "bool":
			return r.Bool()
		case "i8":
			return int64(r.I8())
		case "u8":
			return int64(r.Byte())
		case "i16":
			return int64(r.I16())
		case "u16":
			return int64(r.U16())
		case "i32":
			return int64(r.I32())
		case "u32":
			return int64(uint32(r.I32()))
		case "i64":
			return r.I64()
		case "f32":
			return r.F32()
		case "f64":
			return r.F64()
		case "UUID":
			return r.UUID()
		case "lpVec3": // one zero byte, or two bytes, an int and the rest of the scale
			if first := r.Byte(); first != 0 {
				r.Byte()
				r.I32()
				if first&4 != 0 {
					r.VarInt()
				}
			}
			return nil
		case "restBuffer":
			return r.Rest()
		case "nbt":
			return r.NBT()
		case "anonymousNbt", "anonOptionalNbt":
			return anonymousNBT(r)
		case "optionalNbt":
			return r.NBT()
		case "compressedNbt": // a short length, -1 for none, and gzip (1.7)
			return compressedNBT(r)
		}
		def, ok := s.types[name]
		if !ok || def == "native" {
			panic("unknown type " + name)
		}
		return s.read(r, def, sc, arg)
	}
	l := typ.([]any)
	kind, opt := l[0].(string), l[1]
	m, _ := opt.(map[string]any)
	count := func() int {
		if f, ok := m["count"].(float64); ok {
			return int(f)
		}
		if field, ok := m["count"].(string); ok {
			return int(sc.find(field).(int64))
		}
		return int(s.read(r, m["countType"], sc, nil).(int64))
	}
	switch kind {
	case "pstring":
		return string(r.Bytes(count()))
	case "buffer":
		return r.Bytes(count())
	case "option":
		if r.Bool() {
			return s.read(r, opt, sc, arg)
		}
		return nil
	case "count": // the length of an array that comes later
		return s.read(r, m["type"], sc, nil)
	case "mapper":
		v := s.read(r, m["type"], sc, nil).(int64)
		return m["mappings"].(map[string]any)[strconv.FormatInt(v, 10)]
	case "bitflags":
		v := s.read(r, m["type"], sc, nil).(int64)
		flags := map[string]any{}
		for i, f := range m["flags"].([]any) {
			flags[f.(string)] = v&(1<<i) != 0
		}
		return flags
	case "registryEntryHolder": // a registry ID plus one, or 0 and the entry
		if id := r.VarInt(); id != 0 {
			return int64(id - 1)
		}
		return s.read(r, m["otherwise"].(map[string]any)["type"], sc, arg)
	case "array":
		n := count()
		var out []any
		for i := 0; i < n && r.Err == nil; i++ {
			out = append(out, s.read(r, m["type"], sc, arg))
		}
		return out
	case "container":
		c := &scope{vals: map[string]any{}, parent: sc}
		for _, f := range opt.([]any) {
			field := f.(map[string]any)
			v := s.read(r, field["type"], c, arg)
			if field["anon"] == true {
				if inner, ok := v.(map[string]any); ok {
					for k, x := range inner {
						c.vals[k] = x
					}
				}
				continue
			}
			c.vals[field["name"].(string)] = v
		}
		return c.vals
	case "switch":
		cmp := m["compareTo"].(string)
		key := arg
		if cmp != "$compareTo" {
			key = sc.find(cmp)
		}
		t, ok := m["fields"].(map[string]any)[fmt.Sprint(key)]
		if !ok {
			if t, ok = m["default"]; !ok {
				t = "void"
			}
		}
		return s.read(r, t, sc, arg)
	case "particleData", "entityMetadataItem": // parametrised named switches
		return s.read(r, s.types[kind], sc, sc.find(m["compareTo"].(string)))
	case "bitfield":
		bits := 0
		for _, f := range opt.([]any) {
			bits += int(f.(map[string]any)["size"].(float64))
		}
		var v uint64
		for _, b := range r.Bytes(bits / 8) {
			v = v<<8 | uint64(b)
		}
		out := map[string]any{}
		for _, f := range opt.([]any) {
			field := f.(map[string]any)
			n := int(field["size"].(float64))
			bits -= n
			out[field["name"].(string)] = int64(v >> bits & (1<<n - 1))
		}
		return out
	case "entityMetadataLoop":
		var out []any
		for r.Err == nil && len(r.B) > 0 && r.B[0] != endMark(m) {
			out = append(out, s.read(r, m["type"], sc, nil))
		}
		r.Byte()
		return out
	case "topBitSetTerminatedArray":
		var out []any
		for r.Err == nil && len(r.B) > 0 {
			more := r.B[0]&0x80 != 0
			r.B = append([]byte{r.B[0] & 0x7f}, r.B[1:]...)
			out = append(out, s.read(r, m["type"], sc, nil))
			if !more {
				break
			}
		}
		return out
	}
	panic("unknown kind " + kind)
}

// endMark ends a metadata list: 127 before 1.9, 255 after.
func endMark(m map[string]any) byte {
	if v, ok := m["endVal"].(float64); ok {
		return byte(v)
	}
	return 0xff
}

func compressedNBT(r *p.Reader) any {
	n := r.I16()
	if n < 0 {
		return nil
	}
	z, err := gzip.NewReader(bytes.NewReader(r.Bytes(int(n))))
	var b []byte
	if err == nil {
		b, err = io.ReadAll(z)
	}
	if err != nil {
		r.Err = err
		return nil
	}
	inner := p.Reader{B: b}
	v := inner.NBT()
	if r.Err = inner.Err; r.Err == nil && len(inner.B) != 0 {
		r.Err = p.ErrBad
	}
	return v
}

// anonymousNBT reads a nameless root tag (1.20.2+): the codecs write
// compounds and strings.
func anonymousNBT(r *p.Reader) any {
	if len(r.B) == 0 {
		r.Byte()
		return nil
	}
	switch t := r.Byte(); t {
	case 0:
	case 8:
		return string(r.Bytes(int(r.U16())))
	case 10:
		named := p.Reader{B: append([]byte{10, 0, 0}, r.B...)}
		v := named.NBT()
		if named.Err == nil {
			r.B = r.B[len(r.B)-len(named.B):]
			return v
		}
		r.Err = named.Err
	default:
		panic(fmt.Sprintf("nameless NBT of type %d", t))
	}
	return nil
}

// parse decodes a clientbound play packet and requires it to be fully used.
func (s *schema) parse(t *testing.T, raw []byte) (string, map[string]any) {
	t.Helper()
	r := &p.Reader{B: raw}
	name, ok := s.ids[r.VarInt()]
	if !ok {
		t.Fatalf("unknown packet id %x", raw[0])
	}
	v := s.read(r, s.switches[name], nil, nil)
	if r.Err != nil || len(r.B) != 0 {
		t.Fatalf("%s: err=%v, %d bytes left", name, r.Err, len(r.B))
	}
	m, _ := v.(map[string]any)
	return name, m
}

func stack(name string) p.ItemStack { return p.Stack(mcdata.ItemID(name), 1) }

// Schema requires one packet of every kind to parse with the schema of each
// release, by protocol number. extra are packets only some releases have.
func Schema(t *testing.T, releases map[int32]string, extra ...p.Packet) {
	t.Helper()
	Older(t, releases, nil, extra...)
}

// Older is Schema for releases that have nothing for the packets of the types
// of lacks: those must encode to nothing.
func Older(t *testing.T, releases map[int32]string, lacks []p.Packet, extra ...p.Packet) {
	t.Helper()
	missing := map[reflect.Type]bool{}
	for _, pk := range lacks {
		missing[reflect.TypeOf(pk)] = true
	}
	text := p.T("oi").WithHover(p.T("x"))
	name := p.C("red", "nome")
	sword := stack("diamond_sword")
	sword.Name, sword.Lore, sword.Damage = &name, []p.Text{name}, 3
	sword.Enchants = []p.Enchant{{ID: "sharpness", Level: 2}}
	loc := p.Location{Vec3: p.Vec3{X: -3.5, Y: 70, Z: 8}, Yaw: 90, Pitch: 10}
	pos := p.BlockPos{X: -3, Y: 70, Z: 8}
	meta := p.Metadata{Flags: 2, CustomName: &name, Health: 20, Item: stack("snowball"), Hooked: 3, Fuse: 10}
	section := &p.ChunkSection{NonAir: 4096}
	for i := range section.Blocks {
		section.Blocks[i] = uint16(i % 600)
	}
	section.Blocks[0] = mcdata.State("purple_bed")

	packets := []p.Packet{
		&p.JoinGame{EntityID: 1, World: "w", MaxPlayers: 20, ViewDistance: 8},
		&p.Respawn{World: "w"},
		&p.Disconnect{Reason: text}, &p.Chat{Message: text, Position: 1},
		&p.PluginMessage{Channel: "minecraft:brand", Data: []byte("\x01a")},
		&p.KeepAlive{ID: 1 << 40}, &p.Ping{ID: 5},
		&p.TabCompleteResponse{Matches: []string{"a", "b"}},
		&p.ChunkData{X: 1, Z: -1, Sections: [16]*p.ChunkSection{section}},
		&p.UnloadChunk{X: 1, Z: -1},
		&p.BlockChange{Pos: pos, State: mcdata.State("stone")},
		&p.BlockChange{Pos: pos, State: mcdata.State("player_head")},
		&p.MultiBlockChange{Changes: []p.BlockChange{{Pos: pos, State: 1}}},
		&p.DigAck{Pos: pos, State: 1},
		&p.BlockBreakAnimation{EntityID: 9, Pos: pos, Stage: 3},
		&p.BlockAction{Pos: pos, A: 1, B: 1, Block: mcdata.BlockID(mcdata.State("chest"))},
		&p.WorldEvent{Event: 2001, Pos: pos, Data: int32(mcdata.State("stone"))},
		&p.SpawnPosition{Pos: pos}, &p.TimeUpdate{Age: 1, Time: -6000},
		&p.Difficulty{Level: 2}, &p.PlayerPosition{Loc: loc, TeleportID: 3},
		&p.GameState{Reason: p.GameChangeMode, Value: 1},
		&p.ActionBar{Message: text}, &p.Title{Text: text}, &p.Subtitle{Text: text},
		&p.TitleTimes{FadeIn: 1, Stay: 2, FadeOut: 3}, &p.ClearTitles{}, &p.ClearTitles{Reset: true},
		&p.DeathMessage{PlayerID: 1, KillerID: 2, Message: text},
		&p.DestroyEntities{IDs: []int32{9, 10}},
		&p.Explosion{Pos: loc.Vec3, Radius: 2, Blocks: [][3]int8{{1, 2, 3}}},
		&p.SpawnPlayer{EntityID: 9, UUID: p.UUID{1}, Loc: loc},
		&p.SpawnEntity{EntityID: 9, Type: mcdata.EntityID("arrow"), Loc: loc, Data: 2},
		&p.SpawnEntity{EntityID: 9, Type: mcdata.EntityID("falling_block"), Loc: loc, Data: int32(mcdata.State("sand"))},
		&p.SpawnEntity{EntityID: 9, Type: mcdata.EntityID("lightning_bolt"), Loc: loc},
		&p.SpawnLiving{EntityID: 9, Type: mcdata.EntityID("zombie"), Loc: loc},
		&p.SetSlot{WindowID: 0, Slot: 36, Item: sword}, &p.SetSlot{WindowID: -1, Slot: -1},
		&p.WindowItems{WindowID: 1, Items: []p.ItemStack{sword, {}, stack("lime_wool")}},
		&p.OpenWindow{WindowID: 1, Type: p.WindowGeneric9x3, Title: text},
		&p.OpenWindow{WindowID: 1, Type: p.WindowMerchant, Title: text},
		&p.TradeList{WindowID: 1, Level: 2, XP: 10, ShowProgress: true, CanRestock: true, Trades: []p.TradeOffer{
			{Buy: stack("emerald"), Sell: sword, MaxUses: 3, XP: 1},
			{Buy: stack("emerald"), Buy2: stack("stick"), Sell: stack("bread"), Disabled: true, Uses: 3, MaxUses: 3}}},
		&p.CloseWindow{WindowID: 1}, &p.WindowProperty{WindowID: 1, Property: 1, Value: 2},
		&p.EntityEquipment{EntityID: 9, Items: []p.EquipmentItem{{Slot: p.EquipHead, Item: sword}}},
		&p.EntityAttributes{EntityID: 9, Attributes: []p.Attribute{{Key: "generic.attack_speed", Value: 4,
			Modifiers: []p.AttributeModifier{{Amount: 1}}}}},
		&p.EntityEffect{EntityID: 9, Effect: 1, Ticks: 100}, &p.RemoveEntityEffect{EntityID: 9, Effect: 1},
		&p.SetCooldown{Item: mcdata.ItemID("ender_pearl"), Ticks: 20},
		&p.EntityStatus{EntityID: 9, Status: p.StatusDeath}, &p.EntityHurt{EntityID: 9},
		&p.Animation{EntityID: 9, Kind: 1},
		&p.EntityMove{EntityID: 9, HasPos: true, HasRot: true}, &p.EntityMove{EntityID: 9, HasPos: true},
		&p.EntityMove{EntityID: 9, HasRot: true},
		&p.EntityTeleport{EntityID: 9, Loc: loc}, &p.EntityHeadLook{EntityID: 9},
		&p.EntityVelocity{EntityID: 9, Velocity: p.Vec3{Y: 1}},
		&p.CollectItem{Collected: 1, Collector: 2, Count: 3},
		&p.SetPassengers{EntityID: 9, Passengers: []int32{10}},
		&p.Abilities{FlySpeed: .05, WalkSpeed: .1}, &p.UpdateHealth{Health: 20, Food: 20},
		&p.SetExperience{Level: 3}, &p.HeldItemChange{Slot: 1}, &p.Camera{EntityID: 9},
		&p.PlayerInfo{Action: p.InfoAdd, Entries: []p.PlayerInfoEntry{{UUID: p.UUID{1}, Name: "a", DisplayName: &name}}},
		&p.PlayerInfo{Action: p.InfoRemove, Entries: []p.PlayerInfoEntry{{UUID: p.UUID{1}}}},
		&p.TabHeader{Header: text, Footer: text},
		&p.BossBar{Action: p.BossAdd, Title: text, Health: 1},
		&p.ScoreboardObjective{Name: "o", Title: text}, &p.ScoreboardObjective{Name: "o", Mode: 1},
		&p.DisplayObjective{Position: 1, Name: "o"},
		&p.UpdateScore{Entry: "a", Objective: "o", Value: 1}, &p.UpdateScore{Entry: "a", Objective: "o", Remove: true},
		&p.Teams{Name: "t", Mode: 0, DisplayName: text, Prefix: text, Members: []string{"a"}},
		&p.Teams{Name: "t", Mode: 1}, &p.Teams{Name: "t", Mode: 3, Members: []string{"a"}},
		&p.Sound{Name: "entity.arrow.hit_player", Volume: 1, Pitch: 1},
		&p.Particles{Name: "flame", Count: 3}, &p.Particles{Name: "dust", Count: 3},
		&p.Particles{Name: "item", Item: sword, Count: 1}, &p.Particles{Name: "block", Block: 1, Count: 1},
	}
	for kind := p.KindOther; kind <= p.KindBoat; kind++ {
		packets = append(packets, &p.EntityMetadata{EntityID: 9, Kind: kind, Meta: meta})
	}
	packets = append(packets, extra...)
	for version, release := range releases {
		s := loadSchema(t, release)
		c, _ := p.NewCodec(version)
		for _, pk := range packets {
			out, err := c.Encode(p.StatePlay, pk)
			if err != nil || (len(out) == 0) != missing[reflect.TypeOf(pk)] {
				t.Fatalf("%d: %T: %d packets, %v", version, pk, len(out), err)
			}
			for _, raw := range out {
				s.check(t, version, pk, raw)
			}
		}
		// The same for every content; a release may have nothing for some.
		for _, pk := range sweep() {
			out, err := c.Encode(p.StatePlay, pk)
			if err != nil {
				t.Fatalf("%d: %#v: %v", version, pk, err)
			}
			for _, raw := range out {
				s.check(t, version, pk, raw)
			}
		}
	}
}

func (s *schema) check(t *testing.T, version int32, pk p.Packet, raw []byte) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("%d: %#v: %v", version, pk, r)
		}
	}()
	s.parse(t, raw)
}

// sweep are packets for every entity, menu, pose, particle, effect, sound,
// block entity and item.
func sweep() (packets []p.Packet) {
	name := p.C("red", "nome")
	for _, entity := range mcdata.EntityNames() {
		id := mcdata.EntityID(entity)
		packets = append(packets, &p.SpawnEntity{EntityID: 9, Type: id}, &p.SpawnLiving{EntityID: 9, Type: id})
	}
	for _, window := range []int32{p.WindowGeneric9x1, p.WindowGeneric9x6, p.WindowGeneric3x3, p.WindowAnvil,
		p.WindowBlastFurnace, p.WindowFurnace, p.WindowHopper, p.WindowSmoker} {
		packets = append(packets, &p.OpenWindow{WindowID: 1, Type: window, Title: name})
	}
	for _, pose := range []int32{p.PoseStanding, p.PoseSleeping, p.PoseSwimming, p.PoseSneaking, p.PoseDying} {
		for kind := p.KindOther; kind <= p.KindBoat; kind++ {
			for _, item := range []string{"snowball", "splash_potion"} {
				packets = append(packets, &p.EntityMetadata{EntityID: 9, Kind: kind, Meta: p.Metadata{Pose: pose,
					CustomName: &name, NameVisible: true, Item: stack(item), Critical: true, Hooked: 4, Wood: "spruce"}})
			}
		}
	}
	for _, particle := range mcdata.ParticleNames() {
		packets = append(packets, &p.Particles{Name: particle, Count: 2, Block: mcdata.State("stone"), Item: stack("stone")})
	}
	for effect := range 128 {
		if mcdata.EffectName(int8(effect)) != "" {
			packets = append(packets, &p.EntityEffect{EntityID: 9, Effect: int8(effect)},
				&p.RemoveEntityEffect{EntityID: 9, Effect: int8(effect)})
		}
	}
	for _, sound := range mcdata.SoundNames() {
		packets = append(packets, &p.Sound{Name: sound, Volume: 1, Pitch: 2})
	}
	for _, block := range []string{"chest", "oak_sign", "red_banner", "white_wall_banner", "skeleton_skull",
		"player_head", "red_bed", "bell", "campfire", "beacon", "spawner", "shulker_box", "jukebox"} {
		packets = append(packets, &p.BlockChange{State: mcdata.State(block)})
	}
	for id := int32(1); id < mcdata.ExtBase*2; id++ {
		if mcdata.ItemName(id) != "" {
			packets = append(packets, &p.SetSlot{Slot: 36, Item: p.Stack(id, 1)})
		}
	}
	return packets
}
