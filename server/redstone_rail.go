package server

import (
	"slices"
	"strings"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
)

// rail is the connections of a rail, for laying out its shape.
type rail struct {
	w        *World
	pos      protocol.BlockPos
	state    uint16
	straight bool // only the plain rail curves
	links    []protocol.BlockPos
}

func (w *World) isRailAt(p protocol.BlockPos) bool { return isRail(mcdata.BlockName(w.Block(p))) }

func (w *World) railAt(p protocol.BlockPos) *rail {
	s := w.Block(p)
	r := &rail{w: w, pos: p, state: s, straight: mcdata.BlockName(s) != "rail"}
	r.connect(mcdata.Property(s, "shape"))
	return r
}

// railNear is the rail at p, or a step above or below it.
func (w *World) railNear(p protocol.BlockPos) *rail {
	for _, q := range []protocol.BlockPos{p, up.from(p), down.from(p)} {
		if w.isRailAt(q) {
			return w.railAt(q)
		}
	}
	return nil
}

func slope(shape string) (direction, bool) {
	name, ok := strings.CutPrefix(shape, "ascending_")
	return directionNamed(name), ok
}

func (r *rail) connect(shape string) {
	p := r.pos
	switch shape {
	case "north_south":
		r.links = []protocol.BlockPos{north.from(p), south.from(p)}
	case "east_west":
		r.links = []protocol.BlockPos{west.from(p), east.from(p)}
	case "ascending_east":
		r.links = []protocol.BlockPos{west.from(p), up.from(east.from(p))}
	case "ascending_west":
		r.links = []protocol.BlockPos{up.from(west.from(p)), east.from(p)}
	case "ascending_north":
		r.links = []protocol.BlockPos{up.from(north.from(p)), south.from(p)}
	case "ascending_south":
		r.links = []protocol.BlockPos{north.from(p), up.from(south.from(p))}
	default: // curves: south_east, south_west, north_west, north_east
		a, b, _ := strings.Cut(shape, "_")
		r.links = []protocol.BlockPos{directionNamed(b).from(p), directionNamed(a).from(p)}
	}
}

func (r *rail) linksTo(p protocol.BlockPos) bool {
	return slices.ContainsFunc(r.links, func(q protocol.BlockPos) bool { return q.X == p.X && q.Z == p.Z })
}

func (r *rail) soften() {
	var kept []protocol.BlockPos
	for _, q := range r.links {
		if n := r.w.railNear(q); n != nil && n.linksTo(r.pos) {
			kept = append(kept, n.pos)
		}
	}
	r.links = kept
}

func (r *rail) accepts(o *rail) bool { return r.linksTo(o.pos) || len(r.links) != 2 }

// ascend turns a straight shape into a slope where the next rail is higher.
func (r *rail) ascend(shape string) string {
	w, p := r.w, r.pos
	switch shape {
	case "north_south":
		for _, d := range []direction{north, south} {
			if w.isRailAt(up.from(d.from(p))) {
				shape = "ascending_" + d.name
			}
		}
	case "east_west":
		for _, d := range []direction{east, west} {
			if w.isRailAt(up.from(d.from(p))) {
				shape = "ascending_" + d.name
			}
		}
	}
	return shape
}

func (r *rail) set(shape string) {
	r.state = mcdata.With(r.state, "shape", shape)
	r.w.change(r.pos, r.state, updateAll)
}

func (r *rail) connectTo(o *rail) {
	r.links = append(r.links, o.pos)
	p := r.pos
	n, s, wst, e := r.linksTo(north.from(p)), r.linksTo(south.from(p)), r.linksTo(west.from(p)), r.linksTo(east.from(p))
	shape := ""
	if n || s {
		shape = "north_south"
	}
	if wst || e {
		shape = "east_west"
	}
	if !r.straight {
		switch {
		case s && e && !n && !wst:
			shape = "south_east"
		case s && wst && !n && !e:
			shape = "south_west"
		case n && wst && !s && !e:
			shape = "north_west"
		case n && e && !s && !wst:
			shape = "north_east"
		}
	}
	if shape = r.ascend(shape); shape == "" {
		shape = "north_south"
	}
	r.set(shape)
}

func (r *rail) hasNeighbor(p protocol.BlockPos) bool {
	n := r.w.railNear(p)
	if n == nil {
		return false
	}
	n.soften()
	return n.accepts(r)
}

func (r *rail) place(signal, first bool, fallback string) {
	p := r.pos
	n, s := r.hasNeighbor(north.from(p)), r.hasNeighbor(south.from(p))
	wst, e := r.hasNeighbor(west.from(p)), r.hasNeighbor(east.from(p))
	ns, we := n || s, wst || e
	se, sw, ne, nw := s && e, s && wst, n && e, n && wst
	shape := ""
	if ns && !we {
		shape = "north_south"
	}
	if we && !ns {
		shape = "east_west"
	}
	if !r.straight {
		switch {
		case se && !n && !wst:
			shape = "south_east"
		case sw && !n && !e:
			shape = "south_west"
		case nw && !s && !e:
			shape = "north_west"
		case ne && !s && !wst:
			shape = "north_east"
		}
	}
	if shape == "" {
		switch {
		case ns && we:
			shape = fallback
		case ns:
			shape = "north_south"
		case we:
			shape = "east_west"
		}
		if !r.straight {
			// A junction switches with power.
			corners := []struct {
				on    bool
				shape string
			}{{nw, "north_west"}, {ne, "north_east"}, {sw, "south_west"}, {se, "south_east"}}
			if signal {
				corners = []struct {
					on    bool
					shape string
				}{{se, "south_east"}, {sw, "south_west"}, {ne, "north_east"}, {nw, "north_west"}}
			}
			for _, c := range corners {
				if c.on {
					shape = c.shape
				}
			}
		}
	}
	if shape = r.ascend(shape); shape == "" {
		shape = fallback
	}
	r.connect(shape)
	want := mcdata.With(r.state, "shape", shape)
	changed := r.w.Block(p) != want
	r.state = want
	if !first && !changed {
		return
	}
	r.w.change(p, want, updateAll)
	for _, q := range slices.Clone(r.links) {
		if o := r.w.railNear(q); o != nil {
			o.soften()
			if o.accepts(r) {
				o.connectTo(r)
			}
		}
	}
}

func (w *World) placeRail(p protocol.BlockPos, s uint16, name string, moved bool) {
	if !w.holdsRigid(down.from(p)) {
		return
	}
	w.railAt(p).place(w.powered(p), true, mcdata.Property(s, "shape"))
	if name != "rail" {
		w.neighborChanged(p, w.Block(p), name)
	}
	if name == "detector_rail" {
		w.checkDetectorRail(p, w.Block(p))
	}
}

func (w *World) removeRail(p protocol.BlockPos, s uint16, name string) {
	if _, ok := slope(mcdata.Property(s, "shape")); ok {
		w.updateNeighborsAt(up.from(p), name)
	}
	if name != "rail" {
		w.updateAndBelow(p, name)
	}
}

func (w *World) railChanged(p protocol.BlockPos, s uint16, name, source string) {
	d, sloped := slope(mcdata.Property(s, "shape"))
	if !w.holdsRigid(down.from(p)) || sloped && !w.holdsRigid(d.from(p)) {
		w.destroy(p, updateAll)
		return
	}
	switch name {
	case "rail":
		if !signalSource(source) {
			return
		}
		r, n := w.railAt(p), 0
		for _, d := range horizontal {
			if w.railNear(d.from(p)) != nil {
				n++
			}
		}
		if n == 3 {
			r.place(w.powered(p), false, mcdata.Property(s, "shape"))
		}
	case "powered_rail", "activator_rail":
		on := w.powered(p) || w.railSignal(p, s, true, 0) || w.railSignal(p, s, false, 0)
		if on == is(s, "powered") {
			return
		}
		w.change(p, with(s, "powered", on), updateAll)
		w.updateNeighborsAt(down.from(p), name)
		if sloped {
			w.updateNeighborsAt(up.from(p), name)
		}
	}
}

// railSignal follows a powered rail up to eight rails one way looking for one
// that gets power itself.
func (w *World) railSignal(p protocol.BlockPos, s uint16, forward bool, depth int) bool {
	if depth >= 8 {
		return false
	}
	q, below := p, true
	shape := mcdata.Property(s, "shape")
	axis := shape
	d := east
	switch shape {
	case "north_south":
		d = north
		if forward {
			d = south
		}
	case "east_west":
		if forward {
			d = west
		}
	default:
		rise, _ := slope(shape)
		d = rise
		if rise == east || rise == west {
			axis = "east_west"
			d = east
			if forward {
				d = west
			}
		} else {
			axis = "north_south"
			d = north
			if forward {
				d = south
			}
		}
		if d == rise {
			q, below = up.from(q), false
		}
	}
	q = d.from(q)
	name := mcdata.BlockName(w.Block(p))
	same := func(q protocol.BlockPos) bool {
		o := w.Block(q)
		if mcdata.BlockName(o) != name {
			return false
		}
		mine := mcdata.Property(o, "shape")
		ew := mine == "east_west" || mine == "ascending_east" || mine == "ascending_west"
		if axis == "east_west" && !ew || axis == "north_south" && ew || !is(o, "powered") {
			return false
		}
		return w.powered(q) || w.railSignal(q, o, forward, depth+1)
	}
	return same(q) || below && same(down.from(q))
}
