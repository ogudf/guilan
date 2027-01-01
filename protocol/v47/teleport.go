package v47

import (
	"math"
	"sync"

	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
)

// Pending are the teleports a client has not answered. These releases have no
// Teleport Confirm: they send back the position they were put at, and that
// packet stands for it.
type Pending struct {
	mu   sync.Mutex
	list []teleport
}

type teleport struct {
	id int32
	at p.Vec3
}

// maxPending bounds the teleports never answered.
const maxPending = 16

type pendingKey struct{}

// Teleports are the pending ones of a connection.
func Teleports(c *v110.Codec) *Pending {
	return c.Local(pendingKey{}, func() any { return &Pending{} }).(*Pending)
}

// Sent records a teleport.
func (t *Pending) Sent(id int32, at p.Vec3) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if len(t.list) == maxPending {
		t.list = t.list[1:]
	}
	t.list = append(t.list, teleport{id, at})
}

// Answer is the confirm a position stands for; false if it answers none.
func (t *Pending) Answer(at p.Vec3) (*p.TeleportConfirm, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	near := func(a, b float64) bool { return math.Abs(a-b) < 1e-3 }
	for i, v := range t.list {
		if near(v.at.X, at.X) && near(v.at.Y, at.Y) && near(v.at.Z, at.Z) {
			t.list = t.list[i+1:]
			return &p.TeleportConfirm{ID: v.id}, true
		}
	}
	return nil, false
}
