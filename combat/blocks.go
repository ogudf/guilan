package combat

import (
	"math"
	"math/rand/v2"
	"strings"

	"github.com/ogudf/guilan/items"
	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
)

// What blocks do to the living, with vanilla's numbers. Damage repeats as often
// as the moments without damage after a hit allow: every half second.

const (
	fireBurn   = 8 * server.TickRate
	maxAir     = 15 * server.TickRate
	drownEvery = server.TickRate // once out of air
	freezeHit  = 2 * server.TickRate
)

var (
	fireProof   = set("blaze ghast magma_cube zombified_piglin wither_skeleton strider wither zoglin ender_dragon warden")
	waterProof  = set("zombie husk drowned zombie_villager skeleton stray wither_skeleton bogged zombified_piglin zoglin skeleton_horse zombie_horse phantom wither iron_golem squid glow_squid cod salmon tropical_fish pufferfish guardian elder_guardian axolotl turtle frog tadpole dolphin")
	coldProof   = set("stray polar_bear snow_golem wither")
	thornProof  = set("fox bee")
	clearBlocks = []string{"glass", "leaves", "piston", "ice"}
)

func set(names string) map[string]bool {
	m := map[string]bool{}
	for _, n := range strings.Fields(names) {
		m[n] = true
	}
	return m
}

// contact is what one block is about to do.
type contact = server.BlockContactEvent

// touch runs the blocks around every living entity of w.
func (c *Manager) touch(w *server.World, now int64) {
	for _, e := range w.Entities() {
		if !e.Alive() || !e.Living() || e.Kind == protocol.KindArmorStand || e.Invulnerable || e.MaxHealth() <= 0 {
			continue
		}
		p := e.Player()
		if p != nil && (p.GameMode() == protocol.Creative || p.GameMode() == protocol.Spectator || p.Restricted() || p.Health() <= 0) {
			if s := c.peek(w, e); s != nil {
				s.spent, s.frozen = 0, 0
			}
			continue
		}
		c.touching(w, e, now)
	}
}

// cells calls fn for each block the box of width wide, from low to high, is in.
func cells(at protocol.Vec3, wide, low, high float64, fn func(protocol.BlockPos)) {
	const eps = 1e-4
	r := wide/2 - eps
	from := protocol.Vec3{X: at.X - r, Y: at.Y + low, Z: at.Z - r}.Block()
	to := protocol.Vec3{X: at.X + r, Y: at.Y + high, Z: at.Z + r}.Block()
	for y := from.Y; y <= to.Y; y++ {
		for x := from.X; x <= to.X; x++ {
			for z := from.Z; z <= to.Z; z++ {
				fn(protocol.BlockPos{X: x, Y: y, Z: z})
			}
		}
	}
}

func isWater(state uint16) bool {
	switch mcdata.BlockName(state) {
	case "water", "bubble_column", "kelp", "kelp_plant", "seagrass", "tall_seagrass":
		return true
	}
	return mcdata.Property(state, "waterlogged") == "true"
}

// wet reports water around the entity, which puts fire out.
func wet(w *server.World, e *server.Entity) (yes bool) {
	wide, high := e.Size()
	cells(e.Location().Vec3, wide, 1e-4, high-1e-4, func(at protocol.BlockPos) {
		b := w.Block(at)
		yes = yes || mcdata.BlockName(b) == "water_cauldron" || isWater(b) && mcdata.Property(b, "waterlogged") != "true"
	})
	return yes
}

// suffocates reports a full block that can't be seen through.
func suffocates(state uint16) bool {
	boxes := mcdata.Collision(state)
	if len(boxes) != 1 || boxes[0] != (mcdata.Box{MaxX: 1, MaxY: 1, MaxZ: 1}) {
		return false
	}
	name := mcdata.BlockName(state)
	for _, n := range clearBlocks {
		if strings.Contains(name, n) {
			return false
		}
	}
	return true
}

func (c *Manager) touching(w *server.World, e *server.Entity, now int64) {
	p, at, name := e.Player(), e.Location().Vec3, e.TypeName()
	wide, high := e.Size()
	s := c.state(w, e)
	moved := math.Hypot(at.X-s.at.X, at.Z-s.at.Z) >= 0.003
	s.at = at

	// Only the strongest hurts: the moments without damage would swallow the rest.
	var hurt, rose *contact
	add := func(pos protocol.BlockPos, damage float32, kind items.DamageSource, fire int) {
		if (kind == items.DamageFire && fireProof[name]) || hurt != nil && hurt.Damage >= damage {
			return
		}
		hurt = &contact{Entity: e, Pos: pos, State: w.Block(pos), Damage: damage, Kind: kind, Fire: fire}
	}

	powder := protocol.BlockPos{}
	inPowder := false
	cells(at, wide, 1e-4, high-1e-4, func(pos protocol.BlockPos) {
		b := w.Block(pos)
		switch mcdata.BlockName(b) {
		case "fire":
			add(pos, 1, items.DamageFire, fireBurn)
		case "soul_fire":
			add(pos, 2, items.DamageFire, fireBurn)
		case "lava", "lava_cauldron":
			add(pos, items.LavaDamage, items.DamageFire, items.LavaBurnTicks)
		case "campfire":
			if mcdata.Property(b, "lit") == "true" {
				add(pos, 1, items.DamageFire, 0)
			}
		case "soul_campfire":
			if mcdata.Property(b, "lit") == "true" {
				add(pos, 2, items.DamageFire, 0)
			}
		case "cactus":
			add(pos, 1, items.DamageContact, 0)
		case "sweet_berry_bush":
			if moved && !thornProof[name] && mcdata.Property(b, "age") != "0" {
				add(pos, 1, items.DamageContact, 0)
			}
		case "wither_rose":
			// Renewing it every tick would never let it hurt.
			if p != nil {
				if _, on := p.Effect("wither"); !on {
					rose = &contact{Entity: e, Pos: pos, State: b, Effect: "wither", Ticks: 2 * server.TickRate}
				}
			}
		case "powder_snow":
			powder, inPowder = pos, true
		}
	})

	boots := e.Equipment(protocol.EquipFeet)
	if e.OnGround() && !(p != nil && p.Sneaking()) && items.Level(boots, "frost_walker") == 0 {
		cells(at, wide, -0.2, -0.2, func(pos protocol.BlockPos) {
			if mcdata.BlockName(w.Block(pos)) == "magma_block" {
				add(pos, 1, items.DamageFire, 0)
			}
		})
	}

	if inPowder && !coldProof[name] && !wearsLeather(e) {
		s.frozen = min(items.FreezeAfter, s.frozen+1)
	} else {
		s.frozen = max(0, s.frozen-2)
	}
	if inPowder && s.frozen >= items.FreezeAfter && now%freezeHit == 0 {
		add(powder, items.FreezeDamage, items.DamageFreeze, 0)
	}

	eye := e.Eye()
	head := eye.Block()
	b := w.Block(head)
	if suffocates(b) {
		add(head, 1, items.DamageSuffocation, 0)
	}
	if isWater(b) && mcdata.BlockName(b) != "bubble_column" && !waterProof[name] && !breathes(p) {
		air := maxAir
		helmet := e.Equipment(protocol.EquipHead)
		if items.Name(helmet) == "turtle_helmet" {
			air += items.TurtleHelmetAir
		}
		// Respiration sometimes spares a tick of air.
		if r := items.Level(helmet, "respiration"); r == 0 || rand.IntN(r+1) == 0 {
			s.spent++
		}
		if s.spent >= air+drownEvery {
			s.spent = air
			add(head, 2, items.DamageDrown, 0)
		}
	} else {
		s.spent = max(0, s.spent-4)
	}

	if rose != nil && c.allowed(rose) {
		p.AddEffect(rose.Effect, rose.Amplifier, rose.Ticks, true)
	}
	if hurt == nil || hurt.Damage > 0 && now < s.immune || !c.allowed(hurt) {
		return
	}
	if p != nil && hurt.Effect != "" {
		p.AddEffect(hurt.Effect, hurt.Amplifier, hurt.Ticks, true)
	}
	if hurt.Damage > 0 {
		c.Hurt(e, Hit{Amount: float64(hurt.Damage), Kind: hurt.Kind, From: at, Fire: hurt.Fire})
	} else {
		c.Ignite(e, hurt.Fire)
	}
}

// allowed asks the hooks about a contact.
func (c *Manager) allowed(ev *contact) bool {
	on := c.s.Hooks.BlockContact.Run(func(fn func(*contact) bool) bool { return fn(ev) })
	return on && !ev.Cancelled
}

func breathes(p *server.Player) bool {
	if p == nil {
		return false
	}
	_, water := p.TriggerEffect("water_breathing", 0)
	_, conduit := p.TriggerEffect("conduit_power", 0)
	return water || conduit
}

// wearsLeather reports armor that keeps the cold out.
func wearsLeather(e *server.Entity) bool {
	for _, it := range armor(e) {
		if strings.HasPrefix(items.Name(it), "leather_") {
			return true
		}
	}
	return false
}

// cushion is what is left of a fall on the block landed on.
func cushion(p *server.Player, at protocol.Vec3, damage float64) float64 {
	at.Y -= 0.2
	switch n := mcdata.BlockName(p.World().Block(at.Block())); {
	case n == "slime_block" && !p.Sneaking():
		return 0
	case n == "hay_block" || n == "honey_block":
		return damage * 0.2
	case strings.HasSuffix(n, "_bed"):
		return damage * 0.5
	}
	return damage
}
