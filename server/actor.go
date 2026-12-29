package server

import (
	"log/slog"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"
)

// TickRate is the simulation rate of every actor.
const (
	TickRate = 20
	tickTime = time.Second / TickRate
)

// actor is a goroutine with a mailbox and a 20 TPS tick. post never blocks, so
// actors cannot deadlock each other; network producers are bounded by the per
// player inbox.
type actor struct {
	name string
	log  *slog.Logger

	mu                        sync.Mutex
	queue                     []func()
	started, closing, stopped bool
	wake, done                chan struct{}

	busy atomic.Int64 // unix nanos when the current job started, 0 idle
}

func newActor(name string, log *slog.Logger) *actor {
	return &actor{name: name, log: log, wake: make(chan struct{}, 1), done: make(chan struct{})}
}

// post queues fn; false if the actor has stopped.
func (a *actor) post(fn func()) bool {
	a.mu.Lock()
	if a.stopped {
		a.mu.Unlock()
		return false
	}
	a.queue = append(a.queue, fn)
	a.mu.Unlock()
	a.poke()
	return true
}

func (a *actor) poke() {
	select {
	case a.wake <- struct{}{}:
	default:
	}
}

// start runs the loop. after runs following every job and tick.
func (a *actor) start(tick, after func(), panicked func(any)) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.started || a.stopped {
		return
	}
	a.started = true
	run := func(fn func()) {
		a.busy.Store(time.Now().UnixNano())
		defer a.busy.Store(0)
		a.guard(fn, panicked)
		if after != nil {
			a.guard(after, panicked)
		}
	}
	go func() {
		defer close(a.done)
		t := time.NewTicker(tickTime)
		defer t.Stop()
		for {
			select {
			case <-a.wake:
			case <-t.C:
				if tick != nil {
					run(tick)
				}
			}
			for {
				a.mu.Lock()
				jobs := a.queue
				a.queue = nil
				if len(jobs) == 0 {
					a.stopped = a.stopped || a.closing
					exit := a.stopped
					a.mu.Unlock()
					if exit {
						return
					}
					break
				}
				a.mu.Unlock()
				for _, j := range jobs {
					run(j)
				}
			}
		}
	}()
}

func (a *actor) guard(fn func(), panicked func(any)) {
	defer func() {
		if r := recover(); r != nil {
			a.log.Error("panic recovered", "actor", a.name, "panic", r, "stack", string(debug.Stack()))
			if panicked != nil {
				defer func() {
					if r2 := recover(); r2 != nil {
						a.log.Error("panic in panic handler", "actor", a.name, "panic", r2)
					}
				}()
				panicked(r)
			}
		}
	}()
	fn()
}

// stop makes the actor exit once its mailbox is empty. It does not wait.
func (a *actor) stop() {
	a.mu.Lock()
	a.closing = true
	a.stopped = a.stopped || !a.started
	a.mu.Unlock()
	a.poke()
}

// wait blocks until a started actor exits, up to d.
func (a *actor) wait(d time.Duration) {
	a.mu.Lock()
	started := a.started
	a.mu.Unlock()
	if !started {
		return
	}
	select {
	case <-a.done:
	case <-time.After(d):
		a.log.Warn("actor did not stop", "actor", a.name)
	}
}

type timer struct {
	at, every int64
	fn        func()
	dead      bool
}

// timers is a tick based scheduler owned by one actor.
type timers struct {
	now  int64
	list []*timer
}

func (t *timers) add(delay, every int, fn func()) (cancel func()) {
	x := &timer{at: t.now + int64(max(delay, 1)), every: int64(every), fn: fn}
	t.list = append(t.list, x)
	return func() { x.dead = true }
}

func (t *timers) tick(a *actor, panicked func(any)) {
	t.now++
	due := t.list
	t.list = nil
	var keep []*timer
	for _, x := range due {
		if x.dead {
			continue
		}
		if x.at <= t.now {
			a.guard(x.fn, panicked)
			if x.every <= 0 || x.dead {
				continue
			}
			x.at = t.now + x.every
		}
		keep = append(keep, x)
	}
	t.list = append(keep, t.list...) // plus timers added while running
}
