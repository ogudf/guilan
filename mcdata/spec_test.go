package mcdata

import "testing"

func TestSpecRoundTrip(t *testing.T) {
	for s := range States() {
		got, err := ParseSpec(Spec(uint16(s)))
		if err != nil || Spec(got) != Spec(uint16(s)) {
			t.Fatal(s, Spec(uint16(s)), got, err)
		}
	}
}

func TestParseSpec(t *testing.T) {
	got, err := ParseSpec("minecraft:oak_stairs[facing=east]")
	if err != nil || got != With(State("oak_stairs"), "facing", "east") {
		t.Fatal("omitted properties keep the default", Spec(got), err)
	}
	for _, bad := range []string{
		"nope", "oak_stairs[facing=east", "oak_stairs[nope=1]", "oak_stairs[facing=up]",
		"oak_stairs[facing=east,facing=west]", "stone[facing=east]",
	} {
		if _, err := ParseSpec(bad); err == nil {
			t.Error("accepted", bad)
		}
	}
}
