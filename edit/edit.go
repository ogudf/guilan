// Package edit lets admins build directly on the server: a WorldEdit style
// tool, saved worlds and configurable block behaviour. See DOC/CONSTRUCAO.md.
package edit

import (
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/menu"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/world"
)

// customPrefix starts the names of the worlds created by moderators.
const customPrefix = "guilan:c_"

// Options of a Manager. Only Server is required.
type Options struct {
	Server *server.Server
	Log    *slog.Logger
	// Dir holds mundos/ and esquemas/; "" = working directory.
	Dir string
	// IsAdmin reports who may build; nil means server operators. Any
	// goroutine.
	IsAdmin func(*server.Player) bool
	// Editable reports the worlds where building and block rules apply, besides
	// the ones created here; nil means every world that is not Manual. Any
	// goroutine.
	Editable func(*server.World) bool
	// Left, if set, runs after a player leaves build mode and got the previous
	// inventory back, for a game that draws its own hotbar (any goroutine).
	Left func(*server.Player)
}

// Manager owns the building tools of one server.
type Manager struct {
	opt   Options
	srv   *server.Server
	rules *ruleStore

	mu       sync.Mutex
	sessions map[protocol.UUID]*session
	busy     map[*server.World]*job
	saving   map[string]bool // worlds being written to disk
	loading  map[string]bool
	privates map[privateKey]*private
	copies   int
	worlds   map[string]*server.World // custom, by short name
}

// session is the building state of a player, guarded by Manager.mu except for
// menu, ghost and lastUse, used only on the goroutine of the player's world.
type session struct {
	building bool
	saved    [server.InventorySize]protocol.ItemStack
	// The game mode and flight from before /build on, like saved.
	mode           protocol.GameMode
	canFly, flying bool
	hidden         bool // the tools are put away and the hotbar is own
	own            [toggleSlot]protocol.ItemStack

	sel    [2]pos
	has    [2]bool
	world  *server.World // of sel
	blocks []string      // pattern, by spec
	mask   []string
	not    bool // the mask excludes its blocks
	clip   *clip
	radius int
	height int
	count  int // distance of move, repetitions of stack

	undo, redo []*record

	pending *preview
	ask     *question
	pick    func(*server.Player, pos) // next block clicked with the rules tool
	draft   draft

	switching *server.World // moving to or from a private copy

	menu    *menu.Menus
	ghost   map[pos]bool // positions showing something that is not there
	lastUse time.Time
}

var validName = regexp.MustCompile(`^[a-z0-9_-]{1,32}$`)

// Attach registers the hooks and /build. Call it once, before Server.Start and
// after creating the worlds that are not built here (the first one is where
// "spawn" leads).
//
// A game that intercepts the packets of players (Hooks.Packet returning false)
// must let through those for which Passthrough is true.
func Attach(opt Options) *Manager {
	if opt.Log == nil {
		opt.Log = opt.Server.Log()
	}
	if opt.IsAdmin == nil {
		opt.IsAdmin = (*server.Player).Op
	}
	if opt.Editable == nil {
		opt.Editable = func(w *server.World) bool { return !w.Manual }
	}
	m := &Manager{opt: opt, srv: opt.Server, sessions: map[protocol.UUID]*session{},
		busy: map[*server.World]*job{}, loading: map[string]bool{}, saving: map[string]bool{}, privates: map[privateKey]*private{}, worlds: map[string]*server.World{}}
	os.RemoveAll(filepath.Join(opt.Dir, "mundos", ".desfazer")) // of a previous run
	m.rules = openRules(filepath.Join(opt.Dir, "mundos", "regras.json"), opt.Log)
	m.hooks()
	m.command()
	return m
}

// LoadWorld reads a saved world: a folder, or a region file placed by hand next
// to where the folder would be.
func LoadWorld(path string) (*world.World, error) {
	w, _, err := world.LoadMCA(path)
	if isMissing(err) {
		w, _, err = world.LoadMCA(path + ".mca")
	}
	return w, err
}

// LoadSpawn returns the saved default world of dir, or fallback.
func LoadSpawn(dir string, log *slog.Logger, fallback func() *world.World) *world.World {
	path := filepath.Join(dir, "mundos", spawnName)
	w, err := LoadWorld(path)
	if err == nil {
		log.Info("spawn loaded from file", "path", path)
		return w
	}
	if !isMissing(err) {
		log.Error("saved spawn ignored", "path", path, "err", err)
	}
	return fallback()
}

// Editable reports whether building and block rules apply to w.
func (m *Manager) Editable(w *server.World) bool {
	return w != nil && (IsCustom(w) || m.opt.Editable(w))
}

// IsCustom reports a world created here, including private copies.
func IsCustom(w *server.World) bool {
	return w != nil && (strings.HasPrefix(w.Name(), customPrefix) || isPrivate(w))
}

// allowed reports whether p may build right now.
func (m *Manager) allowed(p *server.Player) bool {
	return p != nil && !p.Restricted() && !p.Virtual() && m.opt.IsAdmin(p)
}

func (m *Manager) session(p *server.Player) *session {
	m.mu.Lock()
	defer m.mu.Unlock()
	s := m.sessions[p.ID()]
	if s == nil {
		s = &session{menu: menu.NewMenus(), ghost: map[pos]bool{}, blocks: []string{"stone"}, radius: 5, height: 5, count: 1}
		s.own[0] = protocol.Stack(mcdata.ItemID("stone"), 1)
		s.menu.Inventory = func(protocol.UUID) []protocol.ItemStack {
			out := make([]protocol.ItemStack, 36)
			for i := range out {
				out[i] = p.Inventory().Get(9 + i)
			}
			return out
		}
		m.sessions[p.ID()] = s
	}
	return s
}

// peek is the session of p, or nil.
func (m *Manager) peek(p *server.Player) *session {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.sessions[p.ID()]
}

// Building reports whether p is in build mode. Any goroutine.
func (m *Manager) Building(p *server.Player) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	s := m.sessions[p.ID()]
	return s != nil && s.building
}

// Passthrough reports the packets the main world must leave to the server: all of a
// builder's, and clicks on blocks in worlds with click behaviour.
func (m *Manager) Passthrough(p *server.Player, pk protocol.Packet) bool {
	w := p.World()
	if !m.Editable(w) {
		return false
	}
	if m.Building(p) {
		return true
	}
	_, place := pk.(*protocol.PlayerPlace)
	return place && (IsCustom(w) || m.rules.wantsClicks(m.ruleName(w)))
}

// enterBuild stores the inventory, game mode and flight and hands out the tools. World goroutine of p.
func (m *Manager) enterBuild(p *server.Player) bool {
	if m.Building(p) {
		return true
	}
	s := m.session(p)
	m.mu.Lock()
	s.building, s.hidden = true, false
	m.mu.Unlock()
	inv := p.Inventory()
	for i := range s.saved {
		s.saved[i] = inv.Get(i)
	}
	inv.Clear()
	s.mode, s.canFly, s.flying = p.GameMode(), p.CanFly(), p.Flying()
	p.SetGameMode(protocol.Creative)
	giveTools(p)
	return true
}

// leaveBuild restores what enterBuild replaced. goHome also brings the builder
// back from a private copy (false while already changing world). World
// goroutine of p.
func (m *Manager) leaveBuild(p *server.Player, goHome bool) bool {
	s := m.peek(p)
	if s == nil {
		return false
	}
	m.mu.Lock()
	was := s.building
	s.building, s.pending, s.ask = false, nil, nil // pick survives, to choose in another world
	m.mu.Unlock()
	if !was {
		return false
	}
	s.menu.Close(p)
	m.draw(p, s, nil)
	inv := p.Inventory()
	if s.hidden {
		keepHotbar(p, s)
	}
	for i, it := range s.saved {
		inv.Set(i, it)
	}
	mode := s.mode
	// The mode of a custom world may have been changed while building.
	if w := p.World(); IsCustom(w) && (mode == protocol.Survival || mode == protocol.Adventure) {
		mode = m.gameMode(w)
	}
	p.SetGameMode(mode) // resets flight, so it comes after
	p.SetFlight(s.canFly, s.flying)
	p.SyncInventory()
	if w := p.World(); goHome && isPrivate(w) {
		p.Teleport(m.home(p, w), p.Location())
	}
	if m.opt.Left != nil {
		m.opt.Left(p)
	}
	return true
}
