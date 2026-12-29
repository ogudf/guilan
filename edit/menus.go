package edit

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/menu"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/world"
)

// button of a menu. The click is ignored if p may no longer build.
func (m *Manager) button(p *server.Player, item, name string, click func(menu.Click), lore ...string) menu.Button {
	return menu.Button{Item: named(item, name, lore...), OnClick: func(c menu.Click) {
		if m.builder(p) {
			click(c)
		}
	}}
}

func (m *Manager) open(p *server.Player, s *session, title string, rows int, build func(map[int]menu.Button)) {
	s.menu.Open(p, menu.Menu{Title: protocol.T(title), Rows: rows, Build: func() map[int]menu.Button {
		out := map[int]menu.Button{}
		build(out)
		return out
	}})
}

func (m *Manager) setPos(p *server.Player, s *session, n int, at pos) {
	m.mu.Lock()
	if s.world != p.World() {
		s.world, s.has = p.World(), [2]bool{}
	}
	s.sel[n], s.has[n] = at, true
	s.pending = nil
	both, sel := s.has[0] && s.has[1], s.sel
	m.mu.Unlock()
	msg := fmt.Sprintf("Posição %d: %d %d %d", n+1, at.X, at.Y, at.Z)
	if both {
		x, y, z := newBox(sel[0], sel[1]).size()
		msg += fmt.Sprintf(" (seleção %dx%dx%d)", x, y, z)
	}
	p.ActionBar(protocol.C("light_purple", msg))
	p.Message(protocol.C("light_purple", msg))
	m.redraw(p, s)
}

// selection is the marked region, within the block limit.
func (m *Manager) selection(p *server.Player, s *session) (box, bool) {
	m.mu.Lock()
	ok := s.world == p.World() && s.has[0] && s.has[1]
	b := newBox(s.sel[0], s.sel[1])
	m.mu.Unlock()
	if !ok {
		p.Message(red("Marque as duas posições com a varinha."))
	}
	return b, ok
}

// paint is the chosen pattern and mask.
func (m *Manager) paint(s *session) (pattern, mask) {
	m.mu.Lock()
	blocks, list, not := strings.Join(s.blocks, ","), strings.Join(s.mask, ","), s.not
	m.mu.Unlock()
	pat, err := parsePattern(blocks, "")
	if err != nil {
		pat = pattern{states: []uint16{mcdata.State("stone")}}
	}
	var mk mask
	if list != "" {
		if not {
			list = "!" + list
		}
		mk, _ = parseMask(list, "")
	}
	return pat, mk
}

func feet(p *server.Player) pos {
	v := p.Location().Vec3
	v.Y += 0.01
	return v.Block()
}

// lookDirection is the axis p looks along.
func lookDirection(p *server.Player) pos {
	d := p.Location().Direction()
	switch {
	case math.Abs(d.Y) > 0.7:
		return pos{Y: int32(math.Copysign(1, d.Y))}
	case math.Abs(d.X) > math.Abs(d.Z):
		return pos{X: int32(math.Copysign(1, d.X))}
	}
	return pos{Z: int32(math.Copysign(1, d.Z))}
}

// painting writes the pattern on the positions of b that keep accepts.
func painting(b box, pat pattern, only mask, keep func(pos) bool) operation {
	n := seed()
	return operation{[]box{b}, func(at pos, old uint16) uint16 {
		if keep != nil && !keep(at) || !only.match(old) {
			return old
		}
		return pat.pick(at, n)
	}}
}

// pasting writes the clip with its origin at o.
func pasting(cl *clip, o pos, only mask, skipAir bool) operation {
	r := cl.region(o)
	return operation{[]box{r}, func(at pos, old uint16) uint16 {
		state := cl.value(at.X-r.min.X, at.Y-r.min.Y, at.Z-r.min.Z)
		if skipAir && state == 0 || !only.match(old) {
			return old
		}
		return state
	}}
}

// emptying turns a box into air.
func emptying(b box) operation {
	return operation{[]box{b}, func(pos, uint16) uint16 { return 0 }}
}

// inWorld refuses regions beyond the coordinates of a world.
func inWorld(b box) bool {
	return max(b.max.X, -b.min.X, b.max.Z, -b.min.Z) <= 3e7
}

// capture copies a region without holding the world: it takes the sections here
// and reads them on other goroutines. then runs on p's world goroutine, if p is
// still a builder there. World goroutine of p.
func (m *Manager) capture(p *server.Player, b box, origin pos, then func(*clip)) {
	b = b.clampY()
	if b.min.Y > b.max.Y {
		p.Message(red("A seleção está fora da altura do mundo."))
		return
	}
	if !fits(b.volume()) {
		p.Message(red(fmt.Sprintf("%d blocos não cabem na memória do servidor.", b.volume())))
		return
	}
	w := p.World()
	sections := map[pos]*protocol.ChunkSection{}
	k := newKeys(emptying(b))
	for {
		tasks, _ := k.next(1024)
		if len(tasks) == 0 {
			break
		}
		for _, t := range tasks {
			if sec := w.Blocks.Section(t.key.X, t.key.Y, t.key.Z); sec != nil {
				sections[t.key] = sec
			}
		}
	}
	go func() {
		cl := copyClip(func(at pos) uint16 {
			if sec := sections[pos{X: at.X >> 4, Y: at.Y >> 4, Z: at.Z >> 4}]; sec != nil {
				return sec.Blocks[(at.Y&15)<<8|(at.Z&15)<<4|at.X&15]
			}
			return 0
		}, b, origin)
		p.Do(func() {
			if p.World() == w && m.builder(p) {
				then(cl)
			}
		})
	}()
}

// region previews the pattern on part of the selection.
func (m *Manager) region(p *server.Player, s *session, label string, replace bool, keep func(b box, p pos) bool) {
	b, ok := m.selection(p, s)
	if !ok {
		return
	}
	pat, only := m.paint(s)
	if replace && only.names == nil {
		only, _ = parseMask("#existente", "")
	}
	var k func(pos) bool
	if keep != nil {
		k = func(at pos) bool { return keep(b, at) }
	}
	s.menu.Close(p)
	m.show(p, s, label, painting(b, pat, only, k), nil)
}

// round previews a sphere or cylinder around the player.
func (m *Manager) round(p *server.Player, s *session, label string, cylinder, hollow bool) {
	m.mu.Lock()
	r, h := int32(s.radius), int32(s.height)
	m.mu.Unlock()
	o := feet(p)
	b := box{pos{X: o.X - r, Y: o.Y - r, Z: o.Z - r}, pos{X: o.X + r, Y: o.Y + r, Z: o.Z + r}}
	if cylinder {
		b.min.Y, b.max.Y = o.Y, o.Y+h-1
	}
	if !inWorld(b) {
		p.Message(red("A forma sai dos limites do mundo."))
		return
	}
	limit := (float64(r) + 0.5) * (float64(r) + 0.5)
	in := func(x, y, z int32) bool {
		dx, dy, dz := float64(x-o.X), float64(y-o.Y), float64(z-o.Z)
		if cylinder {
			dy = 0
		}
		return dx*dx+dy*dy+dz*dz <= limit
	}
	pat, only := m.paint(s)
	s.menu.Close(p)
	m.show(p, s, label, painting(b, pat, only, func(a pos) bool {
		if !in(a.X, a.Y, a.Z) {
			return false
		}
		return !hollow || !in(a.X+1, a.Y, a.Z) || !in(a.X-1, a.Y, a.Z) || !in(a.X, a.Y, a.Z+1) || !in(a.X, a.Y, a.Z-1) ||
			!cylinder && (!in(a.X, a.Y+1, a.Z) || !in(a.X, a.Y-1, a.Z))
	}), nil)
}

// stepper is a number button: left click adds, right subtracts, shift by five.
func (m *Manager) stepper(p *server.Player, item, name string, value *int, lo, hi int) menu.Button {
	m.mu.Lock()
	v := *value
	m.mu.Unlock()
	b := m.button(p, item, fmt.Sprintf("%s: %d", name, v), func(c menu.Click) {
		d := 1
		if c.Shift {
			d = 5
		}
		if c.Right {
			d = -d
		}
		m.mu.Lock()
		*value = min(max(*value+d, lo), hi)
		m.mu.Unlock()
	}, "Esquerdo aumenta, direito diminui, shift de 5 em 5")
	return b
}

var palette = []string{"stone", "cobblestone", "stone_bricks", "smooth_stone", "andesite", "bricks", "sandstone", "end_stone", "obsidian",
	"oak_planks", "spruce_planks", "birch_planks", "oak_log", "oak_leaves", "grass_block", "dirt", "sand", "gravel",
	"white_wool", "red_wool", "blue_wool", "lime_wool", "yellow_wool", "black_wool", "glass", "quartz_block", "glowstone",
	"sea_lantern", "oak_door", "iron_door", "oak_trapdoor", "oak_fence", "oak_stairs", "oak_slab", "ladder", "stone_pressure_plate"}

func icon(block string) string {
	name, _, _ := strings.Cut(block, "[")
	if state, ok := mcdata.LookupState(name); ok {
		for _, n := range []string{mcdata.BlockName(state), "barrier"} {
			if itemExists(n) {
				return n
			}
		}
	}
	return "barrier"
}

func itemExists(name string) (ok bool) {
	defer func() { ok = recover() == nil && ok }()
	mcdata.ItemID(name)
	return true
}

// toggleName adds or removes a block from a list.
func toggleName(list []string, name string) []string {
	if i := slices.Index(list, name); i >= 0 {
		return slices.Delete(list, i, i+1)
	}
	if len(list) >= 32 {
		return list
	}
	return append(list, name)
}

func (m *Manager) blockMenu(p *server.Player, s *session) {
	m.open(p, s, "Blocos e máscara", 6, func(out map[int]menu.Button) {
		m.mu.Lock()
		blocks, mk, not := slices.Clone(s.blocks), slices.Clone(s.mask), s.not
		m.mu.Unlock()
		edit := func(f func()) { m.mu.Lock(); f(); m.mu.Unlock() }
		for i, name := range palette {
			var marks []string
			if slices.Contains(blocks, name) {
				marks = append(marks, "No padrão")
			}
			if slices.Contains(mk, name) {
				marks = append(marks, "Na máscara")
			}
			b := m.button(p, icon(name), name, func(c menu.Click) {
				edit(func() {
					if c.Right {
						s.mask = toggleName(s.mask, name)
					} else {
						if slices.Equal(s.blocks, []string{"air"}) {
							s.blocks = nil // air alone means nothing chosen
						}
						if s.blocks = toggleName(s.blocks, name); len(s.blocks) == 0 {
							s.blocks = []string{"air"}
						}
					}
				})
			}, append(marks, "Esquerdo: padrão. Direito: máscara.")...)
			b.Item.Glint = len(marks) > 0
			out[i] = b
		}
		out[45] = m.button(p, "writable_book", "Padrão: "+strings.Join(blocks, ", "), func(menu.Click) {
			m.ask(p, s, "Padrão (ex.: 50%stone,50%cobblestone).", func(text string) {
				if _, err := parsePattern(text, ""); err != nil {
					p.Message(red(err.Error()))
					return
				}
				edit(func() { s.blocks = splitList(text) })
				p.Message(green("Padrão definido."))
			})
		}, "Clique para digitar")
		out[46] = m.button(p, "bucket", "Limpar padrão (ar)", func(menu.Click) { edit(func() { s.blocks = []string{"air"} }) })
		label := "Máscara: todos os blocos"
		if len(mk) > 0 {
			label = "Máscara: só " + strings.Join(mk, ", ")
			if not {
				label = "Máscara: tudo menos " + strings.Join(mk, ", ")
			}
		}
		out[48] = m.button(p, "writable_book", label, func(menu.Click) {
			m.ask(p, s, "Máscara (ex.: stone,dirt ou !air).", func(text string) {
				if _, err := parseMask(text, ""); err != nil {
					p.Message(red(err.Error()))
					return
				}
				text, excl := strings.CutPrefix(text, "!")
				edit(func() { s.mask, s.not = splitList(text), excl })
				p.Message(green("Máscara definida."))
			})
		}, "Clique para digitar")
		out[49] = m.button(p, "ender_eye", "Inverter máscara", func(menu.Click) { edit(func() { s.not = !s.not }) })
		out[50] = m.button(p, "bucket", "Limpar máscara", func(menu.Click) { edit(func() { s.mask, s.not = nil, false }) })
		out[53] = m.button(p, "barrier", "Fechar", func(c menu.Click) { c.Menus.Close(c.Viewer) })
	})
}

func (m *Manager) shapeMenu(p *server.Player, s *session) {
	m.open(p, s, "Operações e formas", 4, func(out map[int]menu.Button) {
		region := func(slot int, item, name string, replace bool, keep func(box, pos) bool) {
			out[slot] = m.button(p, item, name, func(menu.Click) { m.region(p, s, name, replace, keep) })
		}
		region(0, "stone", "Preencher", false, nil)
		region(1, "iron_pickaxe", "Substituir (máscara)", true, nil)
		region(2, "brick_wall", "Paredes", false, func(b box, a pos) bool {
			return a.X == b.min.X || a.X == b.max.X || a.Z == b.min.Z || a.Z == b.max.Z
		})
		region(3, "glass", "Contorno", false, func(b box, a pos) bool {
			return a.X == b.min.X || a.X == b.max.X || a.Z == b.min.Z || a.Z == b.max.Z || a.Y == b.min.Y || a.Y == b.max.Y
		})
		out[4] = m.button(p, "bucket", "Esvaziar a seleção", func(menu.Click) {
			if b, ok := m.selection(p, s); ok {
				s.menu.Close(p)
				m.show(p, s, "esvaziar", emptying(b), nil)
			}
		})
		out[5] = m.button(p, "spyglass", "Contar", func(menu.Click) { m.countSelection(p, s) })
		out[18] = m.button(p, "snowball", "Esfera", func(menu.Click) { m.round(p, s, "esfera", false, false) })
		out[19] = m.button(p, "ender_pearl", "Esfera oca", func(menu.Click) { m.round(p, s, "esfera oca", false, true) })
		out[20] = m.button(p, "oak_log", "Cilindro", func(menu.Click) { m.round(p, s, "cilindro", true, false) })
		out[21] = m.button(p, "cauldron", "Cilindro oco", func(menu.Click) { m.round(p, s, "cilindro oco", true, true) })
		out[27] = m.stepper(p, "slime_ball", "Raio", &s.radius, 1, maxSize)
		out[29] = m.typed(p, s, "Digitar o raio", &s.radius, maxSize)
		out[30] = m.typed(p, s, "Digitar a altura", &s.height, world.Height)
		out[28] = m.stepper(p, "ladder", "Altura do cilindro", &s.height, 1, 256)
		out[35] = m.button(p, "barrier", "Fechar", func(c menu.Click) { c.Menus.Close(c.Viewer) })
	})
}

// maxSize keeps radii and distances inside the coordinates of a world.
const maxSize = 10_000_000

// typed is a button asking for a number in the chat.
func (m *Manager) typed(p *server.Player, s *session, name string, value *int, hi int) menu.Button {
	return m.button(p, "writable_book", name, func(menu.Click) {
		m.ask(p, s, name+".", func(text string) {
			n, err := strconv.Atoi(text)
			if err != nil || n < 1 || n > hi {
				p.Message(red(fmt.Sprintf("Número inválido (1 a %d).", hi)))
				return
			}
			m.mu.Lock()
			*value = n
			m.mu.Unlock()
			p.Message(green(fmt.Sprintf("%s: %d.", name, n)))
		})
	})
}

func (m *Manager) countSelection(p *server.Player, s *session) {
	b, ok := m.selection(p, s)
	if !ok {
		return
	}
	_, only := m.paint(s)
	s.menu.Close(p)
	m.capture(p, b, pos{}, func(cl *clip) {
		counts, total := map[uint16]int{}, 0
		for _, state := range cl.states {
			if only.match(state) {
				counts[state]++
				total++
			}
		}
		byName := map[string]int{}
		for state, n := range counts {
			byName[mcdata.BlockName(state)] += n
		}
		names := slices.Collect(maps.Keys(byName))
		slices.SortFunc(names, func(a, b string) int { return byName[b] - byName[a] })
		p.Message(green(fmt.Sprintf("%d bloco(s) de %d.", total, len(cl.states))))
		for _, n := range names[:min(len(names), 8)] {
			p.Message(gray(fmt.Sprintf("%d %s", byName[n], n)))
		}
	})
}

func (m *Manager) clipboard(p *server.Player, s *session) *clip {
	m.mu.Lock()
	defer m.mu.Unlock()
	if s.clip == nil {
		p.Message(red("Nada copiado."))
	}
	return s.clip
}

// previewPaste shows the clipboard at origin.
func (m *Manager) previewPaste(p *server.Player, s *session, origin pos, skipAir bool) {
	cl := m.clipboard(p, s)
	if cl == nil {
		return
	}
	_, only := m.paint(s)
	s.menu.Close(p)
	if !inWorld(cl.region(origin)) {
		p.Message(red("A colagem sai dos limites do mundo."))
		return
	}
	m.show(p, s, "colar", pasting(cl, origin, only, skipAir), nil)
}

// previewMove shows the selection moved (or repeated) towards where p looks.
func (m *Manager) previewMove(p *server.Player, s *session, stack bool) {
	b, ok := m.selection(p, s)
	if !ok {
		return
	}
	b = b.clampY()
	m.mu.Lock()
	n := int64(s.count)
	m.mu.Unlock()
	d := lookDirection(p)
	_, only := m.paint(s)
	sx, sy, sz := b.size()
	step := [3]int64{int64(d.X) * int64(sx), int64(d.Y) * int64(sy), int64(d.Z) * int64(sz)}
	if !stack {
		step = [3]int64{int64(d.X), int64(d.Y), int64(d.Z)}
	}
	// The farthest corner must stay inside the coordinates.
	for axis, at := range [3]int32{b.max.X, b.max.Y, b.max.Z} {
		if far := int64(at) + step[axis]*n; far > 3e7 || far < -3e7 {
			p.Message(red("Sai dos limites do mundo."))
			return
		}
	}
	shift := func(k int64) box {
		add := pos{X: int32(step[0] * k), Y: int32(step[1] * k), Z: int32(step[2] * k)}
		return box{b.min.Add(add.X, add.Y, add.Z), b.max.Add(add.X, add.Y, add.Z)}
	}
	s.menu.Close(p)
	m.capture(p, b, b.min, func(cl *clip) {
		if stack {
			first, last := shift(1), shift(n)
			all := box{newBox(first.min, last.min).min, newBox(first.max, last.max).max}
			m.show(p, s, "empilhar", operation{[]box{all}, func(at pos, old uint16) uint16 {
				if !only.match(old) {
					return old
				}
				mod := func(v int32, size int) int32 { return (v%int32(size) + int32(size)) % int32(size) }
				return cl.value(mod(at.X-b.min.X, sx), mod(at.Y-b.min.Y, sy), mod(at.Z-b.min.Z, sz))
			}}, nil)
			return
		}
		to := shift(n)
		m.show(p, s, "mover", operation{[]box{b, to}, func(at pos, old uint16) uint16 {
			if to.contains(at) {
				return cl.value(at.X-to.min.X, at.Y-to.min.Y, at.Z-to.min.Z)
			}
			return 0
		}}, func() {
			m.mu.Lock()
			s.sel = [2]pos{to.min, to.max}
			m.mu.Unlock()
		})
	})
}

func (m *Manager) clipMenu(p *server.Player, s *session) {
	m.open(p, s, "Copiar e colar", 3, func(out map[int]menu.Button) {
		copyIt := func(cut bool) {
			b, ok := m.selection(p, s)
			if !ok {
				return
			}
			s.menu.Close(p)
			m.capture(p, b, feet(p), func(cl *clip) {
				m.mu.Lock()
				s.clip = cl
				m.mu.Unlock()
				p.Message(green(fmt.Sprintf("Copiados %d blocos.", len(cl.states))))
				if cut {
					m.show(p, s, "recortar", emptying(b.clampY()), nil)
				}
			})
		}
		change := func(t transform, done string) {
			if cl := m.clipboard(p, s); cl != nil {
				n := cl.apply(t)
				m.mu.Lock()
				s.clip = n
				m.mu.Unlock()
				p.Message(green(done))
				m.previewPaste(p, s, feet(p), false)
			}
		}
		out[0] = m.button(p, "paper", "Copiar", func(menu.Click) { copyIt(false) })
		out[1] = m.button(p, "shears", "Recortar", func(menu.Click) { copyIt(true) })
		out[2] = m.button(p, "slime_ball", "Colar aqui", func(c menu.Click) { m.previewPaste(p, s, feet(p), c.Right) }, "Direito: sem colar o ar")
		out[3] = m.button(p, "compass", "Girar 90°", func(menu.Click) { change(transform{turns: 1}, "Girado.") })
		out[4] = m.button(p, "glass_pane", "Espelhar", func(menu.Click) {
			d := lookDirection(p)
			change(transform{mirrorX: d.X != 0, flipY: d.Y != 0, mirrorZ: d.Z != 0}, "Espelhado.")
		}, "Na direção para onde você olha")
		out[9] = m.button(p, "piston", "Mover a seleção", func(menu.Click) { m.previewMove(p, s, false) }, "Na direção para onde você olha")
		out[10] = m.button(p, "chest", "Empilhar a seleção", func(menu.Click) { m.previewMove(p, s, true) }, "Na direção para onde você olha")
		out[11] = m.stepper(p, "repeater", "Distância / vezes", &s.count, 1, maxSize)
		out[12] = m.typed(p, s, "Digitar a distância ou as vezes", &s.count, maxSize)
		out[26] = m.button(p, "barrier", "Fechar", func(c menu.Click) { c.Menus.Close(c.Viewer) })
	})
}
