package protocol

import "testing"

// These numbers are written to the wire as they are; reordering a const block
// would break every client.
func TestWireValues(t *testing.T) {
	for name, v := range map[string][2]int{
		"UseInteractAt":    {int(UseInteractAt), 2},
		"Stab":             {int(Stab), 7},
		"StartElytra":      {int(StartElytra), 8},
		"PackDiscarded":    {int(PackDiscarded), 7},
		"InfoRemove":       {int(InfoRemove), 4},
		"WaypointUpdate":   {int(WaypointUpdate), 2},
		"BossFlags":        {int(BossFlags), 5},
		"WindowGeneric9x6": {WindowGeneric9x6, 5},
		"WindowAnvil":      {WindowAnvil, 7},
		"SoundAmbient":     {SoundAmbient, 8},
	} {
		if v[0] != v[1] {
			t.Errorf("%s = %d, want %d", name, v[0], v[1])
		}
	}
}
