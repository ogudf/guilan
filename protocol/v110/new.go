package v110

import (
	"reflect"
	"strings"

	p "github.com/ogudf/guilan/protocol"
)

// New returns the dialect of 1.9.
func New() *Dialect {
	d := &Dialect{
		encoders: map[p.State]map[reflect.Type]Encoder{}, decoders: map[p.State]map[string]Decoder{},
		Text: jsonText, WritePosition: writePosition, ReadPosition: readPosition,
		WriteSlot: writeSlot, ReadSlot: readSlot, ItemTag: itemTag, ReadCursor: readCursor,
		WritePitch:   func(w *p.Writer, pitch float32) { w.Byte(byte(max(0, min(pitch*63, 255)))) },
		WriteMobType: func(w *p.Writer, id int32) { w.Byte(byte(id)) },
		BlockData:    func(s int32) int32 { return s>>4 | (s&15)<<12 },
		SoundName:    func(name string) string { return soundNames.Replace(oldNames.Replace(name)) },
		State:        legacyState, Item: legacyItem,
		Section: section, SectionLight: sectionLight, Biomes: biomes,
		BlockEntity: blockEntity, BlockEntityIDs: map[string]string{"banner": "Banner", "skull": "Skull"},
		Tables: &data.Tables,
		Meta: MetaLayout{Flags: 0, Name: 2, NameVisible: 3, Silent: 4, NoGravity: -1,
			HandState: 5, Health: 6, EffectColor: 7, Arrows: 9, Mob: 10,
			Absorption: 10, SkinParts: 12, MainHand: 13, StandFlags: 10,
			Item: 5, Critical: 5, Hooked: 5, Fuse: 5},
		MetaTypes: MetaTypes{Byte: MetaByte, VarInt: MetaVarInt, Float: MetaFloat, Name: MetaString, Slot: MetaSlot, Bool: MetaBool},
		WriteMetaName: func(_ *Codec, w *p.Writer, name *p.Text) {
			s := ""
			if name != nil {
				s = name.Legacy()
			}
			w.String(s)
		},
		Variants: map[string]Variant{
			"wither_skeleton": {As: "skeleton", Offset: 1, Type: MetaVarInt, Value: 1},
			"zombie_villager": {As: "zombie", Offset: 2, Type: MetaVarInt, Value: 1},
			"elder_guardian":  {As: "guardian", Offset: 1, Type: MetaByte, Value: 4},
			"donkey":          {As: "horse", Offset: 3, Type: MetaVarInt, Value: 1},
			"mule":            {As: "horse", Offset: 3, Type: MetaVarInt, Value: 2},
			"zombie_horse":    {As: "horse", Offset: 3, Type: MetaVarInt, Value: 3},
			"skeleton_horse":  {As: "horse", Offset: 3, Type: MetaVarInt, Value: 4},
		},
		Objects: objects(), Particles: particleIDs(), Enchants: enchants(),
		Titles: TitleActions{Times: 2, Hide: 3, Reset: 4}, LastEffect: 27,
	}
	login(d)
	play(d)
	decoding(d)
	return d
}

func register() {
	releases := []Release{
		{Protocol: 107, Name: "1.9", ByteDimension: true, NoChunkEntities: true},
		{Protocol: 108, Name: "1.9.1", NoChunkEntities: true},
		{Protocol: 109, Name: "1.9.2", NoChunkEntities: true},
		{Protocol: 110, Name: "1.9.4"},
	}
	for i, tables := range []string{"1.9", "1.9.2", "1.9.2", "1.9.4"} {
		releases[i].IDs = IDs(tables)
	}
	New().Register(releases...)
}

// LoginIDs are the login packets up to 1.12.
var LoginIDs = PacketIDs{
	Clientbound: map[string]int32{"disconnect": 0, "encryption_begin": 1, "success": 2, "compress": 3},
	Serverbound: map[string]int32{"login_start": 0, "encryption_begin": 1},
}

// oldNames are the names of 1.9 - 1.12 that are not a whole group renamed.
var oldNames = strings.NewReplacer(
	"block.ender_chest.", "block.enderchest.", "block.lily_pad.", "block.waterlily.", "block.slime_block.", "block.slime.",
	"block.metal_pressure_plate.", "block.metal_pressureplate.", "block.stone_pressure_plate.", "block.stone_pressureplate.",
	"block.wooden_pressure_plate.", "block.wood_pressureplate.", "block.wooden_button.", "block.wood_button.",
	"entity.armor_stand.", "entity.armorstand.", "entity.item_frame.", "entity.itemframe.", "entity.leash_knot.", "entity.leashknot.",
	"entity.lingering_potion.", "entity.lingeringpotion.", "entity.zombie_pigman.", "entity.zombie_pig.", "music_disc.", "record.",
	"entity.magma_cube.death_small", "entity.small_magmacube.death", "entity.magma_cube.hurt_small", "entity.small_magmacube.hurt",
	"entity.magma_cube.squish_small", "entity.small_magmacube.squish", "entity.slime.death_small", "entity.small_slime.death",
	"entity.slime.hurt_small", "entity.small_slime.hurt", "entity.slime.jump_small", "entity.small_slime.jump",
	"entity.slime.squish_small", "entity.small_slime.squish", "entity.polar_bear.ambient_baby", "entity.polar_bear.baby_ambient",
	"entity.villager.trade", "entity.villager.trading", "entity.zombie.attack_wooden_door", "entity.zombie.attack_door_wood",
	"entity.zombie.break_wooden_door", "entity.zombie.break_door_wood",
)

// soundNames renames the sounds that changed in 1.13.
var soundNames = strings.NewReplacer(
	"block.note_block.", "block.note.", "block.wool.", "block.cloth.",
	"entity.firework_rocket.", "entity.firework.", "entity.lightning_bolt.", "entity.lightning.",
	"entity.ender_dragon.", "entity.enderdragon.", "entity.dragon_fireball.", "entity.enderdragon_fireball.",
	"entity.ender_pearl.", "entity.enderpearl.", "entity.enderman.", "entity.endermen.",
	"entity.iron_golem.", "entity.irongolem.", "entity.snow_golem.", "entity.snowman.",
	"entity.magma_cube.", "entity.magmacube.", "entity.eye_of_ender.", "entity.endereye.",
	"entity.ender_eye.", "entity.endereye.", "entity.fishing_bobber.", "entity.bobber.",
)
