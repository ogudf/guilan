package mcnet

import (
	"bytes"
	"log/slog"
	"runtime"
	"runtime/debug"
	"slices"
	"sync"
	"time"

	"github.com/ogudf/guilan/protocol"
)

// GroupSize is how many sessions share a thread.
const GroupSize = 6

// Per second budgets of one session. Exceeding the soft ones isolates it;
// the hard ones disconnect.
const (
	softPackets = 400
	softBytes   = 256 << 10
	softCPU     = 150 * time.Millisecond // decoding
	softPenalty = 20
	kickPackets = 3000 // per accounting window
	kickBytes   = 2 << 20

	calmToReturn = 10 // seconds
	maxOffences  = 3

	framesPerPass   = 32
	isolatedFrames  = 2 // per 50ms
	packetsPerPass  = 256
	bytesPerPass    = 256 << 10
	accountInterval = time.Second
	housekeeping    = 50 * time.Millisecond
)

type usage struct {
	since    time.Time
	cpu      time.Duration
	calm     int
	offences int
	allowed  int // frames left for an isolated session in this interval
}

// ThreadStats describes the group threads.
type ThreadStats struct {
	Groups, Isolated, Sessions int
}

type scheduler struct {
	log *slog.Logger

	mu     sync.Mutex
	groups []*group
}

type group struct {
	sched    *scheduler
	isolated bool
	wakeup   chan struct{}
	join     []*Session // guarded by sched.mu
	count    int        // guarded by sched.mu: members plus joiners
	members  []*Session // owned by the group goroutine
}

func (g *group) poke() {
	select {
	case g.wakeup <- struct{}{}:
	default:
	}
}

// assign puts s on a shared thread with room, or a dedicated isolated one.
func (sc *scheduler) assign(s *Session, isolated bool) {
	sc.mu.Lock()
	defer sc.mu.Unlock()
	var g *group
	if !isolated {
		for _, o := range sc.groups {
			if !o.isolated && o.count < GroupSize {
				g = o
				break
			}
		}
	}
	if g == nil {
		g = &group{sched: sc, isolated: isolated, wakeup: make(chan struct{}, 1)}
		sc.groups = append(sc.groups, g)
		go g.run()
	}
	g.join = append(g.join, s)
	g.count++
	s.group.Store(g)
	g.poke()
}

func (sc *scheduler) stats() (st ThreadStats) {
	sc.mu.Lock()
	defer sc.mu.Unlock()
	for _, g := range sc.groups {
		if g.isolated {
			st.Isolated++
		} else {
			st.Groups++
		}
		st.Sessions += g.count
	}
	return
}

// run owns one OS thread. The goroutine never unlocks it, so the thread (and a
// lowered priority) is destroyed when the group ends.
func (g *group) run() {
	runtime.LockOSThread()
	if g.isolated {
		lowerPriority()
	}
	t := time.NewTicker(housekeeping)
	defer t.Stop()
	for {
		tick := false
		select {
		case <-g.wakeup:
		case <-t.C:
			tick = true
		}
		// Round robin: one bounded slice per session until no one has work.
		// Joiners and ticks are taken on every pass: a group that never runs
		// out of work must not starve them.
		for more := true; more; {
			g.absorb()
			select {
			case <-t.C:
				tick = true
			default:
			}
			more = false
			for _, s := range slices.Clone(g.members) {
				if g.serve(s, tick) {
					more = true
				}
			}
			tick = false
		}

		g.sched.mu.Lock()
		if g.count == 0 {
			g.sched.groups = slices.DeleteFunc(g.sched.groups, func(o *group) bool { return o == g })
			g.sched.mu.Unlock()
			return
		}
		g.sched.mu.Unlock()
	}
}

// absorb makes members of the sessions assigned to g since the last call.
func (g *group) absorb() {
	g.sched.mu.Lock()
	defer g.sched.mu.Unlock()
	g.members = append(g.members, g.join...)
	g.join = nil
}

func (g *group) leave(s *Session) {
	g.members = slices.DeleteFunc(g.members, func(o *Session) bool { return o == s })
	g.sched.mu.Lock()
	g.count--
	g.sched.mu.Unlock()
}

func (g *group) drop(s *Session) {
	g.leave(s)
	defer close(s.detached)
	defer func() {
		if r := recover(); r != nil {
			g.sched.log.Error("panic closing session", "panic", r, "stack", string(debug.Stack()))
		}
	}()
	s.receiver().Closed()
}

// move hands the session to another thread; only its owner may call it.
func (g *group) move(s *Session, isolated bool) {
	s.isolated.Store(isolated)
	s.receiver().SetIsolated(isolated)
	g.leave(s)
	g.sched.assign(s, isolated)
}

// serve does a bounded amount of work for s and reports whether more is ready.
func (g *group) serve(s *Session, tick bool) (more bool) {
	if !slices.Contains(g.members, s) {
		return false
	}
	defer func() {
		if r := recover(); r != nil {
			s.log.Error("panic serving session", "ip", s.ip, "panic", r, "stack", string(debug.Stack()))
			s.Close()
			more = false
		}
	}()
	select {
	case <-s.done:
		g.drop(s)
		return false
	default:
	}
	if tick {
		s.use.allowed = isolatedFrames
	}
	if g.account(s) {
		return false
	}
	in := g.decode(s)
	out := g.encode(s)
	return in || out
}

// account applies the per second budgets; true if s left this group.
func (g *group) account(s *Session) bool {
	now := time.Now()
	if now.Sub(s.use.since) < accountInterval {
		return false
	}
	s.use.since = now
	packets, size, penalty := s.inPackets.Swap(0), s.inBytes.Swap(0), s.penalty.Swap(0)
	cpu := s.use.cpu
	s.use.cpu = 0
	abusive := packets > softPackets || size > softBytes || cpu > softCPU || penalty > softPenalty
	switch {
	case abusive && !g.isolated:
		if s.use.offences++; s.use.offences > maxOffences {
			s.log.Warn("repeated abuse, disconnecting", "ip", s.ip)
			s.Close()
			return false
		}
		s.log.Warn("session isolated", "ip", s.ip, "packets", packets, "bytes", size, "cpu", cpu, "penalty", penalty)
		s.use.calm = 0
		g.move(s, true)
		return true
	case g.isolated:
		if dropped := s.dropped.Swap(0); abusive || dropped > 0 {
			s.use.calm = 0
		} else if s.use.calm++; s.use.calm >= calmToReturn {
			g.move(s, false)
			return true
		}
	}
	return false
}

func (g *group) decode(s *Session) (more bool) {
	limit := framesPerPass
	if g.isolated {
		limit = s.use.allowed
	}
	if s.pending != nil {
		if !s.receiver().Packet(s.pending) {
			return false // retried on the next wake or tick
		}
		s.pending = nil
	}
	start := time.Now()
	defer func() { s.use.cpu += time.Since(start) }()
	for i := 0; i < limit; i++ {
		var data []byte
		select {
		case data = <-s.raw:
		default:
			return false
		}
		if g.isolated {
			s.use.allowed--
		}
		data, err := inflate(data, s.threshold)
		var p protocol.Packet
		if err == nil {
			p, err = s.codec.Decode(protocol.StatePlay, data)
		}
		if err != nil {
			s.log.Info("bad packet", "ip", s.ip, "err", err)
			s.Close()
			return false
		}
		if p == nil || !s.receiver().Filter(p) {
			continue
		}
		if !s.receiver().Packet(p) {
			s.pending = p
			return false
		}
	}
	return !g.isolated && len(s.raw) > 0
}

func (g *group) encode(s *Session) (more bool) {
	// Only this goroutine sends on wire, so a free slot stays free.
	if s.finishing || len(s.wire) == cap(s.wire) {
		return false
	}
	var buf bytes.Buffer
	for i := 0; i < packetsPerPass && buf.Len() < bytesPerPass; i++ {
		var p protocol.Packet
		select {
		case p = <-s.out:
		default:
			i = packetsPerPass
			continue
		}
		if _, ok := p.(closeAfter); ok {
			s.finishing = true
			break
		}
		frames, err := s.codec.Encode(protocol.StatePlay, p)
		if err != nil {
			s.log.Error("encode", "err", err)
			s.Close()
			return false
		}
		for _, f := range frames {
			if err := WriteFrame(&buf, f, s.threshold); err != nil {
				s.log.Error("frame", "err", err)
				s.Close()
				return false
			}
		}
	}
	if buf.Len() > 0 {
		s.wire <- buf.Bytes()
	}
	if s.finishing {
		close(s.wire)
		return false
	}
	return len(s.out) > 0 && len(s.wire) < cap(s.wire)
}
