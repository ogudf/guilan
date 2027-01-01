package plugin

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"runtime/debug"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/ogudf/guilan/server"
	"gorm.io/gorm"
)

// Context is what one loaded plugin registers through. Its methods are safe
// from any goroutine. After the unload they do nothing.
type Context struct {
	Env
	// Log marks each record with the plugin name.
	Log *slog.Logger

	api     Api
	manager *Manager
	ctx     context.Context
	cancel  context.CancelFunc

	mu        sync.RWMutex
	listeners []*listener
	services  []any
	live, off bool
	active    atomic.Bool // live, read without the lock
	onUnload  []func()
	commands  []server.Command // waiting for Load to return
	removers  []func()
	timers    []*timer
}

func newContext(env Env, api Api) *Context {
	c := &Context{Env: env, api: api, Log: logger(env.Server, api.Name)}
	c.ctx, c.cancel = context.WithCancel(env.Server.Context())
	return c
}

// Name is Api.Name.
func (c *Context) Name() string { return c.api.Name }

// Context is cancelled when the plugin is unloaded or the server stops. Use it
// in goroutines of the plugin.
func (c *Context) Context() context.Context { return c.ctx }

// DB is the accounts' database; nil without accounts or before it is ready.
func (c *Context) DB() *gorm.DB {
	if c.Env.DB == nil {
		return nil
	}
	return c.Env.DB()
}

// OnUnload runs when the plugin is unloaded or the server stops (players have
// left by then), the last registered first: save data, remove entities and boss
// bars. It runs on the goroutine that unloads, so reach worlds with Post.
func (c *Context) OnUnload(fn func()) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.off {
		c.onUnload = append(c.onUnload, fn)
	}
}

// Async is Server.Async with the context of the plugin, for database, HTTP and
// disk. It returns false if unloaded or the pool is full.
func (c *Context) Async(work func(context.Context)) bool {
	if c.ctx.Err() != nil {
		return false
	}
	return c.Server.Async(func(ctx context.Context) {
		ctx, cancel := context.WithCancel(ctx)
		defer cancel()
		defer context.AfterFunc(c.ctx, cancel)()
		if ctx.Err() == nil && c.ctx.Err() == nil {
			c.guard(func() { work(ctx) })
		}
	})
}

// Command adds a command as /name and /plugin:name, aliases included (see
// Api.NoNamespace). It never takes a name from the game or another plugin: the
// taken one is only reached with the prefix. It fails if no name is left, which
// Load reports for commands registered during it.
func (c *Context) Command(cmd server.Command) error {
	if cmd.Name == "" || cmd.Run == nil {
		return errors.New("plugin: command needs Name and Run")
	}
	cmd.Aliases = slices.Clone(cmd.Aliases)
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.off {
		return errors.New("plugin: unloaded")
	}
	if !c.live {
		c.commands = append(c.commands, cmd)
		return nil
	}
	return c.register(cmd)
}

// register adds cmd to the server; c.mu must be held.
func (c *Context) register(cmd server.Command) error {
	names := append([]string{cmd.Name}, cmd.Aliases...)
	if !c.api.NoNamespace {
		prefix := c.api.Name + ":"
		for _, n := range names[:len(names):len(names)] {
			names = append(names, prefix+n)
		}
	}
	run, complete, allow := cmd.Run, cmd.Complete, cmd.Allow
	cmd.Run = func(x *server.CommandContext) { c.guard(func() { run(x) }) }
	if complete != nil {
		cmd.Complete = func(x *server.CommandContext) (out []string) {
			c.guard(func() { out = complete(x) })
			return out
		}
	}
	if allow != nil {
		cmd.Allow = func(p *server.Player) (ok bool) {
			c.guard(func() { ok = allow(p) })
			return ok
		}
	}
	added, remove := c.Server.Commands.Add(cmd, names...)
	if len(added) == 0 {
		return fmt.Errorf("command /%s is taken", cmd.Name)
	}
	if !slices.Contains(added, strings.ToLower(cmd.Name)) {
		c.Log.Warn("command name taken", "command", cmd.Name, "available as", "/"+added[0])
	}
	c.removers = append(c.removers, remove)
	return nil
}

type timer struct {
	ticks       int
	fn          func()
	repeat      bool
	off         atomic.Bool
	stopOnCoord func() // coordinator only
}

// After runs fn on the coordinator after ticks, unless cancelled or unloaded.
// Reach players and worlds with Player.Do and World.Post.
func (c *Context) After(ticks int, fn func()) (cancel func()) { return c.schedule(ticks, false, fn) }

// Every is like After, repeating.
func (c *Context) Every(ticks int, fn func()) (cancel func()) { return c.schedule(ticks, true, fn) }

func (c *Context) schedule(ticks int, repeat bool, fn func()) func() {
	t := &timer{ticks: ticks, fn: fn, repeat: repeat}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.off {
		return func() {}
	}
	c.timers = append(c.timers, t)
	if c.live {
		c.start(t)
	}
	return func() {
		c.stop(t)
		c.mu.Lock()
		defer c.mu.Unlock()
		c.timers = slices.DeleteFunc(c.timers, func(o *timer) bool { return o == t })
	}
}

func (c *Context) start(t *timer) {
	c.Server.Post(func() {
		if t.off.Load() {
			return
		}
		run := func() {
			if t.off.Load() {
				return
			}
			c.guard(t.fn)
			if !t.repeat {
				c.mu.Lock()
				defer c.mu.Unlock()
				c.timers = slices.DeleteFunc(c.timers, func(o *timer) bool { return o == t })
			}
		}
		if t.repeat {
			t.stopOnCoord = c.Server.Every(t.ticks, run)
		} else {
			t.stopOnCoord = c.Server.After(t.ticks, run)
		}
	})
}

func (c *Context) stop(t *timer) {
	if t.off.Swap(true) {
		return
	}
	c.Server.Post(func() {
		if t.stopOnCoord != nil {
			t.stopOnCoord()
		}
	})
}

// enable registers what Load asked for.
func (c *Context) enable() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, cmd := range c.commands {
		if err := c.register(cmd); err != nil {
			return err
		}
	}
	c.commands, c.live = nil, true
	c.active.Store(true)
	for _, t := range c.timers {
		c.start(t)
	}
	if fn := c.api.OnUnload; fn != nil { // runs after those of Context.OnUnload
		c.onUnload = slices.Insert(c.onUnload, 0, func() { fn(c) })
	}
	return nil
}

func (c *Context) disable() {
	c.mu.Lock()
	removers, timers, last := c.removers, c.timers, c.onUnload
	c.off, c.live = true, false
	c.active.Store(false)
	c.removers, c.timers, c.onUnload, c.commands, c.services = nil, nil, nil, nil, nil
	c.listeners = nil
	c.mu.Unlock()
	if c.manager != nil {
		c.manager.index()
	}
	for _, remove := range removers {
		remove()
	}
	for _, t := range timers {
		c.stop(t)
	}
	for _, fn := range slices.Backward(last) {
		c.guard(fn)
	}
	c.cancel()
}

// call runs OnLoad or OnEnable, turning a panic into an error.
func (c *Context) call(fn func(*Context) error) (err error) {
	if fn == nil {
		return nil
	}
	defer func() {
		if r := recover(); r != nil {
			c.Log.Error("panic in plugin", "panic", r, "stack", string(debug.Stack()))
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	return fn(c)
}

func (c *Context) running() bool { return c.active.Load() }

// guard keeps a panic of the plugin from reaching the server.
func (c *Context) guard(fn func()) {
	defer func() {
		if r := recover(); r != nil {
			c.Log.Error("panic in plugin", "panic", r, "stack", string(debug.Stack()))
		}
	}()
	fn()
}
