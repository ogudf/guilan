package auth

import (
	"context"
	"errors"
	"log/slog"
	"runtime"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/ogudf/guilan/protocol"
)

const (
	// LoginTimeout is how long a player may stay in the login room.
	LoginTimeout = 60 * time.Second
	// MaxAttempts failed commands disconnect the player.
	MaxAttempts = 5

	minPassword = 6
	maxPassword = 72 // bcrypt limit, in bytes
)

// Accounts implements /registrar, /login and /senha.
type Accounts struct {
	store   *Store
	mojang  *Mojang
	log     *slog.Logger
	workers chan struct{} // bounds concurrent bcrypt
	cost    int
}

// NewAccounts builds the service. log may be nil.
func NewAccounts(store *Store, mojang *Mojang, log *slog.Logger) *Accounts {
	if log == nil {
		log = slog.Default()
	}
	return &Accounts{store: store, mojang: mojang, log: log, cost: bcrypt.DefaultCost,
		workers: make(chan struct{}, max(1, runtime.NumCPU()/2))}
}

// Gate is the login state of one unauthenticated player. Its methods are safe
// for concurrent use; Prompt and Command block (database, bcrypt) and must run
// outside the game goroutine.
type Gate struct {
	a        *Accounts
	nick     string
	deadline time.Time

	mu     sync.Mutex
	busy   bool
	done   bool
	failed int
}

// Gate starts the 60 s login window of nick.
func (a *Accounts) Gate(nick string) *Gate {
	return &Gate{a: a, nick: nick, deadline: time.Now().Add(LoginTimeout)}
}

// Remaining is the time left to authenticate; at zero the caller kicks.
func (g *Gate) Remaining() time.Duration { return max(0, time.Until(g.deadline)) }

// Reply is the outcome of a command.
type Reply struct {
	Message       protocol.Text // empty if there is nothing to say
	Authenticated bool          // release the player from the login room
	Kick          bool          // disconnect showing Message
	Registered    bool          // Owner saved a password: drop the invitation
}

func red(s string) Reply { return Reply{Message: protocol.C("red", s)} }

const (
	usageRegister = "Use /registrar <senha> <senha>"
	usageLogin    = "Use /login <senha>"
	unavailable   = "Contas indisponíveis no momento. Tente novamente em instantes."
)

// Prompt tells the player which command to use.
func (g *Gate) Prompt(ctx context.Context) protocol.Text {
	premium, acc, found, err := g.a.find(ctx, g.nick)
	switch {
	case err != nil:
		return protocol.C("red", unavailable)
	case premium != "" && (!found || acc.PremiumID != premium):
		return protocol.C("red", ownerOnly)
	case found:
		return protocol.C("yellow", usageLogin)
	}
	return protocol.C("yellow", usageRegister)
}

// find returns the Mojang ID of nick and its account. The ID is empty if the
// nick is not original or its owner never played here. It fails if either source cannot answer.
func (a *Accounts) find(ctx context.Context, nick string) (premium string, acc Account, found bool, err error) {
	e, err := a.mojang.lookup(ctx, nick)
	if err != nil {
		return "", acc, false, err
	}
	if e.Found {
		seen, err := a.store.seen(ctx, nick, e.ID)
		if err != nil {
			return "", acc, false, err
		}
		if seen {
			premium = e.ID
		}
	}
	acc, found, err = a.store.account(ctx, nick)
	return premium, acc, found, err
}

// Command handles one chat line typed in the login room. The line holds the
// password and must never be logged or echoed.
func (g *Gate) Command(ctx context.Context, line string) Reply {
	fields := strings.Fields(line)
	var cmd string
	if len(fields) > 0 {
		cmd = strings.ToLower(fields[0])
	}
	if cmd != "/registrar" && cmd != "/login" {
		return red("Entre primeiro: " + usageLogin + " ou " + usageRegister)
	}
	g.mu.Lock()
	switch {
	case g.done || g.busy:
		g.mu.Unlock()
		return Reply{}
	case g.failed >= MaxAttempts:
		g.mu.Unlock()
		return tooMany()
	case g.Remaining() == 0:
		g.mu.Unlock()
		return Reply{Message: protocol.C("red", "Tempo de login esgotado."), Kick: true}
	}
	g.busy = true
	g.mu.Unlock()

	var r Reply
	var wrong bool
	defer func() {
		g.mu.Lock()
		g.busy = false
		g.mu.Unlock()
	}()
	if cmd == "/registrar" {
		r, wrong = g.a.register(ctx, g.nick, fields[1:])
	} else {
		r, wrong = g.a.login(ctx, g.nick, fields[1:])
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	g.done = r.Authenticated
	if wrong {
		if g.failed++; g.failed >= MaxAttempts {
			return tooMany()
		}
	}
	return r
}

func tooMany() Reply {
	return Reply{Message: protocol.C("red", "Muitas tentativas incorretas."), Kick: true}
}

// register and login report wrong=true when the attempt counts as a failure.

func checkPassword(nick, usage string, args []string) string {
	switch {
	case len(args) != 2:
		return usage
	case args[0] != args[1]:
		return "As senhas não são iguais."
	case len(args[0]) < minPassword:
		return "A senha precisa de pelo menos 6 caracteres."
	case len(args[0]) > maxPassword:
		return "Senha longa demais."
	case strings.EqualFold(args[0], nick):
		return "A senha não pode ser o seu nick."
	}
	return ""
}

var errBusy = errors.New("auth: busy")

func (a *Accounts) hashPassword(ctx context.Context, password string) (string, error) {
	if !a.acquire(ctx) {
		return "", errBusy
	}
	defer func() { <-a.workers }()
	h, err := bcrypt.GenerateFromPassword([]byte(password), a.cost)
	return string(h), err
}

const (
	ownerOnly = "Este nick é original e não tem senha. Entre uma vez pela conta original para criar."
	taken     = "Este nick já está registrado. " + usageLogin
)

func (a *Accounts) register(ctx context.Context, nick string, args []string) (r Reply, wrong bool) {
	if msg := checkPassword(nick, usageRegister, args); msg != "" {
		return red(msg), true
	}
	premium, _, found, err := a.find(ctx, nick)
	switch {
	case err != nil:
		return a.fail(nick, err), false
	case premium != "":
		return red(ownerOnly), false
	case found:
		return red(taken), false
	}
	h, err := a.hashPassword(ctx, args[0])
	if err != nil {
		return a.fail(nick, err), false
	}
	switch err := a.store.create(ctx, nick, h); {
	case errors.Is(err, ErrExists):
		return red(taken), false
	case err != nil:
		return a.fail(nick, err), false
	}
	a.log.Info("password saved", "nick", nick)
	return Reply{Message: protocol.C("green", "Conta registrada. Bom jogo!"), Authenticated: true}, false
}

func (a *Accounts) login(ctx context.Context, nick string, args []string) (r Reply, wrong bool) {
	if len(args) != 1 || len(args[0]) > maxPassword {
		return red(usageLogin), true
	}
	premium, acc, found, err := a.find(ctx, nick)
	switch {
	case err != nil:
		return a.fail(nick, err), false
	case premium != "" && (!found || acc.PremiumID != premium):
		// Includes non premium accounts made before the nick became original.
		return red(ownerOnly), false
	case !found:
		return red("Nick não registrado. " + usageRegister), false
	}
	if !a.acquire(ctx) {
		return red("Servidor ocupado. Tente novamente."), false
	}
	err = bcrypt.CompareHashAndPassword([]byte(acc.Hash), []byte(args[0]))
	<-a.workers
	if err != nil {
		return red("Senha incorreta."), true
	}
	return Reply{Message: protocol.C("green", "Login feito. Bom jogo!"), Authenticated: true}, false
}

func (a *Accounts) acquire(ctx context.Context) bool {
	select {
	case a.workers <- struct{}{}:
		return true
	case <-ctx.Done():
		return false
	}
}

func (a *Accounts) fail(nick string, err error) Reply {
	a.log.Warn("account operation failed", "nick", nick, "err", err)
	return red(unavailable)
}
