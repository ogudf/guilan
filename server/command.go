package server

import (
	"maps"
	"slices"
	"strings"
	"sync"
	"unicode"

	"github.com/ogudf/guilan/protocol"
)

// CommandContext is one command invocation.
type CommandContext struct {
	Server *Server
	Player *Player // nil for the console
	Name   string
	Args   []string
	Line   string // text after the command name
	reply  func(protocol.Text)
}

// Reply answers the sender.
func (c *CommandContext) Reply(t protocol.Text) { c.reply(t) }

// Command is a slash command. Run is called on the sender's world goroutine,
// or on the coordinator for the console.
type Command struct {
	Name    string
	Aliases []string
	Help    string
	OpOnly  bool // operators and console only
	// PlayerOnly refuses the console: Run always gets a Player.
	PlayerOnly bool
	Secret     bool // arguments must never be logged or relayed (login)
	// Allow, if set, hides the command from players it refuses; the console
	// always may. Any goroutine.
	Allow func(*Player) bool
	Run   func(*CommandContext)
	// Complete returns candidates for the last argument.
	Complete func(*CommandContext) []string
}

// Commands is the thread-safe command registry.
type Commands struct {
	s  *Server
	mu sync.RWMutex
	m  map[string]*Command
}

func newCommands(s *Server) *Commands {
	c := &Commands{s: s, m: map[string]*Command{}}
	c.m["ajuda"] = &Command{Name: "ajuda", Help: "Lista os comandos", Run: func(ctx *CommandContext) {
		for _, cmd := range c.List() {
			if cmd.allows(ctx.Player) {
				ctx.Reply(protocol.Join(protocol.C("aqua", "/"+cmd.Name), protocol.C("gray", " - "+cmd.Help)))
			}
		}
	}}
	return c
}

// Register adds or replaces a command.
func (c *Commands) Register(cmd Command) {
	c.mu.Lock()
	for _, n := range append([]string{cmd.Name}, cmd.Aliases...) {
		c.m[strings.ToLower(n)] = &cmd
	}
	c.mu.Unlock()
	c.refreshAll()
}

// Add registers cmd under those of names that are free, replacing nothing, and
// returns them in lower case. If cmd.Name is not one of them, the command is
// listed under the first that is. remove takes out what was added, except names
// that Register gave to another command since. cmd.Aliases is ignored.
func (c *Commands) Add(cmd Command, names ...string) (added []string, remove func()) {
	own := &cmd
	c.mu.Lock()
	for _, n := range names {
		if n = strings.ToLower(n); n != "" && c.m[n] == nil {
			c.m[n] = own
			added = append(added, n)
		}
	}
	if len(added) > 0 && !slices.Contains(added, strings.ToLower(own.Name)) {
		own.Name = added[0]
	}
	c.mu.Unlock()
	c.refreshAll()
	return added, func() {
		c.mu.Lock()
		maps.DeleteFunc(c.m, func(_ string, o *Command) bool { return o == own })
		c.mu.Unlock()
		c.refreshAll()
	}
}

func (c *Commands) refreshAll() {
	for _, p := range c.s.Players() {
		p.Send(c.declaration(p))
	}
}

func (c *Commands) lookup(name string) *Command {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.m[strings.ToLower(name)]
}

// allows reports whether p (nil = console) may use the command.
func (cmd *Command) allows(p *Player) bool {
	return p == nil || (!cmd.OpOnly || p.Op()) && (cmd.Allow == nil || cmd.Allow(p))
}

// Refresh resends the command list after p's rights changed (any goroutine).
func (c *Commands) Refresh(p *Player) { p.Send(c.declaration(p)) }

// List returns the commands sorted by name.
func (c *Commands) List() []*Command {
	c.mu.RLock()
	defer c.mu.RUnlock()
	var out []*Command
	for n, cmd := range c.m {
		if n == strings.ToLower(cmd.Name) {
			out = append(out, cmd)
		}
	}
	slices.SortFunc(out, func(a, b *Command) int { return strings.Compare(a.Name, b.Name) })
	return out
}

func (c *Commands) declaration(p *Player) *protocol.DeclareCommands {
	c.mu.RLock()
	defer c.mu.RUnlock()
	d := &protocol.DeclareCommands{}
	for n, cmd := range c.m {
		if cmd.allows(p) {
			d.Commands = append(d.Commands, n)
		}
	}
	slices.Sort(d.Commands)
	return d
}

func (c *Commands) dispatch(p *Player, line string, reply func(protocol.Text)) {
	name, rest, _ := strings.Cut(strings.TrimPrefix(line, "/"), " ")
	cmd := c.lookup(name)
	if cmd == nil || !cmd.allows(p) {
		reply(protocol.C("red", "Comando desconhecido. Use /ajuda."))
		return
	}
	if cmd.PlayerOnly && p == nil {
		reply(protocol.C("red", "Só jogadores."))
		return
	}
	name = strings.ToLower(name)
	if len(c.s.Hooks.Command.All()) > 0 {
		ev := &CommandEvent{Player: p, Name: name, Command: cmd.Name}
		if !cmd.Secret {
			ev.Line = strings.TrimSpace(rest)
		}
		ask(&c.s.Hooks.Command, ev)
		if ev.Cancelled {
			return
		}
	}
	cmd.Run(&CommandContext{Server: c.s, Player: p, Name: name, Args: strings.Fields(rest), Line: strings.TrimSpace(rest), reply: reply})
}

// Execute runs a console command line on the coordinator. reply is called on
// that goroutine.
func (s *Server) Execute(line string, reply func(protocol.Text)) {
	s.Post(func() { s.Commands.dispatch(nil, line, reply) })
}

func (c *Commands) complete(p *Player, req *protocol.TabCompleteRequest) {
	text := req.Text
	if !strings.HasPrefix(text, "/") {
		return
	}
	if !strings.Contains(text, " ") {
		c.completeName(p, req)
		return
	}
	name, rest, _ := strings.Cut(text[1:], " ")
	cmd := c.lookup(name)
	if cmd == nil || !cmd.allows(p) {
		return
	}
	args := strings.Fields(rest)
	if rest == "" || strings.HasSuffix(rest, " ") {
		args = append(args, "")
	}
	ctx := &CommandContext{Server: c.s, Player: p, Name: name, Args: args, Line: rest, reply: p.Message}
	var cand []string
	if cmd.Complete != nil {
		cand = cmd.Complete(ctx)
	} else if !cmd.Secret {
	players:
		for _, o := range c.s.Players() {
			if !c.s.Hooks.Listed.Run(func(h func(_, _ *Player) bool) bool { return h(p, o) }) {
				continue players
			}
			cand = append(cand, o.name)
		}
	}
	last := args[len(args)-1]
	res := &protocol.TabCompleteResponse{Transaction: req.Transaction,
		Start: int32(utf16Len(text) - utf16Len(last)), Length: int32(utf16Len(last))}
	for _, s := range cand {
		if len(s) >= len(last) && strings.EqualFold(s[:len(last)], last) {
			res.Matches = append(res.Matches, s)
		}
	}
	p.Send(res)
}

// completeName answers clients before 1.13, which get no command tree and ask
// for the command names too.
func (c *Commands) completeName(p *Player, req *protocol.TabCompleteRequest) {
	if p.Protocol() >= commandTreeProtocol {
		return
	}
	typed := strings.ToLower(req.Text[1:])
	res := &protocol.TabCompleteResponse{Transaction: req.Transaction, Start: 1, Length: int32(utf16Len(req.Text) - 1)}
	for _, n := range c.declaration(p).Commands {
		if strings.HasPrefix(n, typed) {
			res.Matches = append(res.Matches, n)
		}
	}
	p.Send(res)
}

// commandTreeProtocol is 1.13.
const commandTreeProtocol = 393

func utf16Len(s string) (n int) {
	for _, r := range s {
		if r >= 0x10000 {
			n++
		}
		n++
	}
	return
}

// cleanChat strips formatting and control characters from client text.
func cleanChat(s string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if r == '§' || unicode.IsControl(r) {
			return -1
		}
		return r
	}, s))
}
