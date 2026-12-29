package protocol

import (
	"errors"
)

// ReadNBT decodes a named root compound from a file (Anvil chunk, level.dat).
// Unlike Reader.NBT the caller chooses the element budget; depth and lengths
// are bounded the same way, so the input may be untrusted.
func ReadNBT(b []byte, budget int) (Compound, error) {
	r := &Reader{B: b}
	if r.Byte() != 10 {
		return nil, errors.New("nbt: a raiz não é um compound")
	}
	r.nbtString()
	c, _ := r.nbtPayload(10, 0, &budget).(Compound)
	if r.Err != nil || c == nil {
		return nil, errors.New("nbt: dados truncados, inválidos ou grandes demais")
	}
	return c, nil
}
