package server

import (
	"encoding/binary"
	"math/rand/v2"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/world"
)

// How long each weather lasts in the cycle, in ticks, and how long rain takes
// to come and go.
const (
	clearMin, clearMax = 12000, 180000
	rainMin, rainMax   = 12000, 24000
	rainFade           = 100

	calmMin, calmMax   = 12000, 180000
	stormMin, stormMax = 3600, 15600
	// A chunk is struck about once in this many ticks of storm.
	strikeOdds = 100000
	boltTicks  = 20 // until the server removes what the client has not
)

// Weather is what the sky of a world does; Thunder is rain with a storm.
type Weather uint8

const (
	Clear Weather = iota
	Rain
	Thunder
)

type weather struct {
	raining bool
	left    int // ticks until the cycle turns; 0 before it starts
	level   int // 0 to rainFade
	until   int // ticks left of a timed SetWeather; 0 if it is not one

	thundering              bool
	thunderLeft, thunderLvl int
}

// Weather of the world, also while the rain is still coming.
func (w *World) Weather() Weather {
	switch {
	case !w.weather.raining:
		return Clear
	case w.weather.thundering:
		return Thunder
	}
	return Rain
}

// SetWeather changes the weather. With ticks, it lasts that long and then
// clears, even without Rules.WeatherCycle; without, it stays until the cycle
// turns it.
func (w *World) SetWeather(to Weather, ticks ...int) {
	s := &w.weather
	s.thundering = to == Thunder
	s.thunderLeft = stormDuration(s.thundering)
	w.setRain(to != Clear)
	s.until = 0
	if len(ticks) > 0 {
		s.until = max(ticks[0], 0)
	}
}

// Strike shows a lightning bolt, with its thunder, to the players who have the
// chunk. It sets nothing on fire and hurts nobody: that is the game's to do.
func (w *World) Strike(at protocol.Vec3) {
	if w.Manual {
		return
	}
	id := w.s.eid.Add(1)
	bolt := &protocol.SpawnEntity{EntityID: id, Type: mcdata.EntityID("lightning_bolt"), Loc: protocol.Location{Vec3: at}}
	binary.BigEndian.PutUint32(bolt.UUID[12:], uint32(id))
	k := world.Of(at.Block())
	var seen []*Player
	for _, p := range w.players {
		if p.hasChunk(k) {
			p.Send(bolt)
			seen = append(seen, p)
		}
	}
	if w.redstoneOn() {
		w.strikeRod(at.Add(protocol.Vec3{Y: -.5}).Block())
	}
	w.After(boltTicks, func() {
		for _, p := range seen {
			if p.World() == w {
				p.Send(&protocol.DestroyEntities{IDs: []int32{id}})
			}
		}
	})
}

// lightning strikes around the players during a storm.
func (w *World) lightning() {
	for _, p := range w.players {
		r := int32(p.viewDist)
		side := 2*r + 1
		// Shared chunks count once per player: close enough for a sight.
		if p.virtual || rand.IntN(strikeOdds*len(w.players)) >= int(side*side) {
			continue
		}
		x := (p.center.X-r+rand.Int32N(side))<<4 + rand.Int32N(16)
		z := (p.center.Z-r+rand.Int32N(side))<<4 + rand.Int32N(16)
		for y := int32(world.Height - 1); y >= 0; y-- {
			if w.Block(protocol.BlockPos{X: x, Y: y, Z: z}) != 0 {
				w.Strike(protocol.Vec3{X: float64(x) + .5, Y: float64(y + 1), Z: float64(z) + .5})
				break
			}
		}
	}
}

func stormDuration(on bool) int {
	if on {
		return stormMin + rand.IntN(stormMax-stormMin)
	}
	return calmMin + rand.IntN(calmMax-calmMin)
}

// setRain starts or stops the rain; the cycle goes on from there.
func (w *World) setRain(on bool) {
	change := w.weather.raining != on
	w.weather.raining = on
	w.weather.left = duration(on)
	if change && !w.Manual {
		reason := byte(protocol.GameStopRain)
		if on {
			reason = protocol.GameStartRain
		}
		// The client jumps to a level of its own on this: ours follows.
		w.Broadcast(&protocol.GameState{Reason: reason})
		w.Broadcast(w.rainLevel())
	}
}

func duration(raining bool) int {
	if raining {
		return rainMin + rand.IntN(rainMax-rainMin)
	}
	return clearMin + rand.IntN(clearMax-clearMin)
}

func (w *World) rainLevel() *protocol.GameState {
	return &protocol.GameState{Reason: protocol.GameRainLevel, Value: float32(w.weather.level) / rainFade}
}

func (w *World) thunderLevel() *protocol.GameState {
	return &protocol.GameState{Reason: protocol.GameThunderLevel, Value: float32(w.weather.thunderLvl) / rainFade}
}

func (w *World) tickWeather() {
	s := &w.weather
	switch {
	case s.until > 0: // a timed weather holds the cycle
		if s.until--; s.until == 0 {
			w.SetWeather(Clear)
		}
	case w.Rules.WeatherCycle:
		if s.left == 0 {
			s.left = duration(s.raining)
		}
		if s.left--; s.left == 0 {
			w.setRain(!s.raining)
		}
		if s.thunderLeft == 0 {
			s.thunderLeft = stormDuration(s.thundering)
		}
		// The storm's own clock: it shows when it falls within a rain.
		if s.thunderLeft--; s.thunderLeft == 0 {
			s.thundering = !s.thundering
		}
	}
	w.fade(&s.level, s.raining, w.rainLevel)
	w.fade(&s.thunderLvl, w.Weather() == Thunder, w.thunderLevel)
	if w.Weather() == Thunder && !w.Manual {
		w.lightning()
	}
}

// fade moves a level a tick towards on or off, telling the players as it goes.
func (w *World) fade(level *int, on bool, packet func() *protocol.GameState) {
	switch {
	case on && *level < rainFade:
		*level++
	case !on && *level > 0:
		*level--
	default:
		return
	}
	if !w.Manual && *level%5 == 0 {
		w.Broadcast(packet())
	}
}

// sendWeather tells a client that has just entered; it starts out clear.
func (p *Player) sendWeather() {
	w := p.Entity.world
	if w.weather.raining {
		p.Send(&protocol.GameState{Reason: protocol.GameStartRain})
	}
	if w.weather.level > 0 || w.weather.raining {
		p.Send(w.rainLevel())
		p.Send(w.thunderLevel())
	}
}
