package server

import (
	"crypto/rand"
	"sync"

	"github.com/ogudf/guilan/protocol"
)

// BarColor is the color of a boss bar.
type BarColor int32

// Boss bar colors.
const (
	BarPink BarColor = iota
	BarBlue
	BarRed
	BarGreen
	BarYellow
	BarPurple
	BarWhite
)

// BarStyle is how a boss bar is divided.
type BarStyle int32

// Boss bar styles.
const (
	BarSolid BarStyle = iota
	BarNotched6
	BarNotched10
	BarNotched12
	BarNotched20
)

// BarFlags are the effects a boss bar has on the sky and music of its viewers.
type BarFlags byte

// Boss bar flags.
const (
	BarDarkenSky BarFlags = 1 << iota
	BarBossMusic
	BarFog
)

// BossBar is a bar at the top of the screen, shared by the players added to it:
// a change reaches all of them. It stays across respawns and world changes and
// drops players who disconnect. All methods are safe from any goroutine.
type BossBar struct {
	mu       sync.Mutex
	id       protocol.UUID
	title    protocol.Text
	progress float32
	color    BarColor
	style    BarStyle
	flags    BarFlags
	viewers  map[*Player]struct{}
}

// NewBossBar creates a full, solid bar that nobody sees yet.
func NewBossBar(title protocol.Text, color BarColor) *BossBar {
	b := &BossBar{title: title, progress: 1, color: color, viewers: map[*Player]struct{}{}}
	rand.Read(b.id[:])
	b.id[6] = b.id[6]&0x0f | 0x40 // version 4
	b.id[8] = b.id[8]&0x3f | 0x80
	return b
}

// Add shows the bar to p. Call it from Hooks.Join on, not before the client has
// joined. It does nothing if p already sees it or disconnected.
func (b *BossBar) Add(p *Player) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if _, ok := b.viewers[p]; ok {
		return
	}
	// Stored before closed is read: dropBossBars either finds the bar or p is
	// already seen as closed here.
	p.bossBars.Store(b, struct{}{})
	if p.closed.Load() {
		p.bossBars.Delete(b)
		return
	}
	b.viewers[p] = struct{}{}
	p.Send(&protocol.BossBar{UUID: b.id, Action: protocol.BossAdd, Title: b.title, Health: b.progress,
		Color: int32(b.color), Division: int32(b.style), Flags: byte(b.flags)})
}

// Remove hides the bar from p.
func (b *BossBar) Remove(p *Player) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.remove(p)
}

// RemoveAll hides the bar from everyone. It can be used again.
func (b *BossBar) RemoveAll() {
	b.mu.Lock()
	defer b.mu.Unlock()
	for p := range b.viewers {
		b.remove(p)
	}
}

// remove needs b.mu.
func (b *BossBar) remove(p *Player) {
	if _, ok := b.viewers[p]; !ok {
		return
	}
	delete(b.viewers, p)
	p.bossBars.Delete(b)
	p.Send(&protocol.BossBar{UUID: b.id, Action: protocol.BossRemove})
}

// Has reports whether p sees the bar.
func (b *BossBar) Has(p *Player) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	_, ok := b.viewers[p]
	return ok
}

// Viewers lists the players who see the bar, in no particular order.
func (b *BossBar) Viewers() []*Player {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]*Player, 0, len(b.viewers))
	for p := range b.viewers {
		out = append(out, p)
	}
	return out
}

// Title of the bar.
func (b *BossBar) Title() protocol.Text {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.title
}

// Progress is how full the bar is, 0 to 1.
func (b *BossBar) Progress() float32 {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.progress
}

// Color of the bar.
func (b *BossBar) Color() BarColor {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.color
}

// Style of the bar.
func (b *BossBar) Style() BarStyle {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.style
}

// Flags of the bar.
func (b *BossBar) Flags() BarFlags {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.flags
}

// broadcast needs b.mu, which also keeps the updates in order.
func (b *BossBar) broadcast(pk protocol.BossBar) {
	pk.UUID = b.id
	for p := range b.viewers {
		p.Send(&pk)
	}
}

// SetTitle changes the text above the bar. Like the other setters, it sends
// nothing when the value does not change.
func (b *BossBar) SetTitle(title protocol.Text) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if title.JSON() == b.title.JSON() {
		return
	}
	b.title = title
	b.broadcast(protocol.BossBar{Action: protocol.BossTitle, Title: title})
}

// SetProgress fills the bar; values outside 0 to 1 are clamped.
func (b *BossBar) SetProgress(progress float32) {
	if !(progress > 0) { // NaN too
		progress = 0
	}
	progress = min(progress, 1)
	b.mu.Lock()
	defer b.mu.Unlock()
	if progress == b.progress {
		return
	}
	b.progress = progress
	b.broadcast(protocol.BossBar{Action: protocol.BossHealth, Health: progress})
}

// SetColor changes the color.
func (b *BossBar) SetColor(color BarColor) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if color == b.color {
		return
	}
	b.color = color
	b.sendStyle()
}

// SetStyle changes the divisions.
func (b *BossBar) SetStyle(style BarStyle) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if style == b.style {
		return
	}
	b.style = style
	b.sendStyle()
}

// sendStyle needs b.mu; color and style travel together.
func (b *BossBar) sendStyle() {
	b.broadcast(protocol.BossBar{Action: protocol.BossStyle, Color: int32(b.color), Division: int32(b.style)})
}

// SetFlags replaces the flags.
func (b *BossBar) SetFlags(flags BarFlags) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if flags == b.flags {
		return
	}
	b.flags = flags
	b.broadcast(protocol.BossBar{Action: protocol.BossFlags, Flags: byte(flags)})
}

// dropBossBars removes a disconnected player from its bars.
func (p *Player) dropBossBars() {
	p.bossBars.Range(func(k, _ any) bool {
		k.(*BossBar).Remove(p)
		return true
	})
}
