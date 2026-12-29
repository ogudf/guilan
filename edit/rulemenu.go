package edit

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/menu"
	"github.com/ogudf/guilan/server"
)

// draft is the rule being assembled in the menu.
type draft struct{ scope, event int }

var (
	ruleScopes = [...]string{"este bloco", "a seleção", "todo bloco deste tipo", "deste tipo em todos os mundos", "todo bloco"}
	ruleEvents = [...]string{evClick, evBreak, evPlace, evStep}
)

func (r rule) describe() string {
	where := ""
	switch r.Scope {
	case scopeType:
		where = "tipo " + r.Block
	case scopeBlock:
		where = fmt.Sprintf("bloco %d %d %d", r.Min.X, r.Min.Y, r.Min.Z)
	default:
		where = fmt.Sprintf("região %d %d %d a %d %d %d", r.Min.X, r.Min.Y, r.Min.Z, r.Max.X, r.Max.Y, r.Max.Z)
	}
	world := "todos"
	if r.World != allWorlds {
		world = strings.TrimPrefix(strings.TrimPrefix(r.World, customPrefix), "guilan:")
	}
	s := fmt.Sprintf("#%d [%s] %s: %s -> %s", r.ID, world, where, r.Event, r.Action)
	if r.Text != "" {
		s += " " + r.Text
	}
	if r.Seconds > 0 {
		s += fmt.Sprintf(" %ds", r.Seconds)
	}
	if r.At != nil {
		s += fmt.Sprintf(" (%g %g %g)", r.At[0], r.At[1], r.At[2])
	}
	if r.Dest != "" {
		s += " " + r.Dest
	}
	return s
}

func (m *Manager) addRule(p *server.Player, r rule) {
	r.By = p.Name()
	id, err := m.rules.add(r)
	switch {
	case err != nil:
		m.opt.Log.Error("saving block rules", "err", err)
		p.Message(red("Regra criada, mas não foi possível gravar o arquivo."))
	case id == 0:
		p.Message(red("Limite de regras atingido."))
	default:
		r.ID = id
		p.Message(green("Regra criada: " + r.describe()))
	}
}

// ruleTarget fills where a rule made from the block at applies.
func (m *Manager) ruleTarget(p *server.Player, s *session, scope int, at pos) (rule, bool) {
	w := p.World()
	state := w.Block(at)
	r := rule{World: m.ruleName(w), Scope: scopeType, Block: mcdata.BlockName(state)}
	switch scope {
	case 0:
		r.Scope, r.Block, r.Min, r.Max = scopeBlock, "", at, at
		// Both halves of a door are the same thing.
		if other, door := otherHalf(at, state); door {
			b := newBox(at, other)
			r.Min, r.Max = b.min, b.max
		}
	case 1:
		b, ok := m.selection(p, s)
		r.Scope, r.Block, r.Min, r.Max = scopeRegion, "", b.min, b.max
		return r, ok
	case 3:
		r.World = allWorlds
	case 4:
		r.Block = "*"
	}
	return r, true
}

// pickBlock makes the next rules tool click on a block choose it.
func (m *Manager) pickBlock(p *server.Player, s *session, prompt string, then func(*server.Player, pos)) {
	s.menu.Close(p)
	m.mu.Lock()
	s.pick = then
	m.mu.Unlock()
	p.Message(green(prompt + " (clique com o botão direito usando as Regras)."))
}

func (m *Manager) ruleMenu(p *server.Player, s *session, at pos) {
	w := p.World()
	state := w.Block(at)
	if state == 0 {
		return
	}
	name := mcdata.BlockName(state)
	m.open(p, s, "Regras: "+name, 4, func(out map[int]menu.Button) {
		m.mu.Lock()
		d := s.draft
		m.mu.Unlock()
		out[0] = m.button(p, "spyglass", "Onde vale: "+ruleScopes[d.scope], func(menu.Click) {
			m.mu.Lock()
			s.draft.scope = (s.draft.scope + 1) % len(ruleScopes)
			m.mu.Unlock()
		}, "Clique para trocar")
		out[1] = m.button(p, "lever", "Quando: "+ruleEvents[d.event], func(menu.Click) {
			m.mu.Lock()
			s.draft.event = (s.draft.event + 1) % len(ruleEvents)
			m.mu.Unlock()
		}, "Clique para trocar")
		// base builds the rule from the current choices.
		base := func(action string) (rule, bool) {
			m.mu.Lock()
			d := s.draft
			m.mu.Unlock()
			r, ok := m.ruleTarget(p, s, d.scope, at)
			r.Event, r.Action = ruleEvents[d.event], action
			return r, ok
		}
		action := func(slot int, item, label, action string, fill func(r rule), lore ...string) {
			out[slot] = m.button(p, item, label, func(menu.Click) {
				if r, ok := base(action); ok {
					fill(r)
				}
			}, lore...)
		}
		add := func(r rule) { m.addRule(p, r) }
		action(9, "lime_dye", "Permitir", actAllow, add)
		action(10, "red_dye", "Negar", actDeny, add)
		action(11, "oak_door", "Abrir e fechar", actOpen, add)
		action(12, "iron_door", "Abrir por 3 segundos", actOpen, func(r rule) { r.Seconds = 3; add(r) })
		action(13, "oak_trapdoor", "Abrir outro bloco", actOpen, func(r rule) {
			m.pickBlock(p, s, "Clique na porta que deve abrir", func(p *server.Player, to pos) {
				if !sameWorld(m.ruleName, p, r) {
					return
				}
				r.At = &[3]float64{float64(to.X), float64(to.Y), float64(to.Z)}
				add(r)
			})
		}, "Botão ou placa que abre uma porta longe")
		action(14, "ender_pearl", "Teleportar", actTeleport, func(r rule) {
			m.pickBlock(p, s, "Vá ao destino e clique no chão (em outro mundo, ligue o /build de novo)", func(p *server.Player, to pos) {
				r.At = &[3]float64{float64(to.X) + .5, float64(to.Y) + 1, float64(to.Z) + .5}
				r.Dest = m.shortName(p.World())
				add(r)
			})
		})
		action(15, "writable_book", "Mensagem", actMessage, func(r rule) {
			m.ask(p, s, "Texto da mensagem.", func(text string) { r.Text = text; add(r) })
		})
		action(16, "note_block", "Som", actSound, func(r rule) {
			m.ask(p, s, "Nome do som (ex.: block.note_block.bell).", func(text string) {
				r.Text = strings.TrimPrefix(text, "minecraft:")
				if _, ok := mcdata.SoundID(r.Text); !ok {
					p.Message(red("Som desconhecido."))
					return
				}
				add(r)
			})
		})
		action(17, "bricks", "Trocar um bloco", actBlock, func(r rule) {
			pat, _ := m.paint(s)
			r.Text = mcdata.Spec(pat.states[0])
			m.pickBlock(p, s, "Clique no bloco que vai virar "+r.Text, func(p *server.Player, to pos) {
				if !sameWorld(m.ruleName, p, r) {
					return
				}
				r.At = &[3]float64{float64(to.X), float64(to.Y), float64(to.Z)}
				add(r)
			})
		}, "Usa o primeiro bloco do padrão")
		action(18, "slime_ball", "Lançar para cima", actLaunch, func(r rule) { r.At = &[3]float64{0, 1.2, 0}; add(r) })
		action(19, "firework_rocket", "Lançar para onde olho", actLaunch, func(r rule) {
			d := p.Location().Direction()
			r.At = &[3]float64{d.X * 1.5, 0.6, d.Z * 1.5}
			add(r)
		})
		out[27] = m.button(p, "book", "Listar regras", func(menu.Click) { m.ruleList(p, s, 0) })
		out[28] = m.button(p, "tnt", "Remover as regras deste bloco", func(menu.Click) {
			r, _ := m.ruleTarget(p, s, 0, at)
			m.removeRules(p, func(o rule) bool {
				return o.Scope == scopeBlock && o.World == r.World && o.Min == r.Min && o.Max == r.Max
			})
		})
		out[35] = m.button(p, "barrier", "Fechar", func(c menu.Click) { c.Menus.Close(c.Viewer) })
	})
}

func (m *Manager) removeRules(p *server.Player, match func(rule) bool) {
	n, err := m.rules.remove(match)
	if err != nil {
		m.opt.Log.Error("saving block rules", "err", err)
		p.Message(red("Removidas, mas não foi possível gravar o arquivo."))
		return
	}
	p.Message(green(fmt.Sprintf("%d regra(s) removida(s).", n)))
}

// ruleList shows the rules of the current world; a click removes one.
func (m *Manager) ruleList(p *server.Player, s *session, page int) {
	name := m.ruleName(p.World())
	list := slices.DeleteFunc(m.rules.list(), func(r rule) bool { return r.World != allWorlds && r.World != name })
	byName := map[string]int{}
	var names []string
	for _, r := range list {
		byName[r.describe()] = r.ID
		names = append(names, r.describe())
	}
	m.list(p, s, "Regras (clique remove)", page, names, func(text string) menu.Button {
		return m.button(p, "name_tag", text, func(menu.Click) {
			id := byName[text]
			m.removeRules(p, func(r rule) bool { return r.ID == id })
			m.ruleList(p, s, page)
		}, "Clique para remover")
	})
}

// sameWorld refuses a block picked outside the world of the rule.
func sameWorld(ruleName func(*server.World) string, p *server.Player, r rule) bool {
	ok := r.World == allWorlds || r.World == ruleName(p.World())
	if !ok {
		p.Message(red("Esse bloco tem que ser no mesmo mundo da regra."))
	}
	return ok
}
