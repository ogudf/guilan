// Package table is the data of one release of guilan/protocol/v763, shared
// with its generator, tools/gen120.
package table

// IDs are the packet numbers of one state by minecraft-data name.
type IDs struct{ Clientbound, Serverbound map[string]int32 }

// Table is one release. The maps of content go from the guilan's numbers or
// names to the wire ones.
type Table struct {
	States                   []uint16        // by 1.17 state
	Blocks                   map[int32]int32 // by guilan block ID
	Items, Entities, Effects map[int32]int32
	Particles, BlockEntities map[string]int32
	Enchants                 map[string]int32
	Menus                    []int32 // by guilan (1.17) menu

	// 1.20.5: item components and what they refer to.
	Components, Attributes      map[string]int32
	Potions, Instruments        []string // in registry order
	TrimMaterials, TrimPatterns []string
	BannerPatterns              []string

	Login, Config, Play IDs // Config from 1.20.2

	Codec      []byte   // registry codec of Login (1.20.1)
	Registries [][]byte // bodies of Registry Data (1.20.2+)
	Tags       []byte   // body of the Tags packet

	// DirectBits is the width of a block state in a section without palette,
	// 0 for the 15 of the releases before 26.3.
	DirectBits int

	// Registry IDs: biome plains, damage type generic, chat type chat and
	// dimension type overworld.
	Plains, Generic, ChatType, Overworld int32
}
