package server

import (
	"crypto/rand"
	"reflect"
	"strings"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/world"
)

// Entity is anything visible in a world (players embed one). All methods
// belong to the world goroutine.
type Entity struct {
	id    int32
	uuid  protocol.UUID
	Type  int32 // 1.17 (or mcdata extended) entity type
	Kind  protocol.EntityKind
	Data  int32 // spawn data (projectile owner...)
	Value any   // free for the owner of the entity
	// Tick is the entity's own behaviour, run every tick after its physics.
	Tick func(*Entity)

	// Physics lets the server move the entity; nil leaves it to the game.
	Physics      *Physics
	Lifetime     int  // ticks until removed, 0 = forever
	Invulnerable bool // Damage does nothing
	// KeepPassengers stops riding players from dismounting by sneaking.
	KeepPassengers bool
	// VisibleTo, if set, chooses who sees the entity; see also Hide.
	VisibleTo func(*Player) bool

	// Events, on the world goroutine. All are optional. OnAttack and
	// OnInteract run after Hooks.Attack and Hooks.Interact unless cancelled;
	// OnInteract may run once for each hand.
	OnAttack   func(*InteractEvent)
	OnInteract func(*InteractEvent)
	// OnClick runs once per click with either button, main hand only; sweeps
	// do not count. It runs after OnAttack or OnInteract, unless cancelled.
	OnClick     func(*InteractEvent)
	OnDamage    func(*DamageEvent)
	OnDeath     func(e, source *Entity)    // source may be nil
	OnHitBlock  func(*Entity, world.Hit)   // needs Physics
	OnHitEntity func(e, target *Entity)    // needs a projectile
	OnTouch     func(e *Entity, p *Player) // every tick a player overlaps it
	OnRemove    func(*Entity)

	player *Player
	world  *World

	loc      protocol.Location
	vel      protocol.Vec3
	onGround bool
	meta     protocol.Metadata
	equip    [protocol.EquipCount]protocol.ItemStack

	metaDirty bool
	sent      protocol.Location // as known by viewers
	sentEquip [protocol.EquipCount]protocol.ItemStack

	health, maxHealth float32
	dead              bool
	deadFor, age      int
	nav               navigation
	againstWall       bool
	shooter, ignore   *Entity
	ignoreUntil       int
	stuck, pushed     bool
	stuckIn           protocol.BlockPos
	vehicle           *Entity
	riders            []*Entity
	hidden            map[int32]bool
	hologram          bool // shown as a text display where the client has it
	mannequin         *mannequin
}

// thrownItem is what the thrown entities show.
var thrownItem = map[string]string{"snowball": "snowball", "egg": "egg", "ender_pearl": "ender_pearl",
	"experience_bottle": "experience_bottle", "potion": "splash_potion", "splash_potion": "splash_potion",
	"lingering_potion": "lingering_potion", "fireball": "fire_charge", "small_fireball": "fire_charge",
	"eye_of_ender": "ender_eye", "ice_ball": "ice_ball"}

// NewEntity creates an entity of any type by name ("zombie", "arrow"); see
// mcdata.EntityNames. Unknown names panic: for external input use
// World.SpawnType. Versions that lack a type show a similar one, or nothing
// (see DOC/api/server.md).
func NewEntity(typ string, loc protocol.Location) *Entity {
	e := &Entity{Type: mcdata.EntityID(typ), loc: loc}
	rand.Read(e.uuid[:])
	e.uuid[6] = e.uuid[6]&0x0f | 0x40
	e.uuid[8] = e.uuid[8]&0x3f | 0x80
	if h, ok := mcdata.EntityHealth(e.Type); ok {
		e.Kind, e.health, e.maxHealth = protocol.KindLiving, h, h
		e.meta.Health = h
	}
	if it, ok := thrownItem[strings.TrimPrefix(typ, "minecraft:")]; ok {
		e.Kind, e.meta.Item = protocol.KindThrown, protocol.Stack(mcdata.ItemID(it), 1)
	}
	switch strings.TrimPrefix(typ, "minecraft:") {
	case "armor_stand":
		e.Kind = protocol.KindArmorStand
	case "item":
		e.Kind = protocol.KindItem
	case "arrow", "spectral_arrow", "trident":
		e.Kind = protocol.KindArrow
	case "fishing_bobber":
		e.Kind = protocol.KindFishingHook
	case "tnt":
		e.Kind = protocol.KindTNT
		e.meta.Fuse = 80
	}
	if wood, ok := boatWood(strings.TrimPrefix(typ, "minecraft:")); ok {
		e.Kind, e.meta.Wood = protocol.KindBoat, wood
	}
	return e
}

// boatWood splits the name of a boat of 1.21.2 on; "boat" and "chest_boat",
// of before, are oak.
func boatWood(typ string) (string, bool) {
	if typ == "boat" || typ == "chest_boat" {
		return "oak", true
	}
	for _, suffix := range []string{"_chest_boat", "_chest_raft", "_boat", "_raft"} {
		if wood, ok := strings.CutSuffix(typ, suffix); ok {
			return wood, true
		}
	}
	return "", false
}

// NewHologram is floating text: a text display for clients from 1.19.4 on, and
// an invisible armor stand with a name tag for older ones (and as far as the
// server is concerned: Type and Kind are the armor stand's). Change the text
// with SetText.
func NewHologram(pos protocol.Vec3, text protocol.Text) *Entity {
	e := NewEntity("armor_stand", protocol.Location{Vec3: pos})
	e.meta = protocol.Metadata{Flags: protocol.FlagInvisible, CustomName: &text, NameVisible: true,
		NoGravity: true, StandFlags: protocol.StandMarker | protocol.StandNoBaseplate}
	e.hologram = true
	return e
}

// SetText changes the text of a hologram, or the name tag of another entity.
func (e *Entity) SetText(text protocol.Text) {
	e.UpdateMeta(func(m *protocol.Metadata) { m.CustomName = &text })
}

// EntityID is the protocol entity ID (assigned by World.Spawn).
func (e *Entity) EntityID() int32 { return e.id }

// UUID of the entity; immutable.
func (e *Entity) UUID() protocol.UUID { return e.uuid }

// Player returns the player behind the entity, or nil.
func (e *Entity) Player() *Player { return e.player }

// Location of the entity.
func (e *Entity) Location() protocol.Location { return e.loc }

// SetPosition moves a non-player entity (use Player.Teleport for players).
func (e *Entity) SetPosition(l protocol.Location) {
	if e.player == nil {
		e.loc = l
	}
}

// Velocity last set, or current if the entity has Physics.
func (e *Entity) Velocity() protocol.Vec3 { return e.vel }

// OnGround as last reported.
func (e *Entity) OnGround() bool { return e.onGround }

// SetVelocity sends a velocity (blocks/tick), e.g. knockback.
func (e *Entity) SetVelocity(v protocol.Vec3) {
	e.vel = v
	e.pushed, e.stuck, e.onGround = true, false, false
	if e.nav.active {
		e.nav.pause = pushPause
	}
	if e.world == nil {
		return
	}
	pk := &protocol.EntityVelocity{EntityID: e.id, Velocity: v}
	e.world.SendViewers(e, pk)
	if p := e.player; p != nil {
		p.Send(pk)
		for _, h := range p.s.Hooks.Velocity {
			h(p, v)
		}
	}
}

// Meta returns a copy of the metadata.
func (e *Entity) Meta() protocol.Metadata { return e.meta }

// UpdateMeta changes metadata; viewers are told at the end of the tick.
func (e *Entity) UpdateMeta(f func(*protocol.Metadata)) {
	before := e.meta
	f(&e.meta)
	if !reflect.DeepEqual(before, e.meta) {
		e.metaDirty = true
	}
}

// SetEquipment of a non-player entity (players mirror their inventory).
func (e *Entity) SetEquipment(slot int, it protocol.ItemStack) {
	if e.player == nil && slot >= 0 && slot < protocol.EquipCount {
		e.equip[slot] = it
	}
}

// Size is the hitbox width and height.
func (e *Entity) Size() (w, h float64) {
	if e.player != nil {
		switch e.meta.Pose {
		case protocol.PoseSneaking:
			return 0.6, 1.5
		case protocol.PoseSwimming:
			return 0.6, 0.6
		}
		return 0.6, 1.8
	}
	if e.meta.StandFlags&protocol.StandMarker != 0 {
		return 0, 0
	}
	return mcdata.EntitySize(e.Type)
}

// Box is the hitbox at the current position.
func (e *Entity) Box() world.AABB {
	w, h := e.Size()
	return world.Box(e.loc.Vec3, w, h)
}

// Remove despawns a non-player entity.
func (e *Entity) Remove() {
	if e.world != nil && e.player == nil {
		e.world.despawn(e)
	}
}

func (e *Entity) living() bool {
	return e.Kind == protocol.KindLiving || e.Kind == protocol.KindArmorStand
}

func (e *Entity) equipmentPacket(all bool) *protocol.EntityEquipment {
	pk := &protocol.EntityEquipment{EntityID: e.id}
	for i := range e.equip {
		if all && !e.equip[i].Empty() || !all && !reflect.DeepEqual(e.equip[i], e.sentEquip[i]) {
			pk.Items = append(pk.Items, protocol.EquipmentItem{Slot: i, Item: e.equip[i]})
		}
	}
	return pk
}

// World the entity is in, nil once removed.
func (e *Entity) World() *World { return e.world }
