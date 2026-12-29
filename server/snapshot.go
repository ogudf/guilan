package server

import (
	"maps"
	"runtime"
	"time"

	mcnet "github.com/ogudf/guilan/net"
	"github.com/ogudf/guilan/protocol"
)

// PlayerInfo describes an online player for panels.
type PlayerInfo struct {
	Name     string
	UUID     protocol.UUID
	IP       string
	World    string
	Ping     int
	GameMode protocol.GameMode
	Protocol int32
	Virtual  bool
	Isolated bool
	Info     map[string]string // set with Player.SetInfo ("zona", "violacoes")
}

// WorldInfo describes a world; updated twice a second by the world.
type WorldInfo struct {
	Name              string
	Players, Entities int
	TPS               float64
	TickTime          time.Duration // average work per tick
}

// Snapshot is a copy of the server state.
type Snapshot struct {
	Time       time.Time
	Uptime     time.Duration
	TPS        float64 // of the slowest world
	Players    []PlayerInfo
	Worlds     []WorldInfo
	Threads    mcnet.ThreadStats
	HeapBytes  uint64
	Goroutines int
}

// Snapshot is safe to call from any goroutine and never blocks the game.
func (s *Server) Snapshot() Snapshot {
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	out := Snapshot{Time: time.Now(), Uptime: time.Since(s.since), TPS: TickRate,
		HeapBytes: mem.HeapAlloc, Goroutines: runtime.NumGoroutine()}
	if s.opt.Threads != nil {
		out.Threads = s.opt.Threads()
	}
	for _, w := range s.worldList() {
		st := *w.stats.Load()
		out.TPS = min(out.TPS, st.TPS)
		out.Worlds = append(out.Worlds, st)
	}
	for _, p := range s.Players() {
		i := PlayerInfo{Name: p.name, UUID: p.uuid, IP: p.IP(), Ping: p.Ping(), GameMode: p.GameMode(),
			Protocol: p.Protocol(), Virtual: p.virtual, Isolated: p.isolated.Load()}
		if w := p.World(); w != nil {
			i.World = w.name
		}
		p.mu.Lock()
		i.Info = maps.Clone(p.info)
		p.mu.Unlock()
		out.Players = append(out.Players, i)
	}
	return out
}
