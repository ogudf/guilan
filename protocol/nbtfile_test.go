package protocol

import "testing"

func TestReadNBT(t *testing.T) {
	w := &Writer{}
	w.NBT(Compound{"a": int32(7), "l": []any{int8(1), int8(2)}})
	c, err := ReadNBT(w.B, 100)
	if err != nil || c["a"] != int32(7) {
		t.Fatal(c, err)
	}
	for name, in := range map[string][]byte{
		"empty":     nil,
		"not root":  {9, 0, 0},
		"truncated": w.B[:len(w.B)-3],
	} {
		if _, err := ReadNBT(in, 100); err == nil {
			t.Error(name, "accepted")
		}
	}
	if _, err := ReadNBT(w.B, 1); err == nil {
		t.Error("budget ignored")
	}
}
