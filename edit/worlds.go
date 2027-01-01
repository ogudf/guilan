package edit

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/world"
)

func isMissing(err error) bool { return errors.Is(err, fs.ErrNotExist) }

func red(s string) protocol.Text   { return protocol.C("red", s) }
func green(s string) protocol.Text { return protocol.C("green", s) }
func gray(s string) protocol.Text  { return protocol.C("gray", s) }

// spawnName is how commands call the main world world.
const spawnName = "spawn"

// shortName is the name of a world in commands.
func (m *Manager) shortName(w *server.World) string {
	if isPrivate(w) {
		if name := m.ruleName(w); name != m.srv.DefaultWorld().Name() {
			return strings.TrimPrefix(name, customPrefix)
		}
		return spawnName
	}
	if w == m.srv.DefaultWorld() {
		return spawnName
	}
	return strings.TrimPrefix(w.Name(), customPrefix)
}

func (m *Manager) worldFile(short string) string {
	return filepath.Join(m.opt.Dir, "mundos", short)
}

// find is the loaded world with the short name. The server has no lookup, so
// this package keeps the ones it created.
func (m *Manager) find(short string) *server.World {
	if short == spawnName {
		return m.srv.DefaultWorld()
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.worlds[short]
}

func (m *Manager) add(short string, blocks *world.World) (*server.World, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	w, err := m.srv.NewWorld(customPrefix+short, blocks)
	if err != nil {
		return nil, err
	}
	m.worlds[short] = w
	return w, nil
}

// visit sends p to the world, loading it from disk if needed.
func (m *Manager) visit(p *server.Player, short string) {
	if !validName.MatchString(short) {
		p.Message(red("Nome inválido (a-z, 0-9, _ e -)."))
		return
	}
	if w := m.find(short); w != nil {
		w.Post(func() {
			spawn := w.Blocks.Spawn
			p.Transfer(w, spawn)
		})
		return
	}
	m.mu.Lock()
	// The files of a world being written are not all there yet.
	busy, saving := m.loading[short], m.saving[short]
	if !saving {
		m.loading[short] = true
	}
	m.mu.Unlock()
	if saving {
		p.Message(red("O mundo ainda está sendo salvo; tente de novo em instantes."))
		return
	}
	if busy {
		return
	}
	m.srv.Async(func(context.Context) {
		defer func() {
			m.mu.Lock()
			delete(m.loading, short)
			m.mu.Unlock()
		}()
		blocks, err := LoadWorld(m.worldFile(short))
		if isMissing(err) {
			p.Message(red("Não existe o mundo " + short + " ."))
			return
		}
		var w *server.World
		if err == nil {
			spawn := blocks.Spawn
			if w, err = m.add(short, blocks); err == nil {
				p.Transfer(w, spawn)
				return
			}
		}
		m.opt.Log.Error("loading world", "world", short, "err", err)
		p.Message(red("Não foi possível carregar: " + err.Error()))
	})
}

// gameMode is what a player who is not building has in w.
func (m *Manager) gameMode(w *server.World) protocol.GameMode {
	if m.rules.survival(m.ruleName(w)) {
		return protocol.Survival
	}
	return protocol.Adventure
}

// create makes a new world, flat or with a single block. World goroutine of p.
func (m *Manager) create(p *server.Player, short string, flat bool) {
	if !validName.MatchString(short) || short == spawnName {
		p.Message(red("Nome inválido (a-z, 0-9, _ e -)."))
		return
	}
	if m.find(short) != nil || slices.Contains(files(filepath.Join(m.opt.Dir, "mundos"), ""), short) {
		p.Message(red("Já existe um mundo com esse nome."))
		return
	}
	blocks := world.New()
	if flat {
		blocks = world.NewFlat(32, 63)
	} else {
		blocks.SetBlock(protocol.BlockPos{Y: 63}, mcdata.State("stone"))
		blocks.Spawn = protocol.At(0.5, 64, 0.5)
	}
	spawn := blocks.Spawn
	w, err := m.add(short, blocks)
	if err != nil {
		p.Message(red(err.Error()))
		return
	}
	p.Message(green("Mundo " + short + " criado. Salve-o pelo livro de arquivos."))
	p.Teleport(w, spawn)
}

// save writes the world p is in. World goroutine of p.
func (m *Manager) save(p *server.Player) {
	w := p.World()
	if !m.Editable(w) {
		return
	}
	short := m.shortName(w)
	// Two writes at once would fight over the same folder.
	if m.setSaving(short, true) {
		p.Message(red("O mundo já está sendo salvo."))
		return
	}
	queued := w.SaveMCA(m.worldFile(short), func(err error) {
		m.setSaving(short, false)
		if err != nil {
			p.Message(red("Falha ao salvar: " + err.Error()))
			return
		}
		p.Message(green("Mundo " + short + " salvo."))
	})
	if !queued {
		m.setSaving(short, false)
	}
}

// setSaving marks the world as being written and reports whether it was.
func (m *Manager) setSaving(short string, on bool) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	was := m.saving[short]
	if on {
		m.saving[short] = true
	} else {
		delete(m.saving, short)
	}
	return was
}

// unload removes an empty custom world.
func (m *Manager) unload(p *server.Player, short string) {
	w := m.find(short)
	if w == nil || short == spawnName {
		return
	}
	w.Post(func() {
		m.mu.Lock()
		busy := m.busy[w] != nil
		m.mu.Unlock()
		if busy || len(w.Players()) > 0 {
			p.Message(red("O mundo tem jogadores ou uma edição em andamento."))
			return
		}
		// Both at once: the name has to be free as soon as the world is no
		// longer found, or loading it again right away fails. Anyone arriving
		// meanwhile is sent to the main world by the server.
		m.mu.Lock()
		delete(m.worlds, short)
		m.srv.RemoveWorld(w)
		m.mu.Unlock()
		p.Message(green("Mundo " + short + " descarregado (o que não foi salvo se perdeu)."))
	})
}

// files lists the saved names of a directory: files with the extension, or
// folders when ext is empty.
func files(dir, ext string) (out []string) {
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if n, ok := strings.CutSuffix(e.Name(), ext); ok && e.IsDir() == (ext == "") && validName.MatchString(n) {
			out = append(out, n)
		}
	}
	return
}
