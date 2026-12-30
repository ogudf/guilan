package items

import "testing"

func TestTitle(t *testing.T) {
	if got := Title("apple"); got != "Maçã" {
		t.Error(got)
	}
	if got := Title("not_an_item"); got != "Not an item" {
		t.Error(got)
	}
	if Title("") != "" {
		t.Error("empty name")
	}
}
