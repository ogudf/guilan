package guilan

import "github.com/ogudf/guilan/protocol/v110"

// LoadItemKey keeps in the file path, created if missing, the key that signs
// the items older clients see under another name (see Disguise in
// protocol/v110). Without it, a stack such a client took from the creative
// inventory before a restart stays the lookalike. It holds for the whole
// process: call it before Start.
func LoadItemKey(path string) error { return v110.LoadMarkKey(path) }
