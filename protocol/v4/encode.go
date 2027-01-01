package v4

import (
	"strconv"
	"sync"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
	"github.com/ogudf/guilan/protocol/v47"
)

// eyes is how far above the feet these releases put a position they send.
const eyes = 1.62

// spectator does not exist: it is shown as adventure.
func gameMode(m p.GameMode) byte {
	if m == p.Spectator {
		return byte(p.Adventure)
	}
	return byte(m)
}

var layout = v47.MetaIndexes{Flags: 0, Name: 10, NameVisible: 11, Silent: -1,
	Health: 6, EffectColor: 7, Arrows: 9, Absorption: 17, SkinParts: -1,
	StandFlags: -1, Item: 10, Critical: 16, Mob: 10}

// named sets a play packet written by body into one wire packet.
func named[T any](d *v110.Dialect, name string, body func(c *v110.Codec, w *p.Writer, v *T)) {
	v110.On(d, p.StatePlay, func(c *v110.Codec, v *T) ([][]byte, error) {
		w := c.Packet(name)
		body(c, w, v)
		return v110.One(w)
	})
}

// xyz writes a block as three ints, yByte as an int, a byte and an int.
func xyz(w *p.Writer, v p.BlockPos)   { w.I32(v.X); w.I32(v.Y); w.I32(v.Z) }
func yByte(w *p.Writer, v p.BlockPos) { w.I32(v.X); w.Byte(byte(v.Y)); w.I32(v.Z) }
func yShort(w *p.Writer, v p.BlockPos) {
	w.I32(v.X)
	w.I16(int16(v.Y))
	w.I32(v.Z)
}

// tileEntity writes Update Block Entity.
func tileEntity(c *v110.Codec, pos p.BlockPos, action byte, e p.Compound) []byte {
	var plain p.Writer
	plain.NBT(e)
	w := c.Packet("tile_entity_data")
	yShort(w, pos)
	w.Byte(action)
	writeTag(w, plain.B)
	return w.B
}

// players is what the client was told of the players: these releases list
// them by name and spawn them with it.
type players struct {
	mu sync.Mutex
	m  map[p.UUID]p.PlayerInfoEntry
}

type playersKey struct{}

func listed(c *v110.Codec) *players {
	return c.Local(playersKey{}, func() any { return &players{m: map[p.UUID]p.PlayerInfoEntry{}} }).(*players)
}

func listName(e p.PlayerInfoEntry) string {
	if e.DisplayName != nil {
		return v110.Short(*e.DisplayName, 16)
	}
	return e.Name
}

func playerList(c *v110.Codec, v *p.PlayerInfo) ([][]byte, error) {
	l := listed(c)
	l.mu.Lock()
	defer l.mu.Unlock()
	var out [][]byte
	item := func(name string, online bool, ping int32) {
		w := c.Packet("player_info")
		w.String(name)
		w.Bool(online)
		w.I16(int16(max(0, min(ping, 0x7fff))))
		out = append(out, w.B)
	}
	for _, e := range v.Entries {
		old, known := l.m[e.UUID]
		switch v.Action {
		case p.InfoAdd:
			if known && listName(old) != listName(e) {
				item(listName(old), false, 0)
			}
			l.m[e.UUID] = e
			item(listName(e), true, e.Ping)
		case p.InfoLatency:
			if known {
				old.Ping = e.Ping
				l.m[e.UUID] = old
				item(listName(old), true, e.Ping)
			}
		case p.InfoDisplayName:
			if known {
				item(listName(old), false, 0)
				old.DisplayName = e.DisplayName
				l.m[e.UUID] = old
				item(listName(old), true, old.Ping)
			}
		case p.InfoRemove:
			if known {
				delete(l.m, e.UUID)
				item(listName(old), false, 0)
			}
		}
	}
	return out, nil
}

// particles are the names of the particle numbers of 1.8.
var particles = []string{"explode", "largeexplode", "hugeexplosion", "fireworksSpark", "bubble", "splash", "wake",
	"suspended", "depthsuspend", "crit", "magicCrit", "smoke", "largesmoke", "spell", "instantSpell", "mobSpell",
	"mobSpellAmbient", "witchMagic", "dripWater", "dripLava", "angryVillager", "happyVillager", "townaura", "note",
	"portal", "enchantmenttable", "flame", "lava", "footstep", "cloud", "reddust", "snowballpoof", "snowshovel",
	"slime", "heart", "", "iconcrack", "blockcrack", "blockdust"}

func encoding(d *v110.Dialect) {
	const s = p.StatePlay
	// What 1.8 added.
	v110.Drop[p.Title](d, s)
	v110.Drop[p.Subtitle](d, s)
	v110.Drop[p.TitleTimes](d, s)
	v110.Drop[p.ClearTitles](d, s)
	v110.Drop[p.ActionBar](d, s)
	v110.Drop[p.TabHeader](d, s)
	v110.Drop[p.ResourcePack](d, s)
	v110.Drop[p.Difficulty](d, s)
	v110.Drop[p.DeathMessage](d, s)
	v110.Drop[p.Camera](d, s)

	named(d, "login", func(c *v110.Codec, w *p.Writer, v *p.JoinGame) {
		w.I32(v.EntityID)
		w.Byte(gameMode(v.GameMode))
		w.I8(0) // overworld
		w.Byte(2)
		w.Byte(byte(max(0, min(v.MaxPlayers, 255))))
		kind := "default"
		if v.Flat {
			kind = "flat"
		}
		w.String(kind)
	})
	respawn := v110.EncoderOf[p.Respawn](d, s)
	v110.On(d, s, func(c *v110.Codec, v *p.Respawn) ([][]byte, error) {
		shown := *v
		shown.GameMode = p.GameMode(gameMode(v.GameMode))
		return respawn(c, &shown)
	})
	state := v110.EncoderOf[p.GameState](d, s)
	v110.On(d, s, func(c *v110.Codec, v *p.GameState) ([][]byte, error) {
		if v.Reason == p.GameChangeMode {
			shown := *v
			shown.Value = float32(gameMode(p.GameMode(v.Value)))
			v = &shown
		}
		return state(c, v)
	})
	named(d, "chat", func(c *v110.Codec, w *p.Writer, v *p.Chat) { w.String(c.Dialect().Text(v.Message)) })
	// The chat position that stands for the action bar is not there either.
	chat := v110.EncoderOf[p.Chat](d, s)
	v110.On(d, s, func(c *v110.Codec, v *p.Chat) ([][]byte, error) {
		if v.Position == 2 {
			return nil, nil
		}
		return chat(c, v)
	})
	named(d, "keep_alive", func(c *v110.Codec, w *p.Writer, v *p.KeepAlive) {
		// The server's IDs are tick counts: they fit.
		w.I32(int32(v.ID))
	})
	named(d, "spawn_position", func(_ *v110.Codec, w *p.Writer, v *p.SpawnPosition) { xyz(w, v.Pos) })
	named(d, "position", func(c *v110.Codec, w *p.Writer, v *p.PlayerPosition) {
		v47.Teleports(c).Sent(v.TeleportID, v.Loc.Vec3)
		w.F64(v.Loc.X)
		w.F64(v.Loc.Y + eyes)
		w.F64(v.Loc.Z)
		w.F32(v.Loc.Yaw)
		w.F32(v.Loc.Pitch)
		w.Bool(false) // on ground
	})
	named(d, "update_health", func(_ *v110.Codec, w *p.Writer, v *p.UpdateHealth) {
		w.F32(v.Health)
		w.I16(int16(v.Food))
		w.F32(v.Saturation)
	})
	named(d, "experience", func(_ *v110.Codec, w *p.Writer, v *p.SetExperience) {
		w.F32(v.Bar)
		w.I16(int16(min(v.Level, 0x7fff)))
		w.I16(int16(min(v.Total, 0x7fff)))
	})
	world(d)
	entities(d)
	social(d)
}

func world(d *v110.Dialect) {
	const s = p.StatePlay
	v110.On(d, s, encodeChunk)
	v110.On(d, s, func(c *v110.Codec, v *p.UnloadChunk) ([][]byte, error) {
		// A full chunk without sections unloads it; the biomes still go.
		return v110.One(chunkPacket(c, v.X, v.Z, 0, make([]byte, 256)))
	})
	v110.On(d, s, func(c *v110.Codec, v *p.BlockChange) ([][]byte, error) {
		code := c.State(v.State)
		w := c.Packet("block_change")
		yByte(w, v.Pos)
		w.VarInt(code >> 4)
		w.Byte(byte(code & 15))
		out := [][]byte{w.B}
		if e, action := d.BlockEntity(c, v.State, v.Pos); e != nil {
			out = append(out, tileEntity(c, v.Pos, action, e))
		}
		return out, nil
	})
	v110.On(d, s, func(c *v110.Codec, v *p.MultiBlockChange) ([][]byte, error) {
		if len(v.Changes) == 0 {
			return nil, nil
		}
		changes := v.Changes[:min(len(v.Changes), 0x7fff)]
		w := c.Packet("multi_block_change")
		w.I32(changes[0].Pos.X >> 4)
		w.I32(changes[0].Pos.Z >> 4)
		w.I16(int16(len(changes)))
		w.I32(int32(4 * len(changes)))
		for _, b := range changes {
			w.Byte(byte(b.Pos.X&15<<4 | b.Pos.Z&15))
			w.Byte(byte(b.Pos.Y))
			w.U16(uint16(c.State(b.State)))
		}
		return v110.One(w)
	})
	named(d, "block_action", func(c *v110.Codec, w *p.Writer, v *p.BlockAction) {
		id, name := v.Block, mcdata.BlockName(0)
		if n, ok := blockNames()[v.Block]; ok {
			name = n
			if state, ok := mcdata.LookupState(n); ok {
				id = c.State(state) >> 4
			}
		}
		yShort(w, v.Pos)
		w.Byte(c.Instrument(name, v.A))
		w.Byte(v.B)
		w.VarInt(id)
	})
	named(d, "block_break_animation", func(_ *v110.Codec, w *p.Writer, v *p.BlockBreakAnimation) {
		w.VarInt(v.EntityID)
		xyz(w, v.Pos)
		w.I8(v.Stage)
	})
	named(d, "world_event", func(c *v110.Codec, w *p.Writer, v *p.WorldEvent) {
		data := v.Data
		if v.Event == 2001 { // block break
			data = c.Dialect().BlockData(c.State(uint16(data)))
		}
		if v.Event == 1010 && data != 0 { // the disc a jukebox plays
			data, _ = c.Item(data)
		}
		w.I32(v.Event)
		yByte(w, v.Pos)
		w.I32(data)
		w.Bool(v.Global)
	})
}

// blockNames maps a block ID of the guilan to its name.
var blockNames = sync.OnceValue(func() map[int32]string {
	m := map[int32]string{}
	for s := range mcdata.States() {
		m[mcdata.BlockID(uint16(s))] = mcdata.BlockName(uint16(s))
	}
	return m
})

func entities(d *v110.Dialect) {
	const s = p.StatePlay
	v110.On(d, s, func(c *v110.Codec, v *p.SpawnLiving) ([][]byte, error) {
		if w := v47.SpawnMob(c, v, &layout); w != nil {
			return v110.One(w)
		}
		return nil, nil
	})
	named(d, "named_entity_spawn", func(c *v110.Codec, w *p.Writer, v *p.SpawnPlayer) {
		l := listed(c)
		l.mu.Lock()
		e := l.m[v.UUID]
		l.mu.Unlock()
		w.VarInt(v.EntityID)
		w.String(v.UUID.String())
		w.String(e.Name)
		if c.Protocol() >= 5 { // the skin
			w.VarInt(int32(len(e.Properties)))
			for _, pr := range e.Properties {
				w.String(pr.Name)
				w.String(pr.Value)
				w.String(pr.Signature)
			}
		}
		v47.Vec(w, v.Loc.Vec3)
		w.Angle(v.Loc.Yaw)
		w.Angle(v.Loc.Pitch)
		w.I16(0) // item in hand: equipment follows
		w.Byte(0)
		w.Byte(0) // flags
		w.Byte(0x7f)
	})
	// Destroy Entities counts them in a byte.
	v110.On(d, s, func(c *v110.Codec, v *p.DestroyEntities) ([][]byte, error) {
		var out [][]byte
		for ids := v.IDs; len(ids) > 0; {
			n := min(len(ids), 127)
			w := c.Packet("entity_destroy")
			w.I8(int8(n))
			for _, id := range ids[:n] {
				w.I32(id)
			}
			out, ids = append(out, w.B), ids[n:]
		}
		return out, nil
	})
	v110.On(d, s, func(c *v110.Codec, v *p.EntityMove) ([][]byte, error) {
		var move [3]int32
		if v.HasPos {
			from := [3]float64{v.From.X, v.From.Y, v.From.Z}
			for i, to := range [3]float64{v.To.X, v.To.Y, v.To.Z} {
				move[i] = v47.Fixed(to) - v47.Fixed(from[i])
				if move[i] < -128 || move[i] > 127 { // too far for a byte
					return c.Encode(s, &p.EntityTeleport{EntityID: v.EntityID,
						Loc: p.Location{Vec3: v.To, Yaw: v.Yaw, Pitch: v.Pitch}})
				}
			}
		}
		rot := v.HasRot || !v.HasPos
		name := "entity_look"
		switch {
		case v.HasPos && v.HasRot:
			name = "entity_move_look"
		case v.HasPos:
			name = "rel_entity_move"
		}
		w := c.Packet(name)
		w.I32(v.EntityID)
		if v.HasPos {
			for _, m := range move {
				w.I8(int8(m))
			}
		}
		if rot {
			w.Angle(v.Yaw)
			w.Angle(v.Pitch)
		}
		return v110.One(w)
	})
	named(d, "entity_teleport", func(_ *v110.Codec, w *p.Writer, v *p.EntityTeleport) {
		w.I32(v.EntityID)
		v47.Vec(w, v.Loc.Vec3)
		w.Angle(v.Loc.Yaw)
		w.Angle(v.Loc.Pitch)
	})
	named(d, "entity_head_rotation", func(_ *v110.Codec, w *p.Writer, v *p.EntityHeadLook) {
		w.I32(v.EntityID)
		w.Angle(v.Yaw)
	})
	named(d, "entity_velocity", func(_ *v110.Codec, w *p.Writer, v *p.EntityVelocity) {
		w.I32(v.EntityID)
		v47.Velocity(w, v.Velocity)
	})
	named(d, "entity_metadata", func(c *v110.Codec, w *p.Writer, v *p.EntityMetadata) {
		w.I32(v.EntityID)
		v47.WriteMeta(c, w, v.Kind, &v.Meta, &layout)
	})
	v110.On(d, s, func(c *v110.Codec, v *p.EntityEffect) ([][]byte, error) {
		effect, ok := c.Effect(v.Effect)
		if !ok {
			return nil, nil
		}
		w := c.Packet("entity_effect")
		w.I32(v.EntityID)
		w.I8(effect)
		w.I8(v.Amplifier)
		w.I16(int16(max(0, min(v.Ticks, 0x7fff))))
		return v110.One(w)
	})
	v110.On(d, s, func(c *v110.Codec, v *p.RemoveEntityEffect) ([][]byte, error) {
		effect, ok := c.Effect(v.Effect)
		if !ok {
			return nil, nil
		}
		w := c.Packet("remove_entity_effect")
		w.I32(v.EntityID)
		w.I8(effect)
		return v110.One(w)
	})
	named(d, "collect", func(_ *v110.Codec, w *p.Writer, v *p.CollectItem) {
		w.I32(v.Collected)
		w.I32(v.Collector)
	})
	attributes := v110.EncoderOf[p.EntityAttributes](d, s)
	v110.On(d, s, func(c *v110.Codec, v *p.EntityAttributes) ([][]byte, error) {
		// As 1.8 writes them, but for the int of the entity and the short
		// that counts the modifiers.
		out, err := attributes(c, v)
		if err != nil || len(out) != 1 {
			return out, err
		}
		r := &p.Reader{B: out[0]}
		r.VarInt()
		r.VarInt()
		w := c.Packet("entity_update_attributes")
		w.I32(v.EntityID)
		n := r.I32()
		w.I32(n)
		for range n {
			w.String(r.String(256))
			w.F64(r.F64())
			modifiers := r.VarInt()
			w.I16(int16(modifiers))
			w.Bytes(r.Bytes(int(modifiers) * 25))
		}
		return v110.One(w)
	})
	v110.On(d, s, func(c *v110.Codec, v *p.EntityEquipment) ([][]byte, error) {
		var out [][]byte
		for _, e := range v.Items {
			slot, ok := v47.EquipmentSlot(e.Slot)
			if !ok {
				continue
			}
			w := c.Packet("entity_equipment")
			w.I32(v.EntityID)
			w.I16(slot)
			c.Dialect().WriteSlot(c, w, e.Item)
			out = append(out, w.B)
		}
		return out, nil
	})
}

// windowTypes are the numbers of Open Window.
var windowTypes = map[int32]byte{p.WindowGeneric3x3: 3, p.WindowHopper: 9, p.WindowFurnace: 2,
	p.WindowBlastFurnace: 2, p.WindowSmoker: 2, p.WindowAnvil: 8, p.WindowMerchant: 6}

var windowSlots = map[byte]byte{3: 9, 9: 5, 2: 3, 8: 0, 6: 3}

func social(d *v110.Dialect) {
	const s = p.StatePlay
	v110.On(d, s, playerList)
	named(d, "open_window", func(_ *v110.Codec, w *p.Writer, v *p.OpenWindow) {
		kind, ok := windowTypes[v.Type]
		slots := windowSlots[kind]
		if !ok { // a chest
			kind, slots = 0, byte(9*(v.Type+1))
		}
		w.Byte(v.WindowID)
		w.Byte(kind)
		w.String(v110.Short(v.Title, 32))
		w.Byte(slots)
		w.Bool(true) // use the title
	})
	// Trades have no uses, and the payload has a short length like the rest.
	v110.On(d, s, func(c *v110.Codec, v *p.TradeList) ([][]byte, error) {
		var body p.Writer
		body.I32(int32(v.WindowID))
		trades := v.Trades[:min(len(v.Trades), 255)]
		body.Byte(byte(len(trades)))
		for _, t := range trades {
			c.Dialect().WriteSlot(c, &body, t.Buy)
			c.Dialect().WriteSlot(c, &body, t.Sell)
			body.Bool(!t.Buy2.Empty())
			if !t.Buy2.Empty() {
				c.Dialect().WriteSlot(c, &body, t.Buy2)
			}
			body.Bool(t.Disabled)
		}
		return payload(c, "MC|TrList", body.B)
	})
	v110.On(d, s, func(c *v110.Codec, v *p.PluginMessage) ([][]byte, error) {
		channel, data := v.Channel, v.Data
		if channel == "minecraft:brand" { // the name alone, without its length
			r := &p.Reader{B: data}
			if name := r.String(32767); r.Err == nil {
				channel, data = "MC|Brand", []byte(name)
			}
		}
		return payload(c, channel, data)
	})
	named(d, "scoreboard_objective", func(_ *v110.Codec, w *p.Writer, v *p.ScoreboardObjective) {
		w.String(v.Name)
		w.String(v110.Short(v.Title, 32))
		w.I8(v.Mode)
	})
	named(d, "scoreboard_score", func(_ *v110.Codec, w *p.Writer, v *p.UpdateScore) {
		w.String(cut(v.Entry))
		if v.Remove {
			w.I8(1)
			return
		}
		w.I8(0)
		w.String(v.Objective)
		w.I32(v.Value)
	})
	named(d, "teams", func(_ *v110.Codec, w *p.Writer, v *p.Teams) {
		w.String(v.Name)
		w.I8(v.Mode)
		if v.Mode == 0 || v.Mode == 2 {
			prefix, suffix := v110.Affixes(v.Prefix, v.Suffix)
			w.String(v110.Short(v.DisplayName, 32))
			w.String(prefix)
			w.String(suffix)
			var flags int8
			if v.FriendlyFire {
				flags |= 1
			}
			if v.SeeInvisible {
				flags |= 2
			}
			w.I8(flags)
		}
		if v.Mode == 0 || v.Mode == 3 || v.Mode == 4 {
			members := v.Members[:min(len(v.Members), 0x7fff)]
			w.I16(int16(len(members)))
			for _, m := range members {
				w.String(cut(m))
			}
		}
	})
	sent := v110.EncoderOf[p.Particles](d, s)
	v110.On(d, s, func(c *v110.Codec, v *p.Particles) ([][]byte, error) {
		out, err := sent(c, v)
		if err != nil {
			return nil, err
		}
		var renamed [][]byte
		for _, raw := range out {
			if raw := particle(c, raw); raw != nil {
				renamed = append(renamed, raw)
			}
		}
		return renamed, nil
	})
}

// particle rewrites a World Particles of 1.8 with the name in place of the
// number, which carries the item or block.
func particle(c *v110.Codec, raw []byte) []byte {
	r := &p.Reader{B: raw}
	r.VarInt()
	id := r.I32()
	r.Bool() // long distance
	body := r.Bytes(7*4 + 4)
	if r.Err != nil || id < 0 || int(id) >= len(particles) || particles[id] == "" {
		return nil
	}
	name := particles[id]
	switch name {
	case "iconcrack":
		item := r.VarInt()
		name += "_" + strconv.Itoa(int(item)) + "_" + strconv.Itoa(int(r.VarInt()))
	case "blockcrack", "blockdust":
		v := r.VarInt()
		name += "_" + strconv.Itoa(int(v&0xfff)) + "_" + strconv.Itoa(int(v>>12))
	}
	w := c.Packet("world_particles")
	w.String(name)
	w.Bytes(body)
	return w.B
}

// cut is a player or score name in the 16 characters these releases take.
func cut(s string) string { return v110.Short(p.T(s), 16) }

func payload(c *v110.Codec, channel string, data []byte) ([][]byte, error) {
	if len(data) > 0x7fff {
		return nil, nil
	}
	w := c.Packet("custom_payload")
	w.String(channel)
	w.I16(int16(len(data)))
	w.Bytes(data)
	return v110.One(w)
}
