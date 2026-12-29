// Package data has a constant for every name of the content registry (mcdata):
// blocks, items, entities, effects, enchantments, particles, sounds and block
// state properties. A mistyped name then fails to compile instead of panicking:
//
//	stairs := mcdata.StateWith(data.BlockOakStairs, data.PropFacing, data.ValueEast)
//	apple := protocol.Stack(mcdata.ItemID(data.ItemApple), 3)
//
// The constants are untyped strings, so they go anywhere a name does. Each
// group also has a sorted list (Blocks, Items...). Do not modify the lists.
package data

//go:generate go run ./gen
