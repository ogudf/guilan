package server

import (
	"cmp"
	"slices"
	"sync"
	"sync/atomic"
)

// Priority orders the listeners of one hook: the highest runs first. The
// engine's own behaviour comes after all of them.
type Priority int

// The ten levels.
const (
	Lowest Priority = iota // the default
	VeryLow
	Low
	BelowNormal
	Normal
	AboveNormal
	High
	VeryHigh
	Highest
	Max
)

// Hook is the functions of one extension point. Each returns true to go on and
// false to stop: the ones after it do not run, and what the hook is about is
// refused. They run in this order:
//
//  1. those of Always, which the game cannot skip;
//  2. those of Add (plugins included), from Max to Lowest and, within one
//     priority, the last added first;
//  3. those of Default, the behaviour of the engine.
type Hook[F any] struct {
	mu                      sync.Mutex
	always, chain, defaults []hookEntry[F]
	added                   uint64
	all                     atomic.Pointer[[]F]
}

type hookEntry[F any] struct {
	level Priority
	id    uint64
	fn    F
}

// Add puts fn in the priority chain (any goroutine).
func (h *Hook[F]) Add(fn F, at ...Priority) (remove func()) {
	p := Lowest
	if len(at) > 0 {
		p = min(max(at[0], Lowest), Max)
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.added++
	id := h.added
	h.chain = append(h.chain, hookEntry[F]{p, id, fn})
	slices.SortFunc(h.chain, func(a, b hookEntry[F]) int {
		return cmp.Or(cmp.Compare(b.level, a.level), cmp.Compare(b.id, a.id))
	})
	h.build()
	return func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		h.chain = slices.DeleteFunc(h.chain, func(e hookEntry[F]) bool { return e.id == id })
		h.build()
	}
}

// Always runs fn before the chain, in the order added: for what must not be
// skipped, such as saving data or refusing cheats.
func (h *Hook[F]) Always(fn F) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.always = append(h.always, hookEntry[F]{fn: fn})
	h.build()
}

// AlwaysFirst is Always, ahead of what was already added to it.
func (h *Hook[F]) AlwaysFirst(fn F) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.always = slices.Insert(h.always, 0, hookEntry[F]{fn: fn})
	h.build()
}

// Default runs fn after the chain, in the order added.
func (h *Hook[F]) Default(fn F) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.defaults = append(h.defaults, hookEntry[F]{fn: fn})
	h.build()
}

// build stores what All returns; h.mu must be held.
func (h *Hook[F]) build() {
	var all []F
	for _, list := range [][]hookEntry[F]{h.always, h.chain, h.defaults} {
		for _, e := range list {
			all = append(all, e.fn)
		}
	}
	h.all.Store(&all)
}

// All is the functions in the order they run. Do not change the slice.
func (h *Hook[F]) All() []F {
	if all := h.all.Load(); all != nil {
		return *all
	}
	return nil
}

// Run calls each function through call until one returns false, and tells if
// none did.
func (h *Hook[F]) Run(call func(F) bool) bool {
	for _, fn := range h.All() {
		if !call(fn) {
			return false
		}
	}
	return true
}

// Pass makes a function that never stops the chain.
func Pass[A any](fn func(A)) func(A) bool {
	return func(a A) bool { fn(a); return true }
}

// Pass2 is Pass with two arguments.
func Pass2[A, B any](fn func(A, B)) func(A, B) bool {
	return func(a A, b B) bool { fn(a, b); return true }
}

// ask runs a hook about something that can be cancelled.
func ask[E interface{ SetCancelled() }](h *Hook[func(E) bool], ev E) {
	if !h.Run(func(fn func(E) bool) bool { return fn(ev) }) {
		ev.SetCancelled()
	}
}

// tell runs a hook that only tells what happened; guard, if set, isolates
// each function.
func tell[A any](h *Hook[func(A) bool], a A, guard func(func())) {
	h.Run(func(fn func(A) bool) (ok bool) {
		if guard == nil {
			return fn(a)
		}
		ok = true
		guard(func() { ok = fn(a) })
		return ok
	})
}

// tell2 is tell with two arguments.
func tell2[A, B any](h *Hook[func(A, B) bool], a A, b B, guard func(func())) {
	h.Run(func(fn func(A, B) bool) (ok bool) {
		if guard == nil {
			return fn(a, b)
		}
		ok = true
		guard(func() { ok = fn(a, b) })
		return ok
	})
}

// Pass3 is Pass with three arguments.
func Pass3[A, B, C any](fn func(A, B, C)) func(A, B, C) bool {
	return func(a A, b B, c C) bool { fn(a, b, c); return true }
}
