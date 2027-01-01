package protocol

// Packet is any semantic packet (a pointer to one of the structs here).
// Packets must not be mutated after being sent: they are encoded later on
// another goroutine.
type Packet any

// ---- login and configuration (clientbound) ----

type LoginDisconnect struct{ Reason Text }
type EncryptionRequest struct {
	ServerID    string
	PublicKey   []byte
	VerifyToken []byte
	// SkipAuth only encrypts, without the client talking to Mojang. 1.20.5+
	// (766); older clients always authenticate.
	SkipAuth bool
}
type SetCompression struct{ Threshold int32 }
type Property struct{ Name, Value, Signature string }
type LoginSuccess struct {
	UUID       UUID
	Name       string
	Properties []Property
}

// ConfigStart makes a 1.20.2+ codec emit registries, tags and feature flags.
type ConfigStart struct{}
type ConfigFinish struct{}

// ---- login and configuration (serverbound) ----

type LoginStart struct {
	Name string
	UUID UUID // claimed by 1.19+ clients (zero if absent), unverified
}
type EncryptionResponse struct{ SharedSecret, VerifyToken []byte }
type LoginAcknowledged struct{}
type ConfigFinishAck struct{}

// ---- play, serverbound ----

type TeleportConfirm struct{ ID int32 }

// ChatMessage is a chat line; lines starting with "/" are commands. Codecs
// for 1.19+ deliver commands as ChatMessage with the slash added back.
type ChatMessage struct{ Message string }
type ClientSettings struct {
	Locale       string
	ViewDistance int8
	ChatMode     int32
	ChatColors   bool
	SkinParts    byte
	MainHand     int32
}
type KeepAliveResponse struct{ ID int64 }

// Pong answers a Ping (transaction); used for latency compensation.
type Pong struct{ ID int32 }

// PlayerMove is any of the four movement packets.
type PlayerMove struct {
	Pos            Vec3
	Yaw, Pitch     float32
	OnGround       bool
	HasPos, HasRot bool
}

type UseAction int32

const (
	UseInteract UseAction = iota
	UseAttack
	UseInteractAt
)

type UseEntity struct {
	Target   int32
	Action   UseAction
	Point    Vec3 // UseInteractAt only, relative to the entity
	Hand     Hand
	Sneaking bool
}
type ArmSwing struct{ Hand Hand }

type DigStatus int32

const (
	DigStart DigStatus = iota
	DigCancel
	DigFinish
	DropStack
	DropItem
	ReleaseUse // stop eating / shoot bow
	SwapHands
	Stab // spear jab, 1.21.11+
)

type PlayerDig struct {
	Status DigStatus
	Pos    BlockPos
	Face   Face
}

// PlayerPlace is a right click on a block.
type PlayerPlace struct {
	Hand   Hand
	Pos    BlockPos
	Face   Face
	Cursor Vec3
	Inside bool
}

// UseItem is a right click with the held item.
type UseItem struct{ Hand Hand }

type ActionKind int32

const (
	StartSneaking ActionKind = iota
	StopSneaking
	LeaveBed
	StartSprinting
	StopSprinting
	StartHorseJump
	StopHorseJump
	OpenHorseInventory
	StartElytra
)

type EntityAction struct {
	Action ActionKind
	Data   int32
}

// HeldSlot is the client selecting hotbar slot 0-8.
type HeldSlot struct{ Slot int16 }

type SlotChange struct {
	Slot int16
	Item ItemStack
}

// ClickWindow is an inventory click. Mode: 0 click, 1 shift, 2 number key,
// 3 middle, 4 drop, 5 drag, 6 double click. StateID is 0 on 1.17.0.
type ClickWindow struct {
	WindowID byte
	StateID  int32
	Slot     int16
	Button   int8
	Mode     int32
	Changed  []SlotChange
	Cursor   ItemStack
}

// ClosedWindow is the client closing a window.
type ClosedWindow struct{ WindowID byte }
type CreativeSlot struct {
	Slot int16
	Item ItemStack
}
type ClientAbilities struct{ Flying bool }

// ClientCommand: 0 respawn, 1 request statistics.
type ClientCommand struct{ Action int32 }
type TabCompleteRequest struct {
	Transaction int32
	Text        string
}

// SelectTrade is the client choosing an offer of a TradeList (1.13+). Older
// clients send a PluginMessage on "MC|TrSel".
type SelectTrade struct{ Index int32 }

// PluginMessage goes both ways.
type PluginMessage struct {
	Channel string
	Data    []byte
}
type SpectateTeleport struct{ Target UUID }

// ---- play, clientbound ----

// Disconnect kicks a player in play (or config) state.
type Disconnect struct{ Reason Text }

// ResourcePack asks the client to download and use a resource pack. Every
// version; Required and Prompt are 1.17+. See server.Player.RequirePack.
type ResourcePack struct {
	ID       UUID // identifies the pack for removal, 1.20.3+
	URL      string
	Hash     string // SHA-1 of the file, 40 hex digits
	Required bool   // declining disconnects the client
	Prompt   *Text  // shown on the confirmation screen
}

// ResourcePackRemove drops a pack sent before. 1.20.3+; older clients keep it
// until another one replaces it.
type ResourcePackRemove struct{ ID UUID }

// The client's answers about a resource pack. Values above PackAccepted are
// other failures or progress (1.20.3+).
const (
	PackLoaded int32 = iota
	PackDeclined
	PackFailed
	PackAccepted
	PackDownloaded
	PackBadURL
	PackReloadFailed
	PackDiscarded
)

// ResourcePackStatus is serverbound, the answer about a pack.
type ResourcePackStatus struct {
	ID     UUID // zero before 1.20.3
	Status int32
}

// Transfer tells a 1.20.5+ client to reconnect to Host:Port.
type Transfer struct {
	Host string
	Port int32
}

type JoinGame struct {
	EntityID     int32
	GameMode     GameMode
	Worlds       []string
	World        string
	MaxPlayers   int32
	ViewDistance int32
	Flat         bool
	// OnlineMode makes 26.2+ clients draw the heads of the player list; older
	// ones draw them whenever the connection is encrypted.
	OnlineMode bool
}

// Respawn moves the client to another world (client drops its chunks,
// entities and inventory). World must differ from the current one.
type Respawn struct {
	World              string
	GameMode, Previous GameMode
	Flat, KeepMeta     bool
}

// UpdateTags makes the codec send its version's block/item/fluid/entity tags.
type UpdateTags struct{}

// ChunkSection is 16x16x16 block states (guilan IDs), index y<<8|z<<4|x.
type ChunkSection struct {
	Blocks [4096]uint16
	NonAir int
	Shared bool // referenced by a snapshot or clone: copy before writing
}

// ChunkData is a full chunk column, y 0..255. Sections may be nil (air).
// Without Light the column is sent with full sky light.
type ChunkData struct {
	X, Z     int32
	Sections [16]*ChunkSection
	Light    *ChunkLight
}
type UnloadChunk struct{ X, Z int32 }
type UpdateViewPosition struct{ X, Z int32 }
type UpdateViewDistance struct{ Distance int32 }
type BlockChange struct {
	Pos   BlockPos
	State uint16
}

// MultiBlockChange holds changes within one 16x16x16 section.
type MultiBlockChange struct{ Changes []BlockChange }
type BlockBreakAnimation struct {
	EntityID int32
	Pos      BlockPos
	Stage    int8 // 0-9, other values remove
}
type DigAck struct {
	Pos     BlockPos
	State   uint16
	Status  DigStatus
	Success bool
}

// BlockAction animates chests, note blocks etc. Block is an guilan block ID.
type BlockAction struct {
	Pos   BlockPos
	A, B  byte
	Block int32
}
type KeepAlive struct{ ID int64 }

// Ping is a transaction; the client answers Pong in order with other packets.
type Ping struct{ ID int32 }

// Chat shows a message. Position: 0 chat, 1 system.
type Chat struct {
	Message  Text
	Position int8
	Sender   UUID
}

// PlayerChat is an unsigned chat message from a player, shown as "<Name>
// Message" and marked by the client as not verified. Only for 1.19+ (759), and
// the receiver must have Sender in its player list.
type PlayerChat struct {
	Sender  UUID
	Name    Text
	Message string // at most 256 characters
}
type ActionBar struct{ Message Text }

// PlayerPosition teleports the receiving client; it must TeleportConfirm.
type PlayerPosition struct {
	Loc        Location
	TeleportID int32
}

// SpawnPlayer shows a player; the UUID must have been added with PlayerInfo.
type SpawnPlayer struct {
	EntityID int32
	UUID     UUID
	Loc      Location
}

// SpawnEntity spawns a non-living object. Type is an guilan entity type ID. Data
// is type specific (projectile owner, falling block state, fishing owner).
type SpawnEntity struct {
	EntityID int32
	UUID     UUID
	Type     int32
	Loc      Location
	Data     int32
	Velocity Vec3
}

// SpawnLiving spawns mobs (and armor stands).
type SpawnLiving struct {
	EntityID int32
	UUID     UUID
	Type     int32
	Loc      Location
	HeadYaw  float32
	Velocity Vec3
}
type DestroyEntities struct{ IDs []int32 }

// EntityMove is a relative move; each delta must be within +-7.99 blocks.
type EntityMove struct {
	EntityID       int32
	From, To       Vec3
	Yaw, Pitch     float32
	HasPos, HasRot bool
	OnGround       bool
}
type EntityTeleport struct {
	EntityID int32
	Loc      Location
	OnGround bool
}
type EntityHeadLook struct {
	EntityID int32
	Yaw      float32
}
type EntityVelocity struct {
	EntityID int32
	Velocity Vec3 // blocks per tick
}
type EntityMetadata struct {
	EntityID int32
	Kind     EntityKind
	Meta     Metadata
}
type EquipmentItem struct {
	Slot int
	Item ItemStack
}
type EntityEquipment struct {
	EntityID int32
	Items    []EquipmentItem
}

// Common EntityStatus codes.
const (
	StatusDeath       = 3
	StatusUseFinished = 9
	StatusShieldBlock = 29
	StatusShieldBreak = 30
	StatusTotem       = 35
)

type EntityStatus struct {
	EntityID int32
	Status   int8
}

// EntityHurt plays the damage tilt/flash. SourceID is 0 if unknown.
type EntityHurt struct{ EntityID, SourceID int32 }

// Animation: 0 swing main, 2 leave bed, 3 swing off, 4 crit, 5 magic crit.
type Animation struct {
	EntityID int32
	Kind     byte
}

// EntityEffect adds a potion effect (guilan effect ID). Flags: 1 ambient,
// 2 particles, 4 icon.
type EntityEffect struct {
	EntityID  int32
	Effect    int8
	Amplifier int8
	Ticks     int32
	Flags     int8
}
type RemoveEntityEffect struct {
	EntityID int32
	Effect   int8
}
type CollectItem struct{ Collected, Collector, Count int32 }
type SetPassengers struct {
	EntityID   int32
	Passengers []int32
}
type AttributeModifier struct {
	UUID      UUID
	Amount    float64
	Operation int8
}

// Attribute keys are "generic.movement_speed", "generic.attack_speed", ...
type Attribute struct {
	Key       string
	Value     float64
	Modifiers []AttributeModifier
}
type EntityAttributes struct {
	EntityID   int32
	Attributes []Attribute
}

// Abilities of the receiving player.
type Abilities struct {
	Invulnerable, Flying, AllowFlying, InstantBreak bool
	FlySpeed, WalkSpeed                             float32 // 0.05 / 0.1
}

// GameState reasons.
const (
	GameStartRain      = 1
	GameStopRain       = 2
	GameChangeMode     = 3
	GameArrowHit       = 6
	GameRainLevel      = 7 // 0 to 1
	GameThunderLevel   = 8 // 0 to 1
	GameImmediateSpawn = 11
)

type GameState struct {
	Reason byte
	Value  float32
}
type UpdateHealth struct {
	Health     float32
	Food       int32
	Saturation float32
}
type SetExperience struct {
	Bar          float32
	Level, Total int32
}

// HeldItemChange forces the selected hotbar slot.
type HeldItemChange struct{ Slot int8 }

// SetCooldown greys out an item type (guilan item ID).
type SetCooldown struct{ Item, Ticks int32 }

// Window types (1.17 menu IDs). Generic9x1..9x6 are 0..5.
const (
	WindowGeneric9x1 = iota
	WindowGeneric9x2
	WindowGeneric9x3
	WindowGeneric9x4
	WindowGeneric9x5
	WindowGeneric9x6
	WindowGeneric3x3
	WindowAnvil
)

// Other window types, with their 1.17 IDs.
const (
	WindowBlastFurnace = 9
	WindowFurnace      = 13
	WindowMerchant     = 18 // see TradeList
	WindowHopper       = 15
	WindowSmoker       = 21
)

// WindowProperty sets a value of an open window, such as furnace progress.
type WindowProperty struct {
	WindowID        byte
	Property, Value int16
}

type OpenWindow struct {
	WindowID byte
	Type     int32
	Title    Text
}

// TradeList fills the merchant window with its offers. Send it after
// OpenWindow and again when something changes.
type TradeList struct {
	WindowID byte
	Trades   []TradeOffer // at most 255
	// Level of the villager, 1 to 5, and its experience (1.14+).
	Level, XP int32
	// ShowProgress draws the level and the experience bar (1.14+).
	ShowProgress bool
	// CanRestock tells that used up offers come back (1.14.3+).
	CanRestock bool
}

// TradeOffer is one line of a TradeList. Buy2 may be empty.
type TradeOffer struct {
	Buy, Buy2, Sell ItemStack
	Disabled        bool // sold out
	Uses, MaxUses   int32
	XP              int32 // villager experience it gives (1.14+)
}

// CloseWindow forces the client to close a window.
type CloseWindow struct{ WindowID byte }
type WindowItems struct {
	WindowID byte
	StateID  int32
	Items    []ItemStack
	Cursor   ItemStack // 1.17.1+
}

// SetSlot with WindowID -1 and Slot -1 sets the cursor.
type SetSlot struct {
	WindowID int8
	StateID  int32
	Slot     int16
	Item     ItemStack
}

type PlayerInfoAction int32

const (
	InfoAdd PlayerInfoAction = iota
	InfoGameMode
	InfoLatency
	InfoDisplayName
	InfoRemove
)

type PlayerInfoEntry struct {
	UUID        UUID
	Name        string
	Properties  []Property
	GameMode    GameMode
	Ping        int32
	DisplayName *Text
}
type PlayerInfo struct {
	Action  PlayerInfoAction
	Entries []PlayerInfoEntry
}
type TabHeader struct{ Header, Footer Text }

type WaypointAction int32

const (
	WaypointTrack WaypointAction = iota
	WaypointUntrack
	WaypointUpdate
)

// Waypoint is a dot on the locator bar (1.21.6+; older versions cannot encode
// it). It points at Pos, or with Far only towards Azimuth (a yaw in radians),
// which does not reveal the distance. The client picks a color from the UUID.
type Waypoint struct {
	Action  WaypointAction
	UUID    UUID
	Pos     BlockPos // ignored if Far or untracking
	Far     bool
	Azimuth float32
}

type BossBarAction int32

const (
	BossAdd BossBarAction = iota
	BossRemove
	BossHealth
	BossTitle
	BossStyle
	BossFlags
)

// BossBar colors: 0 pink 1 blue 2 red 3 green 4 yellow 5 purple 6 white.
// Division: 0 none, 1-4 = 6,10,12,20 notches.
type BossBar struct {
	UUID     UUID
	Action   BossBarAction
	Title    Text
	Health   float32
	Color    int32
	Division int32
	Flags    byte
}
type Title struct{ Text Text }
type Subtitle struct{ Text Text }

// TitleTimes are in ticks.
type TitleTimes struct{ FadeIn, Stay, FadeOut int32 }
type ClearTitles struct{ Reset bool }

// ScoreboardObjective mode: 0 create, 1 remove, 2 update.
type ScoreboardObjective struct {
	Name   string
	Mode   int8
	Title  Text
	Hearts bool
	// HideNumbers drops the score numbers, from 1.20.3 on; older clients
	// always show them. Send it on updates too.
	HideNumbers bool
}

// DisplayObjective position: 0 list, 1 sidebar, 2 below name.
type DisplayObjective struct {
	Position int8
	Name     string
}

// UpdateScore sets (or removes) an entry; Entry is at most 40 characters.
type UpdateScore struct {
	Entry, Objective string
	Value            int32
	Remove           bool
}

// Teams mode: 0 create, 1 remove, 2 update info, 3 add members, 4 remove.
type Teams struct {
	Name           string // max 16
	Mode           int8
	DisplayName    Text
	FriendlyFire   bool
	SeeInvisible   bool
	NameTag        string // always, never, hideForOtherTeams, hideForOwnTeam
	Collision      string // always, never, pushOtherTeams, pushOwnTeam
	Color          string // color name, "" = none
	Prefix, Suffix Text
	Members        []string // player names or entity UUID strings
}

type Explosion struct {
	Pos          Vec3
	Radius       float32
	Blocks       [][3]int8
	PlayerMotion Vec3
}

// Particles spawns particles by name ("flame", "dust", "block", "item", ...).
type Particles struct {
	Name    string
	Long    bool
	Pos     Vec3
	Offset  Vec3
	Speed   float32
	Count   int32
	Color   [3]float32 // dust, dust_color_transition (from)
	ToColor [3]float32
	Scale   float32
	Block   uint16 // block, falling_dust
	Item    ItemStack
}

// Sound categories.
const (
	SoundMaster = iota
	SoundMusic
	SoundRecords
	SoundWeather
	SoundBlocks
	SoundHostile
	SoundNeutral
	SoundPlayers
	SoundAmbient
	SoundVoice
)

// Sound plays a named sound ("entity.arrow.hit_player") at a position, or on
// an entity when EntityID != 0.
type Sound struct {
	Name     string
	Category int32
	Pos      Vec3
	EntityID int32
	Volume   float32
	Pitch    float32
}

// StopSound stops sounds; Name "" means all.
type StopSound struct{ Name string }
type WorldEvent struct {
	Event  int32
	Pos    BlockPos
	Data   int32
	Global bool
}

// DeclareCommands lists command names (each takes one optional greedy
// argument with server side completion).
type DeclareCommands struct{ Commands []string }
type TabCompleteResponse struct {
	Transaction   int32
	Start, Length int32
	Matches       []string
}
type SpawnPosition struct {
	Pos   BlockPos
	Angle float32
}

// TimeUpdate with negative Time freezes the sun.
type TimeUpdate struct{ Age, Time int64 }

type Difficulty struct {
	Level  byte
	Locked bool
}

// Camera makes a spectator view through an entity.
type Camera struct{ EntityID int32 }

// DeathMessage shows the death screen text.
type DeathMessage struct {
	PlayerID, KillerID int32
	Message            Text
}
