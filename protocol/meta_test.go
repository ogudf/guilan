package protocol

import "testing"

// Codecs write these as bit sets, so each must be its own bit.
func TestFlagBits(t *testing.T) {
	for name, set := range map[string][]int{
		"entity": {FlagFire, FlagSneaking, FlagSprinting, FlagSwimming, FlagInvisible, FlagGlowing, FlagElytra},
		"stand":  {StandSmall, StandArms, StandNoBaseplate, StandMarker},
		"hand":   {HandActive, HandOffhand, HandRiptide},
	} {
		seen := 0
		for _, f := range set {
			if f == 0 || f&(f-1) != 0 || seen&f != 0 {
				t.Errorf("%s: %#x is not a free bit", name, f)
			}
			seen |= f
		}
	}
}
