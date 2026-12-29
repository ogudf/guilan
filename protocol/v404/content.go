package v404

import (
	"sync"
	"sync/atomic"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
)

// Use makes d take its numbers of blocks, items and tags from content, asked
// once per protocol number.
func Use(d *v110.Dialect, content func(protocol int32) *Content) {
	type numbers struct {
		*Content
		protocol int32
		states   []uint16 // wire state by guilan state, stand-ins resolved
	}
	var cache sync.Map // protocol -> *numbers
	// The last one asked: State runs for every block of a chunk, and hashing
	// the protocol in cache each time was most of the cost of a chunk packet.
	var last atomic.Pointer[numbers]
	of := func(c *v110.Codec) *numbers {
		if n := last.Load(); n != nil && n.protocol == c.Protocol() {
			return n
		}
		if v, ok := cache.Load(c.Protocol()); ok {
			last.Store(v.(*numbers))
			return v.(*numbers)
		}
		n := &numbers{Content: content(c.Protocol()), protocol: c.Protocol(), states: make([]uint16, mcdata.States())}
		for i := range n.states {
			n.states[i] = n.state(c.Protocol(), uint16(i))
		}
		v, _ := cache.LoadOrStore(c.Protocol(), n)
		return v.(*numbers)
	}

	d.State = func(c *v110.Codec, s uint16) int32 {
		n := of(c)
		if int(s) < len(n.states) {
			return int32(n.states[s])
		}
		return int32(n.state(c.Protocol(), s))
	}
	d.Item = func(c *v110.Codec, id int32) (int32, int16) {
		n := of(c)
		name := mcdata.ItemName(id)
		if as := mcdata.Show(mcdata.ItemContent, c.Protocol(), name); as != name {
			id = v110.LookupItem(as)
		}
		// Newer block items are their own where the table has them.
		if int(id) >= len(n.Item) || id >= mcdata.ExtBase && n.Item[id] == 0 {
			id = mcdata.LegacyItem(id)
		}
		if id <= 0 || int(id) >= len(n.Item) {
			return 0, 0
		}
		return n.Item[id], 0
	}
	const s = p.StatePlay
	v110.On(d, s, func(c *v110.Codec, v *p.BlockAction) ([][]byte, error) {
		id := v.Block
		if state, ok := mcdata.LookupState(blockNames()[v.Block]); ok {
			t := of(c).BlockID
			state = mcdata.ShowState(c.Protocol(), state)
			if int(state) >= len(t) {
				state = mcdata.Legacy(state)
			}
			if int(state) < len(t) {
				id = t[state]
			}
		}
		w := c.Packet("block_action")
		d.WritePosition(w, v.Pos)
		w.Byte(c.Instrument(blockNames()[v.Block], v.A))
		w.Byte(v.B)
		w.VarInt(id)
		return v110.One(w)
	})
	v110.On(d, s, func(c *v110.Codec, _ *p.UpdateTags) ([][]byte, error) {
		w := c.Packet("tags")
		w.Bytes(of(c).Tags)
		return v110.One(w)
	})
	d.ReadSlot = func(c *v110.Codec, r *p.Reader) p.ItemStack { return readSlot(c, r, of(c).ItemBack) }
	d.WriteSlot = func(c *v110.Codec, w *p.Writer, s p.ItemStack) { writeSlot(c, w, s, of(c).ItemBack) }
}

func (n *Content) state(protocol int32, s uint16) uint16 {
	// Tables of releases with newer blocks reach their states.
	s = mcdata.ShowState(protocol, s)
	if int(s) >= len(n.State) {
		s = mcdata.ShowState(protocol, mcdata.Legacy(s))
	}
	if int(s) >= len(n.State) {
		return 0
	}
	v := n.State[s]
	if other, ok := mcdata.StandIn(s); ok && v == 0 {
		v = n.State[other]
	}
	return v
}

var blockNames = sync.OnceValue(func() map[int32]string {
	m := map[int32]string{}
	for s := range mcdata.States() {
		m[mcdata.BlockID(uint16(s))] = mcdata.BlockName(uint16(s))
	}
	return m
})
