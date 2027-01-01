package v110

import (
	"math"
	"math/rand/v2"
	"strings"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
)

func login(d *Dialect) {
	const s = p.StateLogin
	On(d, s, func(c *Codec, v *p.LoginDisconnect) ([][]byte, error) {
		w := c.PacketIn(s, "disconnect")
		w.String(c.rel.d.Text(v.Reason))
		return One(w)
	})
	On(d, s, func(c *Codec, v *p.EncryptionRequest) ([][]byte, error) {
		w := c.PacketIn(s, "encryption_begin")
		w.String(v.ServerID)
		w.VarInt(int32(len(v.PublicKey)))
		w.Bytes(v.PublicKey)
		w.VarInt(int32(len(v.VerifyToken)))
		w.Bytes(v.VerifyToken)
		return One(w)
	})
	On(d, s, func(c *Codec, v *p.LoginSuccess) ([][]byte, error) {
		w := c.PacketIn(s, "success")
		w.String(v.UUID.String()) // text before 1.16
		w.String(v.Name)
		return One(w)
	})
	On(d, s, func(c *Codec, v *p.SetCompression) ([][]byte, error) {
		w := c.PacketIn(s, "compress")
		w.VarInt(v.Threshold)
		return One(w)
	})
}

// writePosition writes x, y, z, the order before 1.14.
func writePosition(w *p.Writer, v p.BlockPos) {
	w.I64(int64(uint64(v.X&0x3ffffff)<<38 | uint64(v.Y&0xfff)<<26 | uint64(v.Z&0x3ffffff)))
}

func vec64(w *p.Writer, v p.Vec3) { w.F64(v.X); w.F64(v.Y); w.F64(v.Z) }
func vec32(w *p.Writer, v p.Vec3) { w.F32(float32(v.X)); w.F32(float32(v.Y)); w.F32(float32(v.Z)) }

func velocity(w *p.Writer, v p.Vec3) {
	for _, x := range [3]float64{v.X, v.Y, v.Z} {
		w.I16(int16(max(-3.9, min(x, 3.9)) * 8000))
	}
}

func delta(from, to float64) int16 {
	return int16(int64(math.Floor(to*4096)) - int64(math.Floor(from*4096)))
}

func levelType(flat bool) string {
	if flat {
		return "flat"
	}
	return "default"
}

// named sets a play packet written by body into one wire packet.
func named[T any](d *Dialect, name string, body func(c *Codec, w *p.Writer, v *T)) {
	On(d, p.StatePlay, func(c *Codec, v *T) ([][]byte, error) {
		w := c.Packet(name)
		body(c, w, v)
		return One(w)
	})
}

func play(d *Dialect) {
	const s = p.StatePlay
	Drop[p.UpdateTags](d, s)
	Drop[p.Advancements](d, s) // 1.12 brought them
	Drop[p.UpdateLight](d, s)
	named(d, "resource_pack_send", func(_ *Codec, w *p.Writer, v *p.ResourcePack) {
		w.String(v.URL)
		w.String(v.Hash)
	})
	Drop[p.ResourcePackRemove](d, s)
	d.Read(s, "resource_pack_receive", func(_ *Codec, r *p.Reader) p.Packet {
		r.String(64) // the hash, gone in 1.10
		return &p.ResourcePackStatus{Status: r.VarInt()}
	})
	Drop[p.DeclareCommands](d, s)
	Drop[p.UpdateViewPosition](d, s)
	Drop[p.UpdateViewDistance](d, s)
	Drop[p.StopSound](d, s)

	named(d, "login", func(c *Codec, w *p.Writer, v *p.JoinGame) {
		w.I32(v.EntityID)
		w.Byte(byte(v.GameMode))
		if c.rel.ByteDimension {
			w.I8(0) // overworld
		} else {
			w.I32(0)
		}
		w.Byte(2) // difficulty
		w.Byte(byte(max(0, min(v.MaxPlayers, 255))))
		w.String(levelType(v.Flat))
		w.Bool(false) // reduced debug info
	})
	On(d, s, func(c *Codec, v *p.Respawn) ([][]byte, error) {
		// The client only drops the old world when the dimension changes, so
		// it goes through the nether and back.
		var out [][]byte
		for _, dimension := range []int32{-1, 0} {
			w := c.Packet("respawn")
			w.I32(dimension)
			w.Byte(2) // difficulty
			w.Byte(byte(v.GameMode))
			w.String(levelType(v.Flat))
			out = append(out, w.B)
		}
		return out, nil
	})
	named(d, "kick_disconnect", func(c *Codec, w *p.Writer, v *p.Disconnect) { w.String(c.rel.d.Text(v.Reason)) })
	named(d, "chat", func(c *Codec, w *p.Writer, v *p.Chat) {
		w.String(c.rel.d.Text(v.Message))
		w.I8(v.Position)
	})
	// The action bar is a chat position that only reads color codes.
	named(d, "chat", func(c *Codec, w *p.Writer, v *p.ActionBar) {
		w.String(p.T(v.Message.Legacy()).JSON())
		w.I8(2)
	})
	named(d, "custom_payload", func(c *Codec, w *p.Writer, v *p.PluginMessage) {
		channel := v.Channel
		if channel == "minecraft:brand" {
			channel = "MC|Brand"
		}
		w.String(channel)
		w.Bytes(v.Data)
	})
	named(d, "keep_alive", func(c *Codec, w *p.Writer, v *p.KeepAlive) {
		c.mu.Lock()
		defer c.mu.Unlock()
		c.seq = c.seq%math.MaxInt32 + 1
		c.alive[c.seq] = v.ID
		delete(c.alive, c.seq-64) // never answered
		w.VarInt(c.seq)
	})
	named(d, "transaction", func(c *Codec, w *p.Writer, v *p.Ping) {
		c.mu.Lock()
		defer c.mu.Unlock()
		c.next = c.next%0x7fff + 1
		c.pings[c.next] = v.ID
		delete(c.pings, c.next-1024) // never answered
		w.I8(0)
		w.I16(c.next)
		w.Bool(false) // "rejected": the client echoes it
	})
	named(d, "tab_complete", func(c *Codec, w *p.Writer, v *p.TabCompleteResponse) {
		// The client replaces the last word, slash included.
		c.mu.Lock()
		typed := c.typed
		c.mu.Unlock()
		slash := strings.HasPrefix(typed, "/") && !strings.Contains(typed, " ")
		w.VarInt(int32(len(v.Matches)))
		for _, m := range v.Matches {
			if slash && !strings.HasPrefix(m, "/") {
				m = "/" + m
			}
			w.String(m)
		}
	})

	world(d)
	titles(d)
	entities(d)
	windows(d)
	social(d)
	effects(d)
}

func world(d *Dialect) {
	const s = p.StatePlay
	On(d, s, encodeChunk)
	named(d, "unload_chunk", func(c *Codec, w *p.Writer, v *p.UnloadChunk) { w.I32(v.X); w.I32(v.Z) })
	On(d, s, encodeBlockChange)
	On(d, s, func(c *Codec, v *p.MultiBlockChange) ([][]byte, error) {
		if len(v.Changes) == 0 {
			return nil, nil
		}
		w := c.Packet("multi_block_change")
		w.I32(v.Changes[0].Pos.X >> 4)
		w.I32(v.Changes[0].Pos.Z >> 4)
		w.VarInt(int32(len(v.Changes)))
		for _, b := range v.Changes {
			w.Byte(byte(b.Pos.X&15<<4 | b.Pos.Z&15))
			w.Byte(byte(b.Pos.Y))
			w.VarInt(c.State(b.State))
		}
		return One(w)
	})
	On(d, s, func(c *Codec, v *p.DigAck) ([][]byte, error) {
		// No acknowledgement: only undo a refused dig.
		if v.Success {
			return nil, nil
		}
		return c.Encode(s, &p.BlockChange{Pos: v.Pos, State: v.State})
	})
	named(d, "block_break_animation", func(c *Codec, w *p.Writer, v *p.BlockBreakAnimation) {
		w.VarInt(v.EntityID)
		c.rel.d.WritePosition(w, v.Pos)
		w.I8(v.Stage)
	})
	named(d, "block_action", func(c *Codec, w *p.Writer, v *p.BlockAction) {
		id := v.Block
		if state, ok := mcdata.LookupState(blockNames()[v.Block]); ok {
			id = c.State(state) >> 4
		}
		c.rel.d.WritePosition(w, v.Pos)
		w.Byte(c.Instrument(blockNames()[v.Block], v.A))
		w.Byte(v.B)
		w.VarInt(id)
	})
	named(d, "world_event", func(c *Codec, w *p.Writer, v *p.WorldEvent) {
		data := v.Data
		if v.Event == 2001 { // block break
			data = c.rel.d.BlockData(c.State(uint16(data)))
		}
		if v.Event == 1010 && data != 0 { // the disc a jukebox plays
			data, _ = c.Item(data)
		}
		w.I32(v.Event)
		c.rel.d.WritePosition(w, v.Pos)
		w.I32(data)
		w.Bool(v.Global)
	})
	named(d, "spawn_position", func(c *Codec, w *p.Writer, v *p.SpawnPosition) { c.rel.d.WritePosition(w, v.Pos) })
	named(d, "update_time", func(c *Codec, w *p.Writer, v *p.TimeUpdate) { w.I64(v.Age); w.I64(v.Time) })
	named(d, "difficulty", func(c *Codec, w *p.Writer, v *p.Difficulty) { w.Byte(v.Level) })
	On(d, s, func(c *Codec, v *p.GameState) ([][]byte, error) {
		if v.Reason >= p.GameImmediateSpawn {
			return nil, nil
		}
		w := c.Packet("game_state_change")
		w.Byte(v.Reason)
		w.F32(v.Value)
		return One(w)
	})
	named(d, "explosion", func(c *Codec, w *p.Writer, v *p.Explosion) {
		vec32(w, v.Pos)
		w.F32(v.Radius)
		w.I32(int32(len(v.Blocks)))
		for _, b := range v.Blocks {
			w.I8(b[0])
			w.I8(b[1])
			w.I8(b[2])
		}
		vec32(w, v.PlayerMotion)
	})
}

func encodeBlockChange(c *Codec, v *p.BlockChange) ([][]byte, error) {
	d := c.rel.d
	w := c.Packet("block_change")
	d.WritePosition(w, v.Pos)
	w.VarInt(c.State(v.State))
	out := [][]byte{w.B}
	if e, action := d.BlockEntity(c, v.State, v.Pos); e != nil {
		out = append(out, c.tileEntity(v.Pos, action, e))
	}
	return out, nil
}

func (c *Codec) tileEntity(pos p.BlockPos, action byte, e p.Compound) []byte {
	w := c.Packet("tile_entity_data")
	c.rel.d.WritePosition(w, pos)
	w.Byte(action)
	w.NBT(e)
	return w.B
}

// Title writes a Title packet, without text if t is nil.
func (c *Codec) Title(action int32, t *p.Text) ([][]byte, error) {
	w := c.Packet("title")
	w.VarInt(action)
	if t != nil {
		w.String(c.rel.d.Text(*t))
	}
	return One(w)
}

func titles(d *Dialect) {
	const s = p.StatePlay
	On(d, s, func(c *Codec, v *p.Title) ([][]byte, error) { return c.Title(0, &v.Text) })
	On(d, s, func(c *Codec, v *p.Subtitle) ([][]byte, error) { return c.Title(1, &v.Text) })
	named(d, "title", func(c *Codec, w *p.Writer, v *p.TitleTimes) {
		w.VarInt(c.rel.d.Titles.Times)
		w.I32(v.FadeIn)
		w.I32(v.Stay)
		w.I32(v.FadeOut)
	})
	On(d, s, func(c *Codec, v *p.ClearTitles) ([][]byte, error) {
		if v.Reset {
			return c.Title(c.rel.d.Titles.Reset, nil)
		}
		return c.Title(c.rel.d.Titles.Hide, nil)
	})
	named(d, "combat_event", func(c *Codec, w *p.Writer, v *p.DeathMessage) {
		w.VarInt(2)
		w.VarInt(v.PlayerID)
		w.I32(v.KillerID)
		w.String(c.rel.d.Text(v.Message))
	})
}

// objects are the entity type numbers of Spawn Object up to 1.12.
func objects() map[string]int32 {
	return map[string]int32{
		"boat": 1, "item": 2, "area_effect_cloud": 3, "minecart": 10, "tnt": 50, "end_crystal": 51, "arrow": 60,
		"snowball": 61, "egg": 62, "fireball": 63, "small_fireball": 64, "ender_pearl": 65, "wither_skull": 66,
		"shulker_bullet": 67, "llama_spit": 68, "falling_block": 70, "item_frame": 71, "eye_of_ender": 72,
		"potion": 73, "experience_bottle": 75, "firework_rocket": 76, "leash_knot": 77, "armor_stand": 78,
		"experience_orb": 75, "painting": 71, // shown as a bottle and a frame
		"evoker_fangs": 79, "fishing_bobber": 90, "spectral_arrow": 91, "dragon_fireball": 93,
	}
}

func encodeSpawn(c *Codec, v *p.SpawnEntity) ([][]byte, error) {
	d := c.rel.d
	// Lightning is a global entity.
	if v.Type == mcdata.EntityID("lightning_bolt") {
		w := c.Packet("spawn_entity_weather")
		w.VarInt(v.EntityID)
		w.I8(1)
		vec64(w, v.Loc.Vec3)
		return One(w)
	}
	id, ok := mcdata.ResolveEntity(v.Type, func(t int32) (int32, bool) {
		name := mcdata.Show(mcdata.EntityContent, c.rel.Protocol, mcdata.EntityName(t))
		id, ok := d.Objects[name]
		return id, ok
	})
	if !ok {
		return nil, nil
	}
	data := v.Data
	// Before 1.14 the minecarts are one object, told apart by its data.
	if data == 0 && c.rel.Protocol < 477 {
		data = minecarts[mcdata.EntityName(v.Type)]
	}
	if v.Type == mcdata.EntityID("falling_block") {
		if int(data) >= mcdata.States() {
			return nil, nil
		}
		data = d.BlockData(c.State(uint16(data)))
	}
	w := c.Packet("spawn_entity")
	w.VarInt(v.EntityID)
	w.UUID(v.UUID)
	w.I8(int8(id))
	vec64(w, v.Loc.Vec3)
	w.Angle(v.Loc.Pitch)
	w.Angle(v.Loc.Yaw)
	w.I32(data)
	velocity(w, v.Velocity)
	return One(w)
}

var minecarts = map[string]int32{"chest_minecart": 1, "furnace_minecart": 2, "tnt_minecart": 3,
	"spawner_minecart": 4, "hopper_minecart": 5, "command_block_minecart": 6}

// Instrument is the first byte of a Block Action of a note block, the guilan's
// instrument, as one the client has: 1.12 added the fifth to the ninth, 1.14
// the ones after. Other blocks keep a.
func (c *Codec) Instrument(block string, a byte) byte {
	switch {
	case block != "note_block" || c.rel.Protocol >= 477:
	case a > 4 && c.rel.Protocol < 335:
		return 0
	case a > 9:
		// iron_xylophone, cow_bell, didgeridoo, bit, banjo and pling.
		return [...]byte{9, 6, 4, 0, 7, 0}[min(a-10, 5)]
	}
	return a
}

func encodeMob(c *Codec, v *p.SpawnLiving) ([][]byte, error) {
	d := c.rel.d
	kind := v.Type
	variant, isVariant := d.Variants[mcdata.EntityName(kind)]
	if isVariant {
		kind = mcdata.EntityID(variant.As)
	}
	id, ok := c.EntityType(kind)
	if !ok {
		return nil, nil
	}
	w := c.Packet("spawn_entity_living")
	w.VarInt(v.EntityID)
	w.UUID(v.UUID)
	d.WriteMobType(w, id)
	vec64(w, v.Loc.Vec3)
	w.Angle(v.Loc.Yaw)
	w.Angle(v.Loc.Pitch)
	w.Angle(v.HeadYaw)
	velocity(w, v.Velocity)
	if isVariant {
		variant.write(w, d.Meta.Mob)
	}
	w.Byte(0xff)
	return One(w)
}

func entities(d *Dialect) {
	const s = p.StatePlay
	On(d, s, encodeSpawn)
	On(d, s, encodeMob)
	named(d, "named_entity_spawn", func(c *Codec, w *p.Writer, v *p.SpawnPlayer) {
		w.VarInt(v.EntityID)
		w.UUID(v.UUID)
		vec64(w, v.Loc.Vec3)
		w.Angle(v.Loc.Yaw)
		w.Angle(v.Loc.Pitch)
		w.Byte(0xff) // empty metadata
	})
	named(d, "entity_destroy", func(c *Codec, w *p.Writer, v *p.DestroyEntities) {
		w.VarInt(int32(len(v.IDs)))
		for _, id := range v.IDs {
			w.VarInt(id)
		}
	})
	On(d, s, func(c *Codec, v *p.EntityMove) ([][]byte, error) {
		rot := v.HasRot || !v.HasPos
		name := "entity_look"
		switch {
		case v.HasPos && v.HasRot:
			name = "entity_move_look"
		case v.HasPos:
			name = "rel_entity_move"
		}
		w := c.Packet(name)
		w.VarInt(v.EntityID)
		if v.HasPos {
			w.I16(delta(v.From.X, v.To.X))
			w.I16(delta(v.From.Y, v.To.Y))
			w.I16(delta(v.From.Z, v.To.Z))
		}
		if rot {
			w.Angle(v.Yaw)
			w.Angle(v.Pitch)
		}
		w.Bool(v.OnGround)
		return One(w)
	})
	named(d, "entity_teleport", func(c *Codec, w *p.Writer, v *p.EntityTeleport) {
		w.VarInt(v.EntityID)
		vec64(w, v.Loc.Vec3)
		w.Angle(v.Loc.Yaw)
		w.Angle(v.Loc.Pitch)
		w.Bool(v.OnGround)
	})
	named(d, "entity_head_rotation", func(c *Codec, w *p.Writer, v *p.EntityHeadLook) {
		w.VarInt(v.EntityID)
		w.Angle(v.Yaw)
	})
	named(d, "entity_velocity", func(c *Codec, w *p.Writer, v *p.EntityVelocity) {
		w.VarInt(v.EntityID)
		velocity(w, v.Velocity)
	})
	named(d, "position", func(c *Codec, w *p.Writer, v *p.PlayerPosition) {
		vec64(w, v.Loc.Vec3)
		w.F32(v.Loc.Yaw)
		w.F32(v.Loc.Pitch)
		w.Byte(0) // absolute
		w.VarInt(v.TeleportID)
	})
	named(d, "entity_metadata", func(c *Codec, w *p.Writer, v *p.EntityMetadata) {
		w.VarInt(v.EntityID)
		c.WriteMeta(w, v.Kind, &v.Meta)
	})
	named(d, "entity_status", func(c *Codec, w *p.Writer, v *p.EntityStatus) { w.I32(v.EntityID); w.I8(v.Status) })
	named(d, "entity_status", func(c *Codec, w *p.Writer, v *p.EntityHurt) { w.I32(v.EntityID); w.I8(2) })
	named(d, "animation", func(c *Codec, w *p.Writer, v *p.Animation) { w.VarInt(v.EntityID); w.Byte(v.Kind) })
	On(d, s, func(c *Codec, v *p.EntityEffect) ([][]byte, error) {
		effect, ok := c.effect(v.Effect)
		if !ok {
			return nil, nil
		}
		w := c.Packet("entity_effect")
		w.VarInt(v.EntityID)
		w.I8(effect)
		w.I8(v.Amplifier)
		w.VarInt(v.Ticks)
		w.I8(v.Flags & 3) // no icon bit
		return One(w)
	})
	On(d, s, func(c *Codec, v *p.RemoveEntityEffect) ([][]byte, error) {
		effect, ok := c.effect(v.Effect)
		if !ok {
			return nil, nil
		}
		w := c.Packet("remove_entity_effect")
		w.VarInt(v.EntityID)
		w.I8(effect)
		return One(w)
	})
	named(d, "collect", func(c *Codec, w *p.Writer, v *p.CollectItem) {
		w.VarInt(v.Collected)
		w.VarInt(v.Collector)
	})
	named(d, "set_passengers", func(c *Codec, w *p.Writer, v *p.SetPassengers) {
		w.VarInt(v.EntityID)
		w.VarInt(int32(len(v.Passengers)))
		for _, id := range v.Passengers {
			w.VarInt(id)
		}
	})
	named(d, "entity_update_attributes", writeAttributes)
	On(d, s, func(c *Codec, v *p.EntityEquipment) ([][]byte, error) {
		var out [][]byte
		for _, e := range v.Items {
			if e.Slot >= p.EquipBody {
				continue
			}
			w := c.Packet("entity_equipment")
			w.VarInt(v.EntityID)
			w.VarInt(int32(e.Slot))
			c.rel.d.WriteSlot(c, w, e.Item)
			out = append(out, w.B)
		}
		return out, nil
	})
}

// effect is the potion effect shown for an guilan one.
func (c *Codec) effect(id int8) (int8, bool) {
	if name := mcdata.EffectName(id); name != "" {
		as := mcdata.Show(mcdata.EffectContent, c.rel.Protocol, name)
		if as == "" {
			return 0, false
		}
		if as != name {
			id = mcdata.EffectID(as)
		}
	}
	return id, id <= c.rel.d.LastEffect
}

// attribute names before 1.16.
var camel = map[string]string{
	"generic.max_health": "generic.maxHealth", "generic.movement_speed": "generic.movementSpeed",
	"generic.attack_speed": "generic.attackSpeed", "generic.attack_damage": "generic.attackDamage",
	"generic.knockback_resistance": "generic.knockbackResistance", "generic.follow_range": "generic.followRange",
	"generic.armor_toughness": "generic.armorToughness", "generic.flying_speed": "generic.flyingSpeed",
	"generic.attack_knockback": "generic.attackKnockback", "horse.jump_strength": "horse.jumpStrength",
	"zombie.spawn_reinforcements": "zombie.spawnReinforcements",
}

func writeAttributes(c *Codec, w *p.Writer, v *p.EntityAttributes) {
	w.VarInt(v.EntityID)
	w.I32(int32(len(v.Attributes)))
	for _, a := range v.Attributes {
		key := strings.TrimPrefix(a.Key, "minecraft:")
		if old, ok := camel[key]; ok {
			key = old
		}
		w.String(key)
		w.F64(a.Value)
		w.VarInt(int32(len(a.Modifiers)))
		for _, m := range a.Modifiers {
			w.UUID(m.UUID)
			w.F64(m.Amount)
			w.I8(m.Operation)
		}
	}
}

// TradeListMessage writes a TradeList as the plugin message the releases before
// 1.14 read on channel.
func TradeListMessage(c *Codec, channel string, v *p.TradeList) ([][]byte, error) {
	w := c.Packet("custom_payload")
	w.String(channel)
	w.I32(int32(v.WindowID))
	trades := v.Trades[:min(len(v.Trades), 255)]
	w.Byte(byte(len(trades)))
	for _, t := range trades {
		c.rel.d.WriteSlot(c, w, t.Buy)
		c.rel.d.WriteSlot(c, w, t.Sell)
		w.Bool(!t.Buy2.Empty())
		if !t.Buy2.Empty() {
			c.rel.d.WriteSlot(c, w, t.Buy2)
		}
		w.Bool(t.Disabled)
		w.I32(t.Uses)
		w.I32(t.MaxUses)
	}
	return One(w)
}

func windows(d *Dialect) {
	const s = p.StatePlay
	named(d, "set_slot", func(c *Codec, w *p.Writer, v *p.SetSlot) {
		w.I8(v.WindowID)
		w.I16(v.Slot)
		c.rel.d.WriteSlot(c, w, v.Item)
	})
	named(d, "window_items", func(c *Codec, w *p.Writer, v *p.WindowItems) {
		w.Byte(v.WindowID)
		w.I16(int16(len(v.Items)))
		for _, it := range v.Items {
			c.rel.d.WriteSlot(c, w, it)
		}
	})
	// Containers are named instead of numbered.
	named(d, "open_window", func(c *Codec, w *p.Writer, v *p.OpenWindow) {
		kind, slots := "minecraft:chest", 9*(v.Type+1)
		switch v.Type {
		case p.WindowGeneric3x3:
			kind, slots = "minecraft:dispenser", 9
		case p.WindowHopper:
			kind, slots = "minecraft:hopper", 5
		case p.WindowFurnace, p.WindowBlastFurnace, p.WindowSmoker:
			kind, slots = "minecraft:furnace", 3
		case p.WindowAnvil:
			kind, slots = "minecraft:anvil", 0
		case p.WindowMerchant:
			kind, slots = "minecraft:villager", 3
		}
		w.Byte(v.WindowID)
		w.String(kind)
		w.String(c.rel.d.Text(v.Title))
		w.Byte(byte(slots))
	})
	On(d, s, func(c *Codec, v *p.TradeList) ([][]byte, error) {
		return TradeListMessage(c, "MC|TrList", v)
	})
	named(d, "close_window", func(c *Codec, w *p.Writer, v *p.CloseWindow) { w.Byte(v.WindowID) })
	named(d, "craft_progress_bar", func(c *Codec, w *p.Writer, v *p.WindowProperty) {
		w.Byte(v.WindowID)
		w.I16(v.Property)
		w.I16(v.Value)
	})
	named(d, "held_item_slot", func(c *Codec, w *p.Writer, v *p.HeldItemChange) { w.I8(v.Slot) })
	On(d, s, func(c *Codec, v *p.SetCooldown) ([][]byte, error) {
		id, _ := c.Item(v.Item)
		if id == 0 {
			return nil, nil
		}
		w := c.Packet("set_cooldown")
		w.VarInt(id)
		w.VarInt(v.Ticks)
		return One(w)
	})
	named(d, "abilities", func(c *Codec, w *p.Writer, v *p.Abilities) {
		var f byte
		for i, on := range []bool{v.Invulnerable, v.Flying, v.AllowFlying, v.InstantBreak} {
			if on {
				f |= 1 << i
			}
		}
		w.Byte(f)
		w.F32(v.FlySpeed)
		w.F32(v.WalkSpeed)
	})
	named(d, "update_health", func(c *Codec, w *p.Writer, v *p.UpdateHealth) {
		w.F32(v.Health)
		w.VarInt(v.Food)
		w.F32(v.Saturation)
	})
	named(d, "experience", func(c *Codec, w *p.Writer, v *p.SetExperience) {
		w.F32(v.Bar)
		w.VarInt(v.Level)
		w.VarInt(v.Total)
	})
	named(d, "camera", func(c *Codec, w *p.Writer, v *p.Camera) { w.VarInt(v.EntityID) })
}

var colorNumbers = map[string]int8{
	"black": 0, "dark_blue": 1, "dark_green": 2, "dark_aqua": 3, "dark_red": 4, "dark_purple": 5,
	"gold": 6, "gray": 7, "dark_gray": 8, "blue": 9, "green": 10, "aqua": 11, "red": 12,
	"light_purple": 13, "yellow": 14, "white": 15,
}

func social(d *Dialect) {
	named(d, "player_info", func(c *Codec, w *p.Writer, v *p.PlayerInfo) {
		optText := func(t *p.Text) {
			w.Bool(t != nil)
			if t != nil {
				w.String(c.rel.d.Text(*t))
			}
		}
		w.VarInt(int32(v.Action))
		w.VarInt(int32(len(v.Entries)))
		for _, e := range v.Entries {
			w.UUID(e.UUID)
			switch v.Action {
			case p.InfoAdd:
				w.String(e.Name)
				w.VarInt(int32(len(e.Properties)))
				for _, pr := range e.Properties {
					w.String(pr.Name)
					w.String(pr.Value)
					w.Bool(pr.Signature != "")
					if pr.Signature != "" {
						w.String(pr.Signature)
					}
				}
				w.VarInt(int32(e.GameMode))
				w.VarInt(e.Ping)
				optText(e.DisplayName)
			case p.InfoGameMode:
				w.VarInt(int32(e.GameMode))
			case p.InfoLatency:
				w.VarInt(e.Ping)
			case p.InfoDisplayName:
				optText(e.DisplayName)
			}
		}
	})
	named(d, "playerlist_header", func(c *Codec, w *p.Writer, v *p.TabHeader) {
		w.String(c.rel.d.Text(v.Header))
		w.String(c.rel.d.Text(v.Footer))
	})
	named(d, "boss_bar", func(c *Codec, w *p.Writer, v *p.BossBar) {
		w.UUID(v.UUID)
		a := v.Action
		w.VarInt(int32(a))
		if a == p.BossAdd || a == p.BossTitle {
			w.String(c.rel.d.Text(v.Title))
		}
		if a == p.BossAdd || a == p.BossHealth {
			w.F32(v.Health)
		}
		if a == p.BossAdd || a == p.BossStyle {
			w.VarInt(v.Color)
			w.VarInt(v.Division)
		}
		if a == p.BossAdd || a == p.BossFlags {
			w.Byte(v.Flags)
		}
	})
	named(d, "scoreboard_objective", func(c *Codec, w *p.Writer, v *p.ScoreboardObjective) {
		w.String(v.Name)
		w.I8(v.Mode)
		if v.Mode != 1 {
			w.String(short(v.Title, 32))
			kind := "integer"
			if v.Hearts {
				kind = "hearts"
			}
			w.String(kind)
		}
	})
	named(d, "scoreboard_display_objective", func(c *Codec, w *p.Writer, v *p.DisplayObjective) {
		w.I8(v.Position)
		w.String(v.Name)
	})
	named(d, "scoreboard_score", func(c *Codec, w *p.Writer, v *p.UpdateScore) {
		w.String(v.Entry)
		if v.Remove {
			w.VarInt(1)
			w.String(v.Objective)
		} else {
			w.VarInt(0)
			w.String(v.Objective)
			w.VarInt(v.Value)
		}
	})
	named(d, "teams", writeTeams)
}

func writeTeams(c *Codec, w *p.Writer, v *p.Teams) {
	w.String(v.Name)
	w.I8(v.Mode)
	if v.Mode == 0 || v.Mode == 2 {
		prefix, suffix := affixes(v.Prefix, v.Suffix)
		w.String(short(v.DisplayName, 32))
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
		or := func(s string) string {
			if s == "" {
				return "always"
			}
			return s
		}
		w.String(or(v.NameTag))
		w.String(or(v.Collision))
		color, ok := colorNumbers[v.Color]
		if !ok {
			color = -1
		}
		w.I8(color)
	}
	if v.Mode == 0 || v.Mode == 3 || v.Mode == 4 {
		w.VarInt(int32(len(v.Members)))
		for _, m := range v.Members {
			w.String(m)
		}
	}
}

// particleIDs are the particle numbers up to 1.12 by guilan name.
func particleIDs() map[string]int32 {
	return map[string]int32{
		"poof": 0, "explosion": 1, "explosion_emitter": 2, "firework": 3, "bubble": 4, "splash": 5, "fishing": 6,
		"underwater": 7, "crit": 9, "enchanted_hit": 10, "smoke": 11, "large_smoke": 12, "effect": 13,
		"instant_effect": 14, "entity_effect": 15, "ambient_entity_effect": 16, "witch": 17, "dripping_water": 18,
		"dripping_lava": 19, "angry_villager": 20, "happy_villager": 21, "mycelium": 22, "note": 23, "portal": 24,
		"enchant": 25, "flame": 26, "lava": 27, "cloud": 29, "dust": 30, "item_snowball": 31, "item_slime": 33,
		"heart": 34, "barrier": 35, "item": 36, "block": 37, "rain": 39, "elder_guardian": 41, "dragon_breath": 42,
		"end_rod": 43, "damage_indicator": 44, "sweep_attack": 45, "falling_dust": 46, "totem_of_undying": 47,
		"spit": 48,
	}
}

// maxDust bounds the packets one colored dust becomes.
const maxDust = 16

func effects(d *Dialect) {
	const s = p.StatePlay
	On(d, s, func(c *Codec, v *p.Sound) ([][]byte, error) {
		name := mcdata.Show(mcdata.SoundContent, c.rel.Protocol, strings.TrimPrefix(v.Name, "minecraft:"))
		if name == "" {
			return nil, nil
		}
		w := c.Packet("named_sound_effect")
		w.String(c.rel.d.SoundName(name))
		w.VarInt(v.Category)
		w.I32(int32(v.Pos.X * 8))
		w.I32(int32(v.Pos.Y * 8))
		w.I32(int32(v.Pos.Z * 8))
		w.F32(v.Volume)
		c.rel.d.WritePitch(w, v.Pitch)
		return One(w)
	})
	On(d, s, encodeParticles)
}

func encodeParticles(c *Codec, v *p.Particles) ([][]byte, error) {
	d := c.rel.d
	name := mcdata.Show(mcdata.ParticleContent, c.rel.Protocol, strings.TrimPrefix(v.Name, "minecraft:"))
	if name == "" { // nothing stands for it
		return nil, nil
	}
	id, ok := d.Particles[name]
	if !ok {
		name, id = "poof", d.Particles["poof"]
	}
	write := func(pos, offset p.Vec3, speed float32, count int32) []byte {
		w := c.Packet("world_particles")
		w.I32(id)
		w.Bool(v.Long)
		vec32(w, pos)
		vec32(w, offset)
		w.F32(speed)
		w.I32(count)
		switch name {
		case "item":
			item, damage := c.Item(v.Item.ID)
			w.VarInt(item)
			w.VarInt(int32(damage))
		case "block", "falling_dust":
			w.VarInt(d.BlockData(c.State(v.Block)))
		}
		return w.B
	}
	if name != "dust" {
		return [][]byte{write(v.Pos, v.Offset, v.Speed, v.Count)}, nil
	}
	// The color of dust is the offset of a single particle: spread them here.
	color := p.Vec3{X: max(float64(v.Color[0]), 0.001), Y: float64(v.Color[1]), Z: float64(v.Color[2])}
	out := make([][]byte, max(1, min(int(v.Count), maxDust)))
	for i := range out {
		at := v.Pos.Add(p.Vec3{X: rand.NormFloat64() * v.Offset.X, Y: rand.NormFloat64() * v.Offset.Y,
			Z: rand.NormFloat64() * v.Offset.Z})
		out[i] = write(at, color, 1, 0)
	}
	return out, nil
}
