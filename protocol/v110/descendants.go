package v110

import p "github.com/ogudf/guilan/protocol"

// What the links of older releases share with this one.

// Short writes a text with color codes for a field of at most n characters.
func Short(t p.Text, n int) string { return short(t, n) }

// Affixes spreads a team prefix over the 16 characters of the prefix and of
// the suffix.
func Affixes(prefix, suffix p.Text) (string, string) { return affixes(prefix, suffix) }

// ColorNumber is the number of a color name before 1.13.
func ColorNumber(color string) (int8, bool) {
	n, ok := colorNumbers[color]
	return n, ok
}

// MinecartData is the Spawn Object data that tells a minecart apart before
// 1.14, 0 for other entities.
func MinecartData(entity string) int32 { return minecarts[entity] }

// Effect is the potion effect shown for one of the guilan's, false if the
// release has none.
func (c *Codec) Effect(id int8) (int8, bool) { return c.effect(id) }
