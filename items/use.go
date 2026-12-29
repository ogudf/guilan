package items

import (
	"math"

	"github.com/ogudf/guilan/protocol"
)

// Action is what right clicking with an item does.
type Action uint8

// Actions.
const (
	UseNone    Action = iota
	UseEat            // hold Ticks, then apply ConsumeEffects
	UseDrink          // same
	UseBow            // hold, on release ArrowShot
	UseCharge         // crossbow: hold Ticks to load; next click shoots ArrowShot
	UseBlock          // shield, active after Ticks
	UseThrow          // launch Projectile
	UseTrident        // hold Ticks, release TridentThrow
	UseFish           // cast, then reel in with HookPull
	UsePlace          // PlaceBlock
	UseBucket         // Fluids.Pour or Fill
	UseBoost          // firework while gliding: Boost
	UseCrystal        // end crystal on obsidian
	UseIgnite         // flint and steel, fire charge: Ignite
)

// Use describes the right click of a stack.
type Use struct {
	Action        Action
	Ticks         int
	Cooldown      int // ticks
	Consumes      bool
	Remainder     string
	Projectile    ProjectileKind
	ClearsEffects bool // milk
	ClearsPoison  bool // honey
}

// UseOf returns the right click behavior of a stack.
func UseOf(it protocol.ItemStack) Use {
	n := Name(it)
	if f := foods[n]; f != nil {
		u := Use{Action: UseEat, Ticks: f.Ticks, Consumes: true, Remainder: f.Remainder}
		if n == "honey_bottle" {
			u.Action, u.ClearsPoison = UseDrink, true
		}
		if n == "chorus_fruit" {
			u.Cooldown = tps
		}
		return u
	}
	throw := func(p ProjectileKind, cooldown int) Use {
		return Use{Action: UseThrow, Projectile: p, Cooldown: cooldown, Consumes: true}
	}
	switch n {
	case "potion":
		return Use{Action: UseDrink, Ticks: 32, Consumes: true, Remainder: "glass_bottle"}
	case "milk_bucket":
		return Use{Action: UseDrink, Ticks: 32, Consumes: true, Remainder: "bucket", ClearsEffects: true}
	case "bow":
		return Use{Action: UseBow}
	case "crossbow":
		return Use{Action: UseCharge, Ticks: 25 - 5*Level(it, "quick_charge")}
	case "shield":
		return Use{Action: UseBlock, Ticks: 5}
	case "trident":
		return Use{Action: UseTrident, Ticks: 10, Projectile: ProjTrident}
	case "snowball":
		return throw(ProjSnowball, 0)
	case "egg":
		return throw(ProjEgg, 0)
	case "ender_pearl":
		return throw(ProjPearl, tps)
	case "splash_potion", "lingering_potion":
		return throw(ProjPotion, 0)
	case "wind_charge":
		return throw(ProjWind, tps/2)
	case "ice_ball":
		return throw(ProjIceBall, 0)
	case "fire_charge": // same as flint and steel, one use
		return Use{Action: UseIgnite, Consumes: true}
	case "fishing_rod":
		return Use{Action: UseFish}
	case "firework_rocket":
		return Use{Action: UseBoost, Consumes: true}
	case "bucket", "water_bucket", "lava_bucket", "powder_snow_bucket":
		return Use{Action: UseBucket}
	case "end_crystal":
		return Use{Action: UseCrystal, Consumes: true}
	case "flint_and_steel":
		return Use{Action: UseIgnite}
	}
	if i, ok := Get(it.ID); ok && !it.Empty() && i.Kind == Block {
		return Use{Action: UsePlace, Consumes: true}
	}
	return Use{}
}

// ProjectileKind identifies a flying thing.
type ProjectileKind uint8

// Projectiles.
const (
	ProjNone ProjectileKind = iota
	ProjArrow
	ProjSnowball
	ProjEgg
	ProjPearl
	ProjPotion
	ProjTrident
	ProjWind
	ProjIceBall
)

// ProjectileStats are the flight and hit values.
type ProjectileStats struct {
	Entity        string
	Speed         float64 // blocks/tick at launch
	Gravity, Drag float64 // per tick
	Damage        float64
	Pitch         float32 // added to the launch pitch
}

var projectiles = map[ProjectileKind]ProjectileStats{
	ProjArrow:    {"arrow", 3, .05, .99, 2, 0},
	ProjSnowball: {"snowball", 1.5, .03, .99, 0, 0},
	ProjEgg:      {"egg", 1.5, .03, .99, 0, 0},
	ProjPearl:    {"ender_pearl", 1.5, .03, .99, 0, 0},
	ProjPotion:   {"potion", .5, .05, .99, 0, -20},
	ProjTrident:  {"trident", 2.5, .05, .99, 8, 0},
	ProjWind:     {"wind_charge", 1.5, 0, 1, 1, 0},
	ProjIceBall:  {"ice_ball", 1.5, .03, .99, 1, 0},
}

// Projectile returns the stats of a kind.
func Projectile(k ProjectileKind) ProjectileStats { return projectiles[k] }

// Step advances a projectile one tick.
func (s ProjectileStats) Step(pos, vel protocol.Vec3) (protocol.Vec3, protocol.Vec3) {
	pos = pos.Add(vel)
	vel = vel.Mul(s.Drag)
	vel.Y -= s.Gravity
	return pos, vel
}

// Other projectile effects.
const (
	PearlDamage     = 5.0
	SnowballKnock   = .4
	IceFreezeTicks  = 100
	WindBurstRadius = 2.4
)

// IceBallHit is the damage and knockback of an ice ball at speed (§24).
func IceBallHit(speed float64) (damage, knock float64) {
	return 1 + 2*max(0, speed), .3 + .3*max(0, speed)
}

// Chicks is how many chicks a thrown egg spawns, roll in [0,1).
func Chicks(roll float64) int {
	switch {
	case roll < 1.0/256:
		return 4
	case roll < 1.0/8:
		return 1
	}
	return 0
}

// HookPull is the velocity added to an entity reeled in by its owner.
func HookPull(owner, target protocol.Vec3) protocol.Vec3 {
	d := owner.Sub(target)
	v := d.Mul(.1)
	v.Y += math.Sqrt(d.Len()) * .08
	return v
}

// Shot is one arrow leaving a bow or crossbow.
type Shot struct {
	Speed     float64
	Damage    float64 // per block/tick of speed: hit = ceil(speed*Damage)
	Critical  bool    // full draw: add 0..damage/2+1
	Punch     int
	FireTicks int
	Pierce    int
	Effects   []Effect
	KeepArrow bool      // infinity
	Rocket    bool      // fired a firework; without stars it deals no damage
	Yaws      []float64 // offsets in degrees, one arrow each
}

// HitDamage is the damage of the arrow hitting at speed, before armor.
func (s Shot) HitDamage(speed float64) float64 { return math.Ceil(speed * s.Damage) }

// BowPower is the draw strength (0..1) after holding for ticks.
func BowPower(ticks int) float64 {
	f := float64(ticks) / 20
	return min(1, (f*f+2*f)/3)
}

// ArrowShot is the shot of a bow held for ticks, or of a loaded crossbow
// (ticks ignored). It fails for a weak draw or another item.
func ArrowShot(weapon, ammo protocol.ItemStack, ticks int) (Shot, bool) {
	s := Shot{Damage: 2, Yaws: []float64{0}, Effects: PotionEffects(ammo)}
	if Name(ammo) == "spectral_arrow" {
		s.Effects = []Effect{{"glowing", 1, 10 * tps}}
	}
	switch Name(weapon) {
	case "bow":
		p := BowPower(ticks)
		if p < .1 {
			return Shot{}, false
		}
		s.Speed, s.Critical = 3*p, p >= 1
		if l := Level(weapon, "power"); l > 0 {
			s.Damage += .5*float64(l) + .5
		}
		s.Punch = Level(weapon, "punch")
		s.FireTicks = 100 * Level(weapon, "flame")
		s.KeepArrow = Level(weapon, "infinity") > 0 && Name(ammo) == "arrow"
	case "crossbow":
		s.Speed, s.Critical = 3.15, true
		if Name(ammo) == "firework_rocket" {
			s.Speed, s.Rocket, s.Damage = 1.6, true, 0
		}
		s.Pierce = Level(weapon, "piercing")
		if Level(weapon, "multishot") > 0 {
			s.Yaws = []float64{-10, 0, 10}
		}
	default:
		return Shot{}, false
	}
	return s, true
}

// Trident is a release of a held trident.
type Trident struct {
	Loyalty   int     // returns to the owner when > 0
	Riptide   float64 // if > 0 the thrower is launched instead (needs water)
	Lightning bool    // channeling, in a thunderstorm
}

// TridentThrow is the throw of a trident held for ticks. Riptide fails out of
// water.
func TridentThrow(it protocol.ItemStack, ticks int, inWater bool) (Trident, bool) {
	if ticks < 10 {
		return Trident{}, false
	}
	t := Trident{Loyalty: Level(it, "loyalty"), Lightning: Level(it, "channeling") > 0}
	if l := Level(it, "riptide"); l > 0 {
		if !inWater {
			return Trident{}, false
		}
		t.Riptide = 3 * float64(1+l) / 4
	}
	return t, true
}

// GlideStep is one tick of elytra flight along the unit vector look.
func GlideStep(vel, look protocol.Vec3, pitch float32) protocol.Vec3 {
	rad := float64(pitch) * math.Pi / 180
	h := math.Hypot(look.X, look.Z)
	speed := math.Hypot(vel.X, vel.Z)
	lift := math.Cos(rad) * math.Cos(rad)
	vel.Y += -.08 + lift*.06
	if h > 0 {
		if vel.Y < 0 {
			k := vel.Y * -.1 * lift
			vel.X, vel.Y, vel.Z = vel.X+look.X*k/h, vel.Y+k, vel.Z+look.Z*k/h
		}
		if rad < 0 {
			k := speed * -math.Sin(rad) * .04
			vel.X, vel.Y, vel.Z = vel.X-look.X*k/h, vel.Y+k*3.2, vel.Z-look.Z*k/h
		}
		vel.X += (look.X/h*speed - vel.X) * .1
		vel.Z += (look.Z/h*speed - vel.Z) * .1
	}
	return protocol.Vec3{X: vel.X * .99, Y: vel.Y * .98, Z: vel.Z * .99}
}

// Boost is one tick of a firework pushing a glider.
func Boost(vel, look protocol.Vec3) protocol.Vec3 {
	return vel.Add(look.Mul(.1)).Add(look.Mul(1.5).Sub(vel).Mul(.5))
}

// WindBurst is the knockback strength of a wind charge at dist.
func WindBurst(dist float64) float64 { return max(0, 1-dist/(WindBurstRadius*2)) * 1.2 }

// Totem is what a totem of undying held in a hand does on death: health
// becomes 1 and all effects are replaced by these.
func Totem() []Effect {
	return []Effect{{"regeneration", 2, 45 * tps}, {"absorption", 2, 5 * tps}, {"fire_resistance", 1, 40 * tps}}
}
