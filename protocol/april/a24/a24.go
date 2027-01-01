// Package a24 implements the codec of 24w14potato, the April Fools snapshot of
// 2024 (handshake 1073742007), over the dialect of 1.20.6. The snapshot is a
// 1.20.5 development build with components, configuration, transfer and
// cookies, so it counts as 766. Nothing it added is supported. Tables are built
// by tools/genapril/a24. Import for side effects.
package a24

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/gob"
	"strings"
	"sync"

	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
	"github.com/ogudf/guilan/protocol/v763"
	"github.com/ogudf/guilan/protocol/v763/table"
)

const (
	base   = 766
	number = 1073742007
	name   = "24w14potato"
)

//go:embed data.gob.gz
var raw []byte

// The tables are already complete: no mcdata.ExtendStates.
var load = sync.OnceValue(func() *table.Table {
	var t table.Table
	z, err := gzip.NewReader(bytes.NewReader(raw))
	if err == nil {
		err = gob.NewDecoder(z).Decode(&t)
	}
	if err != nil {
		panic(err)
	}
	return &t
})

// New returns the dialect of 24w14potato.
func New() *v110.Dialect {
	d := v763.With(load(), base, v763.TextNBT)
	login(d)
	spawn(d)
	bossBar(d)
	// Living entities have the potato count after the stingers (13).
	d.Meta.Insert(14)
	rename := d.SoundName
	d.SoundName = func(name string) string { return soundName(rename(name)) }
	return d
}

// login drops the strict error handling byte, which 1.20.5 added to Login
// Success after this snapshot.
func login(d *v110.Dialect) {
	success := v110.EncoderOf[p.LoginSuccess](d, p.StateLogin)
	v110.On(d, p.StateLogin, func(c *v110.Codec, v *p.LoginSuccess) ([][]byte, error) {
		out, err := success(c, v)
		if err == nil {
			out[0] = out[0][:len(out[0])-1]
		}
		return out, err
	})
}

// spawn adds the grid the client waits for, none, which ends the world
// description of Login and Respawn. One byte follows it in both.
func spawn(d *v110.Dialect) {
	join := v110.EncoderOf[p.JoinGame](d, p.StatePlay)
	v110.On(d, p.StatePlay, func(c *v110.Codec, v *p.JoinGame) ([][]byte, error) {
		out, err := join(c, v)
		noGrid(out, err)
		return out, err
	})
	respawn := v110.EncoderOf[p.Respawn](d, p.StatePlay)
	v110.On(d, p.StatePlay, func(c *v110.Codec, v *p.Respawn) ([][]byte, error) {
		out, err := respawn(c, v)
		noGrid(out, err)
		return out, err
	})
}

func noGrid(out [][]byte, err error) {
	if err == nil {
		b := out[0]
		last := b[len(b)-1]
		out[0] = append(b[:len(b)-1], 0, last)
	}
}

// bossBar adds the center and radius of a new bar, for the snapshot's boss
// music: none.
func bossBar(d *v110.Dialect) {
	bar := v110.EncoderOf[p.BossBar](d, p.StatePlay)
	v110.On(d, p.StatePlay, func(c *v110.Codec, v *p.BossBar) ([][]byte, error) {
		out, err := bar(c, v)
		if err == nil && v.Action == p.BossAdd {
			out[0] = append(out[0], make([]byte, 3*8+1)...)
		}
		return out, err
	})
}

// soundName replaces the sounds of 1.20.6 the snapshot lacks.
func soundName(s string) string {
	short := strings.TrimPrefix(s, "minecraft:")
	as := ""
	switch {
	case strings.HasPrefix(short, "block.cobweb."):
		as = "block.wool." + strings.TrimPrefix(short, "block.cobweb.")
	case short == "block.trial_spawner.about_to_spawn_item", short == "block.trial_spawner.spawn_item",
		short == "block.trial_spawner.spawn_item_begin", short == "block.trial_spawner.charge_activate",
		short == "block.trial_spawner.ambient_charged":
		as = "block.trial_spawner.ambient"
	case short == "event.mob_effect.bad_omen", short == "event.mob_effect.raid_omen",
		short == "event.mob_effect.trial_omen":
		as = "event.raid.horn"
	case short == "item.ominous_bottle.dispose":
		as = "block.glass.break"
	default:
		return s
	}
	return s[:len(s)-len(short)] + as
}

func init() {
	t := load()
	New().Register(v110.Release{Protocol: base, Name: name, Snapshot: number, IDs: map[p.State]v110.PacketIDs{
		p.StateLogin:  v110.PacketIDs(t.Login),
		p.StateConfig: v110.PacketIDs(t.Config),
		p.StatePlay:   v110.PacketIDs(t.Play),
	}})
}
