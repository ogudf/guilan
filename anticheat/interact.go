package anticheat

import (
	"time"

	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/world"
)

type interactState struct {
	places, breaks, clicks, uses []time.Time
	digPos                       protocol.BlockPos
	digStart                     time.Time
	digNeed                      time.Duration
	digDebt                      time.Duration
	mined                        map[protocol.BlockPos]time.Time
}

// minedGrace is how long a block the player mined stays out of their way: the
// game may put something solid there (an ore that turns into bedrock) before
// the client hears of it, while it is already digging what was behind.
const minedGrace = time.Second

// remember records a mined block and forgets the old ones.
func (s *interactState) remember(now time.Time, pos protocol.BlockPos) {
	if s.mined == nil {
		s.mined = map[protocol.BlockPos]time.Time{}
	}
	for b, at := range s.mined {
		if now.Sub(at) > minedGrace {
			delete(s.mined, b)
		}
	}
	s.mined[pos] = now
}

// seeThrough is the world as the client may still have it: rays go through the
// blocks it has just mined.
type seeThrough struct {
	World
	mined  map[protocol.BlockPos]time.Time
	now    time.Time
	target protocol.BlockPos // never seen through: it may have come back
}

func (w seeThrough) Raycast(from, dir protocol.Vec3, maxDist float64) (world.Hit, bool) {
	dir = dir.Normalize()
	gone := 0.0
	for {
		hit, ok := w.World.Raycast(from, dir, maxDist-gone)
		if !ok {
			return hit, false
		}
		if at, mined := w.mined[hit.Pos]; !mined || hit.Pos == w.target || w.now.Sub(at) > minedGrace {
			hit.Distance += gone
			return hit, true
		}
		// Go on from the far side of the mined cell.
		d := hit.Distance + 0.01
		for d < maxDist-gone && from.Add(dir.Mul(d)).Block() == hit.Pos {
			d += 0.01
		}
		from, gone = from.Add(dir.Mul(d)), gone+d
		if gone >= maxDist {
			return world.Hit{}, false
		}
	}
}

// count keeps a sliding window of events and returns its size.
func count(events *[]time.Time, now time.Time, window time.Duration) int {
	e := append(*events, now)
	for len(e) > 0 && (now.Sub(e[0]) > window || len(e) > 256) {
		e = e[1:]
	}
	*events = e
	return len(e)
}

// boxDistance is from eye to the unit block at b.
func boxDistance(eye protocol.Vec3, b protocol.BlockPos) float64 {
	x, y, z := float64(b.X), float64(b.Y), float64(b.Z)
	return eye.Distance(protocol.Vec3{X: clamp(eye.X, x, x+1), Y: clamp(eye.Y, y, y+1), Z: clamp(eye.Z, z, z+1)})
}

// Place validates a PlayerPlace (also the use of a block, such as opening a
// chest) against block face of pos. look is the view direction.
func (p *Player) Place(now time.Time, w World, eye, look protocol.Vec3, pos protocol.BlockPos, face protocol.Face) Action {
	p.mu.Lock()
	defer p.unlock()
	c := p.cfg()
	if !c.Enabled {
		return OK
	}
	fail := func(d string) Action { return max(Correct, p.flag(c, now, Place, 1, d)) }
	switch {
	case w.Block(pos) == 0:
		return fail("apoiado no ar")
	case boxDistance(eye, pos) > c.MaxBlockReach:
		return fail("longe demais")
	case !faceVisible(eye, pos, face):
		return fail("face invisível")
	case !aimed(eye, look, pos):
		return fail("sem olhar para o bloco")
	case !visible(w, eye, pos, face):
		return fail("através de parede")
	}
	// Right click hold is 5/s; a 3 s window absorbs lag bursts.
	if count(&p.world.places, now, 3*time.Second) > 48 {
		return fail("colocando rápido demais")
	}
	return OK
}

func faceVisible(eye protocol.Vec3, b protocol.BlockPos, f protocol.Face) bool {
	const s = 0.3 // movement not yet received
	x, y, z := float64(b.X), float64(b.Y), float64(b.Z)
	// Partial blocks have faces inside the cell, so the whole cell side counts.
	switch f {
	case protocol.FaceBottom:
		return eye.Y < y+1+s
	case protocol.FaceTop:
		return eye.Y > y-s
	case protocol.FaceNorth:
		return eye.Z < z+s
	case protocol.FaceSouth:
		return eye.Z > z+1-s
	case protocol.FaceWest:
		return eye.X < x+s
	case protocol.FaceEast:
		return eye.X > x+1-s
	}
	return false
}

// DigStart records the start of mining; need is the vanilla break time with
// the held tool (0 for instant). look is the view direction.
func (p *Player) DigStart(now time.Time, w World, eye, look protocol.Vec3, pos protocol.BlockPos, need time.Duration) Action {
	p.mu.Lock()
	defer p.unlock()
	c, s := p.cfg(), &p.world
	p.combat.digging = need > 0
	s.digPos, s.digStart, s.digNeed = pos, now, need
	if !c.Enabled {
		return OK
	}
	why := ""
	switch {
	case boxDistance(eye, pos) > c.MaxBlockReach:
		why = "longe demais"
	case !aimed(eye, look, pos):
		why = "sem olhar para o bloco"
	case !visible(seeThrough{w, s.mined, now, pos}, eye, pos, allFaces...):
		why = "bloco fora de vista"
	}
	if why != "" {
		s.digStart = time.Time{}
		return max(Correct, p.flag(c, now, Break, 1, why))
	}
	if need <= 50*time.Millisecond {
		return p.broke(c, now, pos)
	}
	return OK
}

// DigCancel ends mining without breaking.
func (p *Player) DigCancel() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.combat.digging, p.world.digStart = false, time.Time{}
}

// DigFinish validates a finished block; restore it unless OK. The crosshair has
// to be on the block itself: DigStart cannot demand that, because the client
// sends it before the rotation of the same tick, but by the end of the mining
// the rotation has arrived.
func (p *Player) DigFinish(now time.Time, w World, eye, look protocol.Vec3, pos protocol.BlockPos) Action {
	p.mu.Lock()
	defer p.unlock()
	c, s := p.cfg(), &p.world
	p.combat.digging = false
	if !c.Enabled {
		return OK
	}
	if s.digStart.IsZero() || pos != s.digPos {
		return max(Correct, p.flag(c, now, Break, 1, "quebra sem início"))
	}
	if !crosshair(seeThrough{w, s.mined, now, pos}, eye, look, pos) {
		s.digStart = time.Time{}
		return max(Correct, p.flag(c, now, Break, 1, "mira em outro bloco"))
	}
	// A debt, so that one pair of packets squeezed by lag is forgiven.
	s.digDebt = max(0, s.digDebt+s.digNeed*4/5-now.Sub(s.digStart))
	s.digStart = time.Time{}
	if s.digDebt > 500*time.Millisecond {
		s.digDebt = 500 * time.Millisecond
		return max(Correct, p.flag(c, now, Break, 1, "quebra rápida"))
	}
	return p.broke(c, now, pos)
}

func (p *Player) broke(c Config, now time.Time, pos protocol.BlockPos) Action {
	if count(&p.world.breaks, now, time.Second) > 30 {
		return max(Correct, p.flag(c, now, Break, 1, "blocos demais"))
	}
	p.world.remember(now, pos)
	return OK
}

// Use validates a right click with the held item; drop it unless OK.
func (p *Player) Use(now time.Time) Action {
	p.mu.Lock()
	defer p.unlock()
	c := p.cfg()
	// Holding the button uses 5 times a second.
	if !c.Enabled || count(&p.world.uses, now, time.Second) <= 18 {
		return OK
	}
	return max(Correct, p.flag(c, now, Place, 1, "usando itens rápido demais"))
}

// Click validates an inventory click; resend the window unless OK.
func (p *Player) Click(now time.Time, click *protocol.ClickWindow) Action {
	p.mu.Lock()
	defer p.unlock()
	c, m := p.cfg(), &p.move
	if !c.Enabled || click.Mode == 5 { // dragging sends many at once
		return OK
	}
	// Opening a screen releases the keys, so no one keeps walking with it open.
	if m.walking >= walkTicks && now.Sub(m.walkedAt) < 200*time.Millisecond {
		return max(Correct, p.flag(c, now, Inventory, 1, "clique andando"))
	}
	if count(&p.world.clicks, now, time.Second) > 20 {
		return max(Correct, p.flag(c, now, Inventory, 1, "cliques rápidos demais"))
	}
	return OK
}
