package edit

import (
	"fmt"
	"strings"

	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/world"
)

// "Mundo Próprio": a builder may work on a copy of a world that nobody else
// sees, and later apply his changes to the normal one or throw them away.

// privatePrefix starts the names of the copies.
const privatePrefix = "guilan:p_"

type privateKey struct {
	owner protocol.UUID
	base  string // short name of the normal world
}

// private is a copy of one builder. base is the content the copy started from
// (or last applied): only what differs from it is the builder's work. It is used
// only on the goroutine of w, or by the job applying it while applying is set.
type private struct {
	w        *server.World
	base     *world.World
	applying bool // guarded by Manager.mu
}

func isPrivate(w *server.World) bool { return w != nil && strings.HasPrefix(w.Name(), privatePrefix) }

// privateOf is the copy of p for the world he is in or copied.
func (m *Manager) privateOf(p *server.Player, w *server.World) (privateKey, *private) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for k, c := range m.privates {
		if k.owner == p.ID() && c.w == w {
			return k, c
		}
	}
	k := privateKey{p.ID(), strings.TrimPrefix(w.Name(), customPrefix)}
	if w == m.srv.DefaultWorld() {
		k.base = spawnName
	}
	return k, m.privates[k]
}

// ruleName is the world name block rules use: a copy follows its normal world.
func (m *Manager) ruleName(w *server.World) string {
	if !isPrivate(w) {
		return w.Name()
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for k, c := range m.privates {
		if c.w == w {
			if k.base == spawnName {
				return m.srv.DefaultWorld().Name()
			}
			return customPrefix + k.base
		}
	}
	return w.Name()
}

// home is the normal world of a copy, or the default one.
func (m *Manager) home(p *server.Player, w *server.World) *server.World {
	k, _ := m.privateOf(p, w)
	if base := m.find(k.base); base != nil {
		return base
	}
	return m.srv.DefaultWorld()
}

// switchTo moves a builder between a world and its copy, staying in build mode.
// World goroutine of p.
func (m *Manager) switchTo(p *server.Player, s *session, target *server.World) {
	cur := p.World()
	s.menu.Close(p)
	m.draw(p, s, nil)
	m.mu.Lock()
	s.pending, s.switching = nil, target
	if s.world == cur {
		s.world = target
	}
	m.mu.Unlock()
	p.Teleport(target, p.Location())
}

// enterPrivate takes p to his copy of the world he is in, making it if needed.
func (m *Manager) enterPrivate(p *server.Player, s *session) {
	w := p.World()
	if isPrivate(w) || !m.Editable(w) {
		return
	}
	k, c := m.privateOf(p, w)
	if c == nil {
		blocks := w.Blocks.Clone()
		blocks.Spawn = p.Location()
		base := blocks.Clone()
		m.mu.Lock()
		m.copies++
		name := fmt.Sprintf("%s%d", privatePrefix, m.copies)
		m.mu.Unlock()
		own, err := m.srv.NewWorld(name, blocks)
		if err != nil {
			p.Message(red(err.Error()))
			return
		}
		c = &private{w: own, base: base}
		m.mu.Lock()
		m.privates[k] = c
		m.mu.Unlock()
	}
	m.switchTo(p, s, c.w)
	p.Message(green("Mundo Próprio ligado: só você vê o que fizer aqui."))
}

func (m *Manager) leavePrivate(p *server.Player, s *session) {
	if w := p.World(); isPrivate(w) {
		m.switchTo(p, s, m.home(p, w))
		p.Message(green("Mundo Próprio desligado. A sua cópia continua guardada."))
	}
}

type sectionPair struct{ mine, base *protocol.ChunkSection }

// merge is the source that writes the builder's changes on the normal world.
type merge struct {
	keys  []pos
	pairs map[pos]sectionPair
	i     int
}

func (s *merge) total() int64 { return int64(len(s.keys)) }

func (s *merge) next(n int) (out []*task, _ error) {
	for ; s.i < len(s.keys) && len(out) < n; s.i++ {
		pair := s.pairs[s.keys[s.i]]
		out = append(out, &task{key: s.keys[s.i], edit: func(blocks *[4096]uint16) {
			var mine, base [4096]uint16
			if pair.mine != nil {
				mine = pair.mine.Blocks
			}
			if pair.base != nil {
				base = pair.base.Blocks
			}
			for i := range blocks {
				if mine[i] != base[i] {
					blocks[i] = mine[i]
				}
			}
		}})
	}
	return out, nil
}

// apply writes on the normal world what the builder changed in his copy.
// World goroutine of p.
func (m *Manager) apply(p *server.Player, w *server.World) {
	k, c := m.privateOf(p, w)
	if c == nil {
		p.Message(red("Você não tem uma cópia deste mundo."))
		return
	}
	target := m.find(k.base)
	if target == nil {
		p.Message(red("O mundo normal não está carregado."))
		return
	}
	m.mu.Lock()
	busy := c.applying || m.busy[c.w] != nil || m.busy[target] != nil
	if !busy {
		c.applying = true
	}
	m.mu.Unlock()
	if busy {
		p.Message(red("Há uma edição em andamento."))
		return
	}
	done := func() {
		m.mu.Lock()
		c.applying = false
		m.mu.Unlock()
	}
	ok := c.w.Post(func() {
		src := &merge{pairs: map[pos]sectionPair{}}
		for _, key := range append(c.w.Blocks.Sections(), c.base.Sections()...) {
			pair := sectionPair{c.w.Blocks.Section(key.X, key.Y, key.Z), c.base.Section(key.X, key.Y, key.Z)}
			if _, seen := src.pairs[key]; !seen && pair.mine != pair.base {
				src.pairs[key] = pair
				src.keys = append(src.keys, key)
			}
		}
		if len(src.keys) == 0 {
			done()
			p.Message(gray("Não há nada para aplicar."))
			return
		}
		if !m.run(target, p, "aplicar no normal", src, func(err error) {
			if err == nil { // applied: do not apply it again
				for key, pair := range src.pairs {
					c.base.PutSection(key.X, key.Y, key.Z, pair.mine)
				}
			}
			done()
		}) {
			done()
		}
	})
	if !ok {
		done()
	}
}

// discard throws the copy away. World goroutine of p.
func (m *Manager) discard(p *server.Player, s *session, w *server.World) {
	k, c := m.privateOf(p, w)
	if c == nil {
		p.Message(red("Você não tem uma cópia deste mundo."))
		return
	}
	m.mu.Lock()
	busy := c.applying || m.busy[c.w] != nil
	var dropped []*record
	if !busy {
		delete(m.privates, k)
		for _, list := range []*[]*record{&s.undo, &s.redo} {
			keep := (*list)[:0]
			for _, r := range *list {
				if r.world == c.w {
					dropped = append(dropped, r)
				} else {
					keep = append(keep, r)
				}
			}
			*list = keep
		}
	}
	m.mu.Unlock()
	if busy {
		p.Message(red("Há uma edição em andamento na cópia."))
		return
	}
	for _, r := range dropped {
		r.remove()
	}
	if w == c.w {
		home := m.find(k.base)
		if home == nil {
			home = m.srv.DefaultWorld()
		}
		m.switchTo(p, s, home)
	}
	m.srv.RemoveWorld(c.w) // after the move: both wait for this handler
	p.Message(green("Cópia descartada."))
}
