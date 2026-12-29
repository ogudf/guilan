// Package teams is the vanilla Minecraft teams (as in /team): name tag color,
// prefix and suffix, name tag visibility, collision and friendly fire.
//
// The Manager sends every team to whoever joins and every change to whoever is
// online. A client knows one team per member and one team per name, so do not
// mix a Manager with hand made protocol.Teams packets for the same players or
// team names (tab sorting and sidebar lines are often built with them).
package teams

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"sync"

	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
)

// NameTag values: who sees a member's name tag.
const (
	NameTagAlways            = "always"
	NameTagNever             = "never"
	NameTagHideForOtherTeams = "hideForOtherTeams"
	NameTagHideForOwnTeam    = "hideForOwnTeam"
)

// Collision values: whom a member pushes.
const (
	CollisionAlways         = "always"
	CollisionNever          = "never"
	CollisionPushOtherTeams = "pushOtherTeams"
	CollisionPushOwnTeam    = "pushOwnTeam"
)

const (
	maxName   = 16
	maxMember = 40
)

const (
	modeCreate int8 = iota
	modeRemove
	modeUpdate
	modeJoin
	modeLeave
)

// Options is how a team looks and behaves; the zero value is a plain team
// without friendly fire.
type Options struct {
	DisplayName    protocol.Text // zero = the team's name
	Prefix, Suffix protocol.Text // around the members' names
	Color          string        // color name of the names, "" = none
	NameTag        string        // "" = NameTagAlways
	Collision      string        // "" = CollisionAlways
	FriendlyFire   bool          // members may hurt each other
	SeeInvisible   bool          // members see invisible mates as translucent
}

func (o Options) validate() error {
	if o.Color != "" && o.Color != "white" && protocol.ColorCode(o.Color) == 'f' {
		return fmt.Errorf("teams: unknown color %q", o.Color)
	}
	if !slices.Contains([]string{"", NameTagAlways, NameTagNever, NameTagHideForOtherTeams, NameTagHideForOwnTeam}, o.NameTag) {
		return fmt.Errorf("teams: unknown name tag rule %q", o.NameTag)
	}
	if !slices.Contains([]string{"", CollisionAlways, CollisionNever, CollisionPushOtherTeams, CollisionPushOwnTeam}, o.Collision) {
		return fmt.Errorf("teams: unknown collision rule %q", o.Collision)
	}
	return nil
}

type team struct {
	options Options
	members map[string]bool
}

// Team is a snapshot of one team.
type Team struct {
	Name    string
	Options Options
	Members []string // sorted
}

// Manager holds the teams of a server. Every method is safe from any
// goroutine. Teams and their members stay when players leave.
//
// Members are player nicks (case sensitive) or, for other entities, their UUID
// strings.
type Manager struct {
	mu      sync.Mutex // also held while sending, to keep the packets in order
	teams   map[string]*team
	of      map[string]string // member -> team name
	viewers map[*server.Player]bool
}

// Attach adds teams to srv. Call it once, before the server starts and before
// the game appends its Attack hooks: hits between members of a team without
// friendly fire arrive at them with Cancelled set.
func Attach(srv *server.Server) *Manager {
	m := &Manager{teams: map[string]*team{}, of: map[string]string{}, viewers: map[*server.Player]bool{}}
	srv.Hooks.Join = append(srv.Hooks.Join, m.join)
	srv.Hooks.Quit = append(srv.Hooks.Quit, m.quit)
	srv.Hooks.Attack = append(srv.Hooks.Attack, m.attack)
	return m
}

func (m *Manager) join(p *server.Player) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.viewers[p] = true
	for _, name := range slices.Sorted(maps.Keys(m.teams)) {
		p.Send(m.packet(name, modeCreate))
	}
}

func (m *Manager) quit(p *server.Player) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.viewers, p)
}

func (m *Manager) attack(e *server.InteractEvent) {
	t := e.Target.Player()
	var target string
	if t != nil {
		target = t.Name()
	} else {
		target = e.Target.UUID().String()
	}
	if !m.CanHurt(e.Player.Name(), target) {
		e.Cancelled = true
	}
}

// CanHurt is false for two members of a team without friendly fire. Attacks
// are already checked; use it for projectiles, explosions and the like.
// Members may always hurt themselves.
func (m *Manager) CanHurt(attacker, target string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	name := m.of[attacker]
	return attacker == target || name == "" || name != m.of[target] || m.teams[name].options.FriendlyFire
}

// Create adds an empty team. The name is its identifier, at most 16 bytes.
func (m *Manager) Create(name string, o Options) error {
	if name == "" || len(name) > maxName {
		return fmt.Errorf("teams: name %q must have 1 to %d bytes", name, maxName)
	}
	if err := o.validate(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.teams[name] != nil {
		return fmt.Errorf("teams: %q already exists", name)
	}
	m.teams[name] = &team{options: o, members: map[string]bool{}}
	m.send(m.packet(name, modeCreate))
	return nil
}

var errNoTeam = errors.New("teams: no such team")

// Update replaces the options of a team.
func (m *Manager) Update(name string, o Options) error {
	if err := o.validate(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	t := m.teams[name]
	if t == nil {
		return errNoTeam
	}
	t.options = o
	m.send(m.packet(name, modeUpdate))
	return nil
}

// Remove deletes a team, leaving its members without one. It reports whether
// the team existed.
func (m *Manager) Remove(name string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	t := m.teams[name]
	if t == nil {
		return false
	}
	for member := range t.members {
		delete(m.of, member)
	}
	delete(m.teams, name)
	m.send(&protocol.Teams{Name: name, Mode: modeRemove})
	return true
}

// Join puts members in a team, taking them out of the one they were in.
func (m *Manager) Join(name string, members ...string) error {
	for _, member := range members {
		if member == "" || len(member) > maxMember {
			return fmt.Errorf("teams: member %q must have 1 to %d bytes", member, maxMember)
		}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	t := m.teams[name]
	if t == nil {
		return errNoTeam
	}
	var added []string
	for _, member := range members {
		if old := m.of[member]; old == name {
			continue
		} else if old != "" {
			delete(m.teams[old].members, member) // the client moves it by itself
		}
		m.of[member], t.members[member] = name, true
		added = append(added, member)
	}
	if len(added) > 0 {
		m.send(&protocol.Teams{Name: name, Mode: modeJoin, Members: added})
	}
	return nil
}

// Leave takes members out of whatever team they are in.
func (m *Manager) Leave(members ...string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	left := map[string][]string{}
	for _, member := range members {
		if name := m.of[member]; name != "" {
			delete(m.of, member)
			delete(m.teams[name].members, member)
			left[name] = append(left[name], member)
		}
	}
	for name, l := range left {
		m.send(&protocol.Teams{Name: name, Mode: modeLeave, Members: l})
	}
}

// Get returns a team; ok is false if there is none by that name.
func (m *Manager) Get(name string) (Team, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.snapshot(name)
}

// Of is the team of a member; ok is false if it has none.
func (m *Manager) Of(member string) (Team, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.snapshot(m.of[member])
}

// All returns every team, sorted by name.
func (m *Manager) All() []Team {
	m.mu.Lock()
	defer m.mu.Unlock()
	var all []Team
	for _, name := range slices.Sorted(maps.Keys(m.teams)) {
		t, _ := m.snapshot(name)
		all = append(all, t)
	}
	return all
}

func (m *Manager) snapshot(name string) (Team, bool) {
	t := m.teams[name]
	if t == nil {
		return Team{}, false
	}
	return Team{Name: name, Options: t.options, Members: slices.Sorted(maps.Keys(t.members))}, true
}

// packet describes an existing team: to create it or to update its options.
func (m *Manager) packet(name string, mode int8) *protocol.Teams {
	t := m.teams[name]
	o := t.options
	display := o.DisplayName
	if display.Text == "" && len(display.Extra) == 0 {
		display = protocol.T(name)
	}
	p := &protocol.Teams{Name: name, Mode: mode, DisplayName: display, Prefix: o.Prefix, Suffix: o.Suffix,
		Color: o.Color, NameTag: o.NameTag, Collision: o.Collision,
		FriendlyFire: o.FriendlyFire, SeeInvisible: o.SeeInvisible}
	if p.NameTag == "" {
		p.NameTag = NameTagAlways
	}
	if p.Collision == "" {
		p.Collision = CollisionAlways
	}
	if mode == modeCreate {
		p.Members = slices.Sorted(maps.Keys(t.members))
	}
	return p
}

func (m *Manager) send(p protocol.Packet) {
	for v := range m.viewers {
		v.Send(p)
	}
}
