package server

import (
	"slices"
	"strings"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
)

func linked(s uint16, d direction) bool { return mcdata.Property(s, d.name) != "none" }

func sides(s uint16) (n int) {
	for _, d := range horizontal {
		if linked(s, d) {
			n++
		}
	}
	return n
}

// connectsWire reports that wire draws itself towards the block at p; d is nil
// for the blocks above and below a neighbour.
func (w *World) connectsWire(p protocol.BlockPos, d *direction) bool {
	s := w.Block(p)
	switch name := mcdata.BlockName(s); name {
	case "redstone_wire":
		return true
	case "repeater":
		return d != nil && faceOf(s).sameAxis(*d)
	case "observer":
		return d != nil && faceOf(s) == *d
	default:
		return d != nil && signalSource(name)
	}
}

func (w *World) connectingSide(p protocol.BlockPos, d direction, canUp bool) string {
	n := d.from(p)
	s := w.Block(n)
	if canUp {
		placeable := strings.HasSuffix(mcdata.BlockName(s), "_trapdoor") || w.holdsRigid(n)
		if placeable && w.connectsWire(up.from(n), nil) {
			if w.sturdy(n, d.opposite()) {
				return "up"
			}
			return "side"
		}
	}
	if !w.connectsWire(n, &d) && (conducts(s) || !w.connectsWire(down.from(n), nil)) {
		return "none"
	}
	return "side"
}

// wireState is the connections the wire at p should draw, given the ones it has
// (a dot stays a dot while nothing connects).
func (w *World) wireState(p protocol.BlockPos, s uint16) uint16 {
	wasDot := sides(s) == 0
	state := withInt(mcdata.StateWith("redstone_wire", "north", "none", "east", "none", "south", "none", "west", "none"),
		"power", prop(s, "power"))
	canUp := !conducts(w.Block(up.from(p)))
	for _, d := range horizontal {
		state = mcdata.With(state, d.name, w.connectingSide(p, d, canUp))
	}
	if wasDot && sides(state) == 0 {
		return state
	}
	n, s2, e, wst := linked(state, north), linked(state, south), linked(state, east), linked(state, west)
	if !wst && !n && !s2 {
		state = mcdata.With(state, "west", "side")
	}
	if !e && !n && !s2 {
		state = mcdata.With(state, "east", "side")
	}
	if !n && !e && !wst {
		state = mcdata.With(state, "north", "side")
	}
	if !s2 && !e && !wst {
		state = mcdata.With(state, "south", "side")
	}
	return state
}

func crossWire() uint16 {
	return mcdata.StateWith("redstone_wire", "north", "side", "east", "side", "south", "side", "west", "side")
}

func (w *World) wireShape(p protocol.BlockPos, s uint16, d direction) uint16 {
	switch d {
	case down:
		if !w.holdsRigid(down.from(p)) {
			return 0
		}
		return s
	case up:
		return w.wireState(p, s)
	}
	side := w.connectingSide(p, d, !conducts(w.Block(up.from(p))))
	if (side != "none") == linked(s, d) && sides(s) != 4 {
		return mcdata.With(s, d.name, side)
	}
	return w.wireState(p, mcdata.With(withInt(crossWire(), "power", prop(s, "power")), d.name, side))
}

// updateDiagonalWires has the wires one step up or down refit, which shape
// updates of the six sides do not reach.
func (w *World) updateDiagonalWires(p protocol.BlockPos, s uint16, flags int) {
	for _, d := range horizontal {
		n := d.from(p)
		if !linked(s, d) || mcdata.BlockName(w.Block(n)) == "redstone_wire" {
			continue
		}
		for _, q := range []protocol.BlockPos{down.from(n), up.from(n)} {
			if mcdata.BlockName(w.Block(q)) == "redstone_wire" {
				other := d.opposite().from(q)
				w.shapeUpdate(q, d.opposite(), other, w.Block(other), flags)
			}
		}
	}
}

func (w *World) wireTarget(p protocol.BlockPos) int {
	r := w.redstoneState()
	r.silent = true
	block := w.bestSignal(p)
	r.silent = false
	if block == maxPower {
		return block
	}
	wire := 0
	level := func(q protocol.BlockPos) {
		if s := w.Block(q); mcdata.BlockName(s) == "redstone_wire" {
			wire = max(wire, prop(s, "power"))
		}
	}
	for _, d := range horizontal {
		n := d.from(p)
		level(n)
		switch {
		case !conducts(w.Block(n)):
			level(down.from(n))
		case !conducts(w.Block(up.from(p))):
			level(up.from(n))
		}
	}
	return max(block, wire-1)
}

func (w *World) updateWire(p protocol.BlockPos, s uint16) {
	target := w.wireTarget(p)
	if prop(s, "power") == target {
		return
	}
	if w.Block(p) == s {
		if !w.change(p, withInt(s, "power", target), updateClients) {
			return
		}
	}
	around := []protocol.BlockPos{p}
	for _, d := range directions {
		around = append(around, d.from(p))
	}
	for _, q := range javaHashOrder(around) {
		w.updateNeighborsAt(q, "redstone_wire")
	}
}

// javaHashOrder is the order the game walks a hash set or map of positions in,
// which some circuits depend on.
func javaHashOrder(list []protocol.BlockPos) []protocol.BlockPos {
	size := 16
	for len(list) > size*3/4 {
		size *= 2
	}
	bucket := func(p protocol.BlockPos) int {
		h := uint32((p.Y+p.Z*31)*31 + p.X)
		return int(h^h>>16) & (size - 1)
	}
	out := slices.Clone(list)
	slices.SortStableFunc(out, func(a, b protocol.BlockPos) int { return bucket(a) - bucket(b) })
	return out
}

// checkCorner updates around a wire near a wire that came or went.
func (w *World) checkCorner(p protocol.BlockPos) {
	if mcdata.BlockName(w.Block(p)) != "redstone_wire" {
		return
	}
	w.updateNeighborsAt(p, "redstone_wire")
	for _, d := range directions {
		w.updateNeighborsAt(d.from(p), "redstone_wire")
	}
}

func (w *World) updateWireNeighbours(p protocol.BlockPos) {
	for _, d := range horizontal {
		w.checkCorner(d.from(p))
	}
	for _, d := range horizontal {
		if n := d.from(p); conducts(w.Block(n)) {
			w.checkCorner(up.from(n))
		} else {
			w.checkCorner(down.from(n))
		}
	}
}
