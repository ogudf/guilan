package protocol

// EntityKind tells codecs which metadata index layout an entity uses.
type EntityKind int

const (
	KindOther EntityKind = iota
	KindPlayer
	KindLiving
	KindArmorStand
	KindItem   // dropped item
	KindThrown // snowball, egg, ender pearl, fireball: item shown
	KindArrow
	KindFishingHook
	KindTNT
	// KindTextDisplay is a 1.19.4+ text display showing CustomName, facing the
	// viewer. Older codecs must not receive it.
	KindTextDisplay
	KindBoat // boat, chest boat or raft
)

// Base entity flag bits.
const (
	FlagFire      = 0x01
	FlagSneaking  = 0x02
	FlagSprinting = 0x08
	FlagSwimming  = 0x10
	FlagInvisible = 0x20
	FlagGlowing   = 0x40
	FlagElytra    = 0x80
)

// Poses (1.17 numbering).
const (
	PoseStanding = 0
	PoseSleeping = 2
	PoseSwimming = 3
	PoseSneaking = 5
	PoseDying    = 7
)

// Armor stand flag bits.
const (
	StandSmall       = 0x01
	StandArms        = 0x04
	StandNoBaseplate = 0x08
	StandMarker      = 0x10
)

// Hand state bits of living entities.
const (
	HandActive  = 0x01
	HandOffhand = 0x02
	HandRiptide = 0x04
)

// Metadata is the full semantic state of an entity. Codecs send the fields
// relevant to the EntityKind.
type Metadata struct {
	Flags       byte
	Pose        int32
	CustomName  *Text
	NameVisible bool
	Silent      bool
	NoGravity   bool

	// living
	HandState   byte
	Health      float32
	EffectColor int32
	Arrows      int32

	// player
	Absorption float32
	SkinParts  byte
	LeftHanded bool

	StandFlags byte      // armor stand
	Item       ItemStack // item and thrown entities
	Critical   bool      // arrow
	Hooked     int32     // fishing hook: entity ID, 0 none
	Fuse       int32     // TNT ticks
	// Wood of a boat ("oak", "bamboo"...), for the clients that have one boat
	// type for all woods (before 1.21.2).
	Wood string
}
