package edit

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ogudf/guilan/menu"
	"github.com/ogudf/guilan/server"
)

const schemExt = ".esq"

func (m *Manager) schemPath(name string) string {
	return filepath.Join(m.opt.Dir, "esquemas", name+schemExt)
}

// async runs file work and reports its result.
func (m *Manager) async(p *server.Player, work func() error, ok string, then func()) {
	m.srv.Async(func(context.Context) {
		err := work()
		switch {
		case isMissing(err):
			p.Message(red("O arquivo não existe mais."))
		case err != nil:
			p.Message(red("Falhou: " + err.Error()))
		default:
			p.Message(green(ok))
			if then != nil {
				p.Do(then)
			}
		}
	})
}

func (m *Manager) loadSchematic(p *server.Player, s *session, name string) {
	var cl *clip
	m.async(p, func() (err error) {
		cl, err = loadClip(m.schemPath(name))
		return err
	}, "Esquema "+name+" carregado.", func() {
		m.mu.Lock()
		s.clip = cl
		m.mu.Unlock()
		if m.builder(p) && m.Editable(p.World()) {
			m.previewPaste(p, s, feet(p), false)
		}
	})
}

// list shows names as buttons, paged.
func (m *Manager) list(p *server.Player, s *session, title string, page int, names []string, button func(string) menu.Button) {
	const size = 45
	pages := max(1, (len(names)+size-1)/size)
	page = min(max(page, 0), pages-1)
	m.open(p, s, title, 6, func(out map[int]menu.Button) {
		for i := page * size; i < len(names) && i < (page+1)*size; i++ {
			out[i-page*size] = button(names[i])
		}
		if page > 0 {
			out[45] = m.button(p, "arrow", "Anterior", func(menu.Click) { m.list(p, s, title, page-1, names, button) })
		}
		if page < pages-1 {
			out[53] = m.button(p, "arrow", "Próxima", func(menu.Click) { m.list(p, s, title, page+1, names, button) })
		}
		out[49] = m.button(p, "barrier", "Fechar", func(c menu.Click) { c.Menus.Close(c.Viewer) })
	})
}

func (m *Manager) schematicList(p *server.Player, s *session) {
	m.list(p, s, "Esquemas", 0, files(filepath.Dir(m.schemPath("x")), schemExt), func(name string) menu.Button {
		return m.button(p, "paper", name, func(c menu.Click) {
			c.Menus.Close(c.Viewer)
			if c.Shift {
				m.async(p, func() error { return os.Remove(m.schemPath(name)) }, "Esquema "+name+" apagado.", nil)
				return
			}
			m.loadSchematic(p, s, name)
		}, "Clique: carregar e pré-visualizar", "Shift: apagar")
	})
}

func (m *Manager) worldList(p *server.Player, s *session) {
	m.mu.Lock()
	var loaded []string
	for n := range m.worlds {
		loaded = append(loaded, n)
	}
	m.mu.Unlock()
	names := append(slices.Clone(loaded), files(filepath.Join(m.opt.Dir, "mundos"), "")...)
	slices.Sort(names)
	names = slices.Compact(names)
	names = append([]string{spawnName}, slices.DeleteFunc(names, func(n string) bool { return n == spawnName })...)
	m.list(p, s, "Mundos", 0, names, func(name string) menu.Button {
		item, state := "map", "Salvo (não carregado)"
		if name == spawnName || slices.Contains(loaded, name) {
			item, state = "grass_block", "Carregado"
		}
		return m.button(p, item, name, func(c menu.Click) {
			c.Menus.Close(c.Viewer)
			if c.Shift {
				m.unload(p, name)
				return
			}
			m.visit(p, name)
		}, state, "Clique: ir (desliga o modo construção)", "Shift: descarregar")
	})
}

func (m *Manager) filesMenu(p *server.Player, s *session) {
	m.open(p, s, "Esquemas e mundos", 3, func(out map[int]menu.Button) {
		w := p.World()
		out[0] = m.button(p, "writable_book", "Salvar o copiado como esquema", func(menu.Click) {
			cl := m.clipboard(p, s)
			if cl == nil {
				return
			}
			m.ask(p, s, "Nome do esquema.", func(text string) {
				name := strings.ToLower(text)
				if !validName.MatchString(name) {
					p.Message(red("Nome inválido (a-z, 0-9, _ e -)."))
					return
				}
				m.async(p, func() error { return cl.save(m.schemPath(name)) }, "Esquema "+name+" salvo.", nil)
			})
		})
		out[1] = m.button(p, "bookshelf", "Carregar ou apagar esquema", func(menu.Click) { m.schematicList(p, s) })
		if !isPrivate(w) {
			out[9] = m.button(p, "emerald", "Salvar este mundo ("+m.shortName(w)+")", func(c menu.Click) {
				c.Menus.Close(c.Viewer)
				m.save(p)
			})
		}
		out[10] = m.button(p, "compass", "Mundos", func(menu.Click) { m.worldList(p, s) })
		create := func(flat bool) func(menu.Click) {
			return func(menu.Click) {
				m.ask(p, s, "Nome do mundo novo.", func(text string) { m.create(p, strings.ToLower(text), flat) })
			}
		}
		out[11] = m.button(p, "grass_block", "Novo mundo plano", create(true))
		out[12] = m.button(p, "stone", "Novo mundo vazio", create(false))
		if IsCustom(w) && !isPrivate(w) {
			survival := m.rules.survival(w.Name())
			mode := "aventura"
			if survival {
				mode = "sobrevivência"
			}
			out[13] = m.button(p, "iron_sword", "Modo do mundo: "+mode, func(menu.Click) {
				m.rules.setSurvival(w.Name(), !survival)
				for _, o := range w.Players() {
					if !m.Building(o) {
						o.SetGameMode(m.gameMode(w))
					}
				}
				m.filesMenu(p, s)
			}, "Vale para quem não está construindo")
		}
		if !isPrivate(w) {
			out[14] = m.button(p, "red_bed", "Nascer aqui neste mundo", func(c menu.Click) {
				c.Menus.Close(c.Viewer)
				w.Blocks.Spawn = p.Location()
				p.Message(green("Ponto de nascimento definido; salve o mundo."))
			})
		}
		// Settings: the private copy.
		_, copied := m.privateOf(p, w)
		if isPrivate(w) {
			out[18] = m.button(p, "ender_chest", "Mundo Próprio: ligado", func(menu.Click) { m.leavePrivate(p, s) },
				"Clique: voltar ao mundo normal", "Nada é aplicado sozinho")
		} else {
			hint := "Clique: criar uma cópia só sua"
			if copied != nil {
				hint = "Clique: voltar à sua cópia"
			}
			out[18] = m.button(p, "chest", "Mundo Próprio: desligado", func(menu.Click) { m.enterPrivate(p, s) }, hint)
		}
		if copied != nil {
			out[19] = m.button(p, "lime_concrete", "Aplicar a cópia no mundo normal", func(c menu.Click) {
				c.Menus.Close(c.Viewer)
				m.apply(p, w)
			}, "Só o que você mudou; dá para desfazer lá")
			out[20] = m.button(p, "tnt", "Descartar a cópia", func(c menu.Click) {
				if !c.Shift {
					p.Message(gray("Use shift + clique para descartar."))
					return
				}
				c.Menus.Close(c.Viewer)
				m.discard(p, s, w)
			}, "Shift + clique")
		}
		out[26] = m.button(p, "barrier", "Fechar", func(c menu.Click) { c.Menus.Close(c.Viewer) })
	})
}
