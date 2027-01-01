// Package plugin adds features to a running server without touching the game.
//
// A plugin is a Go package that exports an Api:
//
//	var Api = plugin.Api{Name: "ola", Version: "1.0", OnEnable: enable}
//
//	func enable(c *plugin.Context) error {
//		c.OnJoin(func(p *server.Player) bool {
//			p.Message(protocol.T("Olá!"))
//			return true
//		})
//		return nil
//	}
//
// The game loads it with Host.LoadPlugin(ola.Api), at any time, and it is
// compiled into the same program. Everything registered through the Context is
// undone when the plugin is unloaded.
package plugin

import (
	"errors"
	"fmt"
	"log/slog"
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/ogudf/guilan/containers"
	"github.com/ogudf/guilan/drops"
	"github.com/ogudf/guilan/edit"
	"github.com/ogudf/guilan/moderation"
	"github.com/ogudf/guilan/server"
	"gorm.io/gorm"
)

// Api is what a plugin package exports.
type Api struct {
	// Name identifies the plugin, ignoring case, and is the prefix of its
	// commands: letters, digits, "_" and "-".
	Name        string
	Version     string
	Description string
	Authors     []string
	// Depends names plugins that must be loaded before this one.
	Depends []string
	// SoftDepends names plugins to load first if they are there.
	SoftDepends []string
	// NoNamespace leaves the commands only as /command, without /name:command.
	NoNamespace bool
	// OnLoad, optional, runs before any plugin of the same batch is enabled:
	// the place to Provide services and read the config.
	OnLoad func(*Context) error
	// OnEnable registers events, commands and timers. At least one of OnLoad
	// and OnEnable is needed. An error (or panic) in either undoes what the
	// plugin registered.
	OnEnable func(*Context) error
	// OnUnload, optional, runs when an enabled plugin is unloaded or the server
	// stops; see also Context.OnUnload.
	OnUnload func(*Context)
}

// Env is what plugins reach of the server. Only Server is required; Host fills
// in the rest.
type Env struct {
	Server     *server.Server
	Roles      *moderation.Roles
	Build      *edit.Manager
	Containers *containers.Manager
	Drops      *drops.Manager
	DB         func() *gorm.DB
	// DataDir holds a folder for each plugin; "" = "plugins".
	DataDir string
}

// Manager loads plugins into one server.
type Manager struct {
	joins map[reflect.Type]joiner // filled by hook, then only read

	env  Env
	game *Context // of no plugin; see Game

	mu      sync.Mutex // serializes loading and unloading
	closed  bool
	enabled atomic.Pointer[[]*Context] // immutable slice, in load order

	indexMu sync.Mutex
	table   atomic.Pointer[map[reflect.Type][]*listener]
}

// New makes a manager for env.Server. Call it before the server starts: it
// takes its place in the Hooks, after those already there.
func New(env Env) *Manager {
	m := &Manager{env: env}
	m.enabled.Store(&[]*Context{})
	m.game = newContext(env, Api{NoNamespace: true})
	m.game.live, m.game.manager = true, m
	m.game.active.Store(true)
	m.hook()
	return m
}

// Game is the Context of the game itself, to add events, commands and timers
// without writing a plugin. It is not listed in /plugins, its handlers run
// before those of the plugins and it lasts until Close.
func (m *Manager) Game() *Context { return m.game }

// SetServices fills in what did not exist yet at New. Call it before loading.
func (m *Manager) SetServices(env Env) {
	m.mu.Lock()
	defer m.mu.Unlock()
	env.Server = m.env.Server
	m.env, m.game.Env = env, env
}

// Load runs OnLoad of every plugin and then OnEnable of each, both after those
// it depends on. It stops at the first that fails: what was enabled before it
// stays.
func (m *Manager) Load(apis ...Api) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.loadAll(apis)
}

// loadAll is Load with m.mu held.
func (m *Manager) loadAll(apis []Api) error {
	order, err := m.sort(apis)
	if err != nil {
		return err
	}
	pending := make([]*Context, 0, len(order))
	defer func() { // what did not get enabled
		for _, c := range pending {
			c.disable()
		}
	}()
	for _, api := range order {
		c := newContext(m.env, api)
		c.manager = m
		pending = append(pending, c)
		if err := c.call(api.OnLoad); err != nil {
			return fmt.Errorf("plugin %s: %w", api.Name, err)
		}
	}
	for len(pending) > 0 {
		c := pending[0]
		err := c.call(c.api.OnEnable)
		if err == nil {
			err = c.enable()
		}
		if err != nil {
			return fmt.Errorf("plugin %s: %w", c.api.Name, err)
		}
		pending = pending[1:]
		list := append(slices.Clone(*m.enabled.Load()), c)
		m.enabled.Store(&list)
		m.index()
		m.publish()
		c.Log.Info("plugin enabled", "version", c.api.Version)
		m.fire(&PluginEnableEvent{c.api.Name})
	}
	return nil
}

// Reload unloads an enabled plugin and loads it again.
func (m *Manager) Reload(name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	c := m.find(name)
	if c == nil {
		return fmt.Errorf("plugin %s: not loaded", name)
	}
	if err := m.unload(c); err != nil {
		return err
	}
	return m.loadAll([]Api{c.api})
}

func validName(s string) bool {
	return s != "" && !strings.ContainsFunc(s, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-')
	})
}

// sort checks the batch and puts dependencies first; m.mu must be held.
func (m *Manager) sort(apis []Api) ([]Api, error) {
	if m.closed {
		return nil, errors.New("plugin: server stopped")
	}
	batch := map[string]Api{}
	for _, a := range apis {
		key := strings.ToLower(a.Name)
		switch {
		case !validName(a.Name):
			return nil, fmt.Errorf("plugin: invalid name %q", a.Name)
		case a.OnLoad == nil && a.OnEnable == nil:
			return nil, fmt.Errorf("plugin %s: no OnLoad nor OnEnable", a.Name)
		case m.find(a.Name) != nil || batch[key].Name != "":
			return nil, fmt.Errorf("plugin %s: already loaded", a.Name)
		}
		batch[key] = a
	}
	var order []Api
	state := map[string]int{} // 1 visiting, 2 done
	var visit func(a Api) error
	visit = func(a Api) error {
		key := strings.ToLower(a.Name)
		switch state[key] {
		case 1:
			return fmt.Errorf("plugin %s: circular dependency", a.Name)
		case 2:
			return nil
		}
		state[key] = 1
		for _, d := range a.Depends {
			if m.find(d) != nil {
				continue
			}
			dep, ok := batch[strings.ToLower(d)]
			if !ok {
				return fmt.Errorf("plugin %s: missing dependency %s", a.Name, d)
			}
			if err := visit(dep); err != nil {
				return err
			}
		}
		for _, d := range a.SoftDepends {
			// A cycle through a soft dependency is just not ordered.
			if dep, ok := batch[strings.ToLower(d)]; ok && state[strings.ToLower(d)] != 1 {
				if err := visit(dep); err != nil {
					return err
				}
			}
		}
		state[key] = 2
		order = append(order, a)
		return nil
	}
	for _, a := range apis {
		if err := visit(a); err != nil {
			return nil, err
		}
	}
	return order, nil
}

func (m *Manager) find(name string) *Context {
	for _, c := range *m.enabled.Load() {
		if strings.EqualFold(c.api.Name, name) {
			return c
		}
	}
	return nil
}

// Unload removes a plugin: its handlers, commands, services and timers, then
// OnUnload.
// Handlers already running on other goroutines finish. It fails while another
// plugin depends on it.
func (m *Manager) Unload(name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	c := m.find(name)
	if c == nil {
		return fmt.Errorf("plugin %s: not loaded", name)
	}
	return m.unload(c)
}

// unload is Unload with m.mu held.
func (m *Manager) unload(c *Context) error {
	name := c.api.Name
	for _, o := range *m.enabled.Load() {
		if slices.ContainsFunc(o.api.Depends, func(d string) bool { return strings.EqualFold(d, name) }) {
			return fmt.Errorf("plugin %s: %s depends on it", name, o.api.Name)
		}
	}
	m.remove(c)
	return nil
}

func (m *Manager) remove(c *Context) {
	m.fire(&PluginDisableEvent{c.api.Name})
	list := slices.DeleteFunc(slices.Clone(*m.enabled.Load()), func(o *Context) bool { return o == c })
	m.enabled.Store(&list)
	m.publish()
	c.disable() // also indexes
	c.Log.Info("plugin unloaded")
}

// Close unloads everything, the last loaded first, and refuses further loads.
func (m *Manager) Close() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.closed = true
	for list := *m.enabled.Load(); len(list) > 0; list = *m.enabled.Load() {
		m.remove(list[len(list)-1])
	}
	m.game.disable()
}

func (m *Manager) publish() {
	var out []server.PluginInfo
	for _, c := range *m.enabled.Load() {
		out = append(out, server.PluginInfo{Name: c.api.Name, Version: c.api.Version,
			Description: c.api.Description, Authors: c.api.Authors})
	}
	m.env.Server.SetPlugins(out)
}

// Loggers carry the plugin name.
func logger(s *server.Server, name string) *slog.Logger {
	if name == "" {
		return s.Log()
	}
	return s.Log().With("plugin", name)
}
