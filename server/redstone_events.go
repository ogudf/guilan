package server

import "github.com/ogudf/guilan/protocol"

// RedstoneEvent is a signal about to change a block (a lamp lighting, a door
// opening, wire gaining power, a plate going down). Cancel it to keep Old.
type RedstoneEvent struct {
	Cancel
	World    *World
	Pos      protocol.BlockPos
	Old, New uint16
}

// PistonEvent is a piston about to move. Blocks are the ones it takes along and
// Broken the ones it destroys. Cancel it to hold the piston.
type PistonEvent struct {
	Cancel
	World          *World
	Pos            protocol.BlockPos
	Facing         protocol.Face
	Extend, Sticky bool
	Blocks, Broken []protocol.BlockPos
}

// NoteEvent is a note block about to sound; Instrument and Note (0 to 24) may
// be changed.
type NoteEvent struct {
	Cancel
	World      *World
	Pos        protocol.BlockPos
	Instrument string
	Note       int
}

// RedstoneUseEvent is a player about to turn State into New by hand: a lever,
// button, repeater, comparator, daylight detector, note block, wire, bell,
// wooden door, trapdoor or fence gate.
type RedstoneUseEvent struct {
	Cancel
	Player     *Player
	Pos        protocol.BlockPos
	State, New uint16
}

// ComparatorEvent asks what a comparator reads from the block at Pos. Set
// Found and Signal (0 to 15) to answer.
type ComparatorEvent struct {
	Cancel
	World  *World
	Pos    protocol.BlockPos
	Signal int
	Found  bool
}

// DispenseEvent is a dispenser, dropper or crafter about to act; Block is its
// name and Facing the side it throws to. The containers package does the
// throwing; cancel it to do nothing or to do it yourself.
type DispenseEvent struct {
	Cancel
	World  *World
	Pos    protocol.BlockPos
	Block  string
	Facing protocol.Face
}

// TNTEvent is TNT about to light; Fuse, in ticks, may be changed. Cancel it to
// keep the block.
type TNTEvent struct {
	Cancel
	World *World
	Pos   protocol.BlockPos
	Fuse  int
}
