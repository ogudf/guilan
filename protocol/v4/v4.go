// Package v4 implements the codec for Java Edition 1.7.2 - 1.7.10 (protocols 4
// and 5), the link of the chain below v47. Entity IDs are ints, positions are
// separate coordinates, item tags and chunks are compressed, players are listed
// by name, and there is no packet compression, title, action bar or spectator.
// Import for side effects.
//
// The records of Multi Block Change in testdata follow the client, which the
// schema of minecraft-data has backwards.
package v4

import (
	"strings"

	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
	"github.com/ogudf/guilan/protocol/v47"
)

// New returns the dialect of 1.7.
func New() *v110.Dialect {
	d := v47.New()
	sound := d.SoundName
	d.SoundName = func(name string) string { return laterSounds.Replace(sound(name)) }
	formats(d)
	states(d)
	login(d)
	encoding(d)
	decoding(d)
	return d
}

// laterSounds replaces what only 1.8 has among the names of v47: the guardians
// sound as zombies, the rabbit as a chicken.
var laterSounds = strings.NewReplacer(pairs(`
item.fireCharge.use fire.ignite
mob.guardian.elder.death mob.zombie.death
mob.guardian.elder.hit mob.zombie.hurt
mob.guardian.elder.idle mob.zombie.say
mob.guardian.land.death mob.zombie.death
mob.guardian.land.hit mob.zombie.hurt
mob.guardian.land.idle mob.zombie.say
mob.guardian.attack mob.zombie.say
mob.guardian.curse mob.zombie.say
mob.guardian.death mob.zombie.death
mob.guardian.flop mob.zombie.step
mob.guardian.hit mob.zombie.hurt
mob.guardian.idle mob.zombie.say
mob.rabbit.death mob.chicken.hurt
mob.rabbit.hop mob.chicken.step
mob.rabbit.hurt mob.chicken.hurt
mob.rabbit.idle mob.chicken.say
`)...)

func pairs(s string) []string { return strings.Fields(s) }

// IDs are the packet numbers of 1.7: those of 1.8 without what it added.
func IDs() map[p.State]v110.PacketIDs {
	ids := v47.IDs()
	play := ids[p.StatePlay]
	for name, n := range play.Clientbound {
		if n > play.Clientbound["kick_disconnect"] {
			delete(play.Clientbound, name)
		}
	}
	for name, n := range play.Serverbound {
		if n > play.Serverbound["custom_payload"] {
			delete(play.Serverbound, name)
		}
	}
	return ids
}

func init() {
	introduce()
	New().Register(
		v110.Release{Protocol: 4, Name: "1.7.2", IDs: IDs(), ByteDimension: true, NoChunkEntities: true},
		v110.Release{Protocol: 5, Name: "1.7.10", IDs: IDs(), ByteDimension: true, NoChunkEntities: true})
}
