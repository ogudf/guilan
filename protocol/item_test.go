package protocol

import "testing"

func TestItemStackEmpty(t *testing.T) {
	for s, want := range map[*ItemStack]bool{
		{}:                 true,
		{ID: 1}:            true,
		{Count: 1}:         true,
		{ID: 1, Count: -1}: true,
		{ID: 1, Count: 1}:  false,
		new(Stack(5, 64)):  false,
	} {
		if s.Empty() != want {
			t.Errorf("%+v: Empty() = %v", *s, !want)
		}
	}
}
