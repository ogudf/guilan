package server

import "github.com/ogudf/guilan/protocol"

// Rules are a world's limits. The zero value keeps the server's defaults.
type Rules struct {
	// Void is the height below which a player has fallen out; 0 means -64.
	Void float64
	// OnVoid, if set, decides what happens then; otherwise the player returns
	// to the world spawn.
	OnVoid func(*Player)
	// Protected refuses breaking and placing blocks, also in creative.
	Protected bool
	// Regen heals half a heart every Regen ticks; 0 never does.
	Regen int
	// NoNaturalRegen stops a full hunger bar from healing.
	NoNaturalRegen bool
	// Starvation is how far an empty hunger bar drains health.
	Starvation Starvation
	// FullBright sends every chunk fully lit instead of computing its light.
	// Chunks already sent keep what they had.
	FullBright bool
	// DayCycle moves the sun (default: it stands still); World.SetTime moves
	// it either way.
	DayCycle bool
	// WeatherCycle lets the weather change by itself (default: it does not);
	// World.SetWeather changes it either way.
	WeatherCycle bool
}

func (p *Player) protected() bool { return p.Entity.world.Rules.Protected }

// checkVoid handles a player below the world; true if it was moved away.
func (p *Player) checkVoid() bool {
	w := p.Entity.world
	low := w.Rules.Void
	if low == 0 {
		low = -64
	}
	if p.loc.Y >= low || len(w.moves) > 0 {
		return false
	}
	if f := w.Rules.OnVoid; f != nil {
		before := p.loc
		f(p)
		return p.loc != before || len(w.moves) > 0
	}
	p.Teleport(nil, w.Blocks.Spawn)
	return true
}

func (p *Player) tickRules() {
	if n := p.Entity.world.Rules.Regen; n > 0 && p.ticks%n == 0 && p.health > 0 && p.health < 20 && p.GameMode() != protocol.Spectator {
		p.SetHealth(p.health + 1)
	}
}
