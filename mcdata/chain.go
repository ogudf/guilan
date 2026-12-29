package mcdata

import "strings"

// The registry is the guilan's own: content is identified by name, its numeric
// IDs belong to the guilan (they are no release's wire IDs and are stable,
// new content is appended) and every codec maps them to its wire IDs.
//
// Content fallback is a chain: each version declares only what it introduced
// and what stands for each of those in the version before. To show something to
// a client, start from the name and step down until the client's version has
// it. Versions are protocol numbers.

// Step is the content a version introduced: name to what the previous version
// shows instead, "" for nothing. A block replacement may force properties,
// "oak_trapdoor[open=true]"; the others are carried over from the block.
type Step struct {
	Blocks    map[string]string
	Items     map[string]string // block items not listed follow Blocks
	Entities  map[string]string
	Effects   map[string]string
	Enchants  map[string]string
	Particles map[string]string
	Sounds    map[string]string // guilan sound names
}

// Kind of content, a field of Step.
type Kind int

const (
	BlockContent Kind = iota
	ItemContent
	EntityContent
	EffectContent
	EnchantContent
	ParticleContent
	SoundContent
	kinds
)

type introduced struct {
	protocol int32
	as       string
}

var content [kinds]map[string]introduced

// Introduce declares what protocol added. Call from init, before any codec is
// used; a package may call it once or more.
func Introduce(protocol int32, s Step) {
	for k, m := range [kinds]map[string]string{s.Blocks, s.Items, s.Entities, s.Effects, s.Enchants, s.Particles, s.Sounds} {
		if content[k] == nil {
			content[k] = map[string]introduced{}
		}
		for name, as := range m {
			content[k][name] = introduced{protocol, as}
		}
	}
}

func lookup(kind Kind, name string) (introduced, bool) {
	e, ok := content[kind][name]
	if !ok && kind == ItemContent {
		e, ok = content[BlockContent][name]
	}
	return e, ok
}

// Show is what a client of protocol is shown for name; name itself if it has
// it or no version declared it, "" if nothing.
func Show(kind Kind, protocol int32, name string) string {
	for range 64 { // a cycle would be a bug in a Step
		e, ok := lookup(kind, name)
		if !ok || e.protocol <= protocol {
			return name
		}
		name, _, _ = strings.Cut(e.as, "[")
	}
	return ""
}

// Origin is the protocol that introduced name, 0 if no version declared it: it
// is then as old as the registry knows.
func Origin(kind Kind, name string) int32 {
	if e, ok := lookup(kind, name); ok {
		return e.protocol
	}
	var first int32
	if kind == BlockContent || kind == ItemContent {
		// The generated blocks know which releases have them.
		for protocol, r := range newer.Versions {
			if _, ok := r.Blocks[name]; ok && (first == 0 || protocol < first) {
				first = protocol
			}
		}
	}
	return first
}

// properties are carried over from a block to its replacement when it has them.
var properties = []string{"facing", "half", "shape", "type", "axis", "waterlogged", "open", "powered",
	"hinge", "face", "thickness", "vertical_direction", "lit", "age", "rotation", "part", "north", "south", "east", "west", "up"}

// ShowState is the block state a client of protocol is shown for state.
func ShowState(protocol int32, state uint16) uint16 {
	for range 64 {
		e, ok := lookup(BlockContent, BlockName(state))
		if !ok || e.protocol <= protocol {
			return state
		}
		name, forced, _ := strings.Cut(e.as, "[")
		out, ok := LookupState(name)
		if !ok {
			return 0
		}
		for _, k := range properties {
			if v := Property(state, k); v != "" {
				out = With(out, k, v)
			}
		}
		for _, kv := range strings.Split(strings.TrimSuffix(forced, "]"), ",") {
			if k, v, ok := strings.Cut(kv, "="); ok {
				out = With(out, k, v)
			}
		}
		state = out
	}
	return 0
}
