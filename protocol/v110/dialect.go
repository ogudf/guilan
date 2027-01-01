// Package v110 implements the codec for Java Edition 1.9 - 1.9.4 (protocols
// 107 to 110) and is the root of the chain of codecs: every later release is a
// package built on the previous one. Import for side effects.
//
// # Extending
//
// A version is a Dialect: a plain value holding the handlers of its packets and
// the formats and tables they use. New returns a fresh one, so a descendant
// changes only what differs and never affects its parent:
//
//	func New() *v110.Dialect {
//		d := v110.New() // the previous link of the chain
//		d.ReadCursor = readFloatCursor // a format
//		v110.On(d, p.StatePlay, func(c *v110.Codec, v *p.CollectItem) ([][]byte, error) { ... })
//		d.Read(p.StatePlay, "block_place", decodePlace) // a serverbound packet
//		d.Meta.Insert(5); d.Meta.NoGravity = 5          // a new metadata index
//		return d
//	}
//
//	func init() {
//		mcdata.Introduce(210, mcdata.Step{...}) // what this version added
//		New().Register(v110.Release{Protocol: 210, Name: "1.10", IDs: v110.IDs("1.9.4")})
//	}
//
// Handlers are looked up by state and Go packet type (On, EncoderOf, Drop) or
// by state and wire name (Read, Decoder); login and configuration work like
// play. Packet numbers come from Release.IDs by minecraft-data name. Handlers
// write through Codec.Packet and the formats of the Dialect, so overriding a
// format (slot, position, text, chunk section, ...) reaches every packet using
// it. Per connection state of a descendant lives in Codec.Local.
//
// Content is separate from formats: see mcdata.Step. The tables, built by
// tools/gen112, are those of the last release before the flattening; 1.13
// replaces Dialect.State and Dialect.Item with its own.
package v110

import (
	"fmt"
	"maps"
	"reflect"
	"sync"

	p "github.com/ogudf/guilan/protocol"
)

// Encoder writes one semantic packet as zero or more raw packets.
type Encoder func(c *Codec, pk p.Packet) ([][]byte, error)

// Decoder reads the body of a serverbound packet; nil means ignored. Errors
// are reported through r.Err.
type Decoder func(c *Codec, r *p.Reader) p.Packet

// PacketIDs are the packet numbers of one state by minecraft-data name.
type PacketIDs struct{ Clientbound, Serverbound map[string]int32 }

// Release is one protocol number of a Dialect.
type Release struct {
	Protocol int32
	Name     string
	// Snapshot is the number the client of an April Fools snapshot sends in the
	// handshake, 0 for a release. Protocol is then the release it counts as.
	Snapshot int32
	IDs      map[p.State]PacketIDs
	// ByteDimension: Join Game has a byte dimension (1.9.0).
	ByteDimension bool
	// NoChunkEntities: chunk data carries no block entities (1.9.0 - 1.9.2).
	NoChunkEntities bool

	d  *Dialect
	in map[p.State]map[int32]string // serverbound name by number
}

// Dialect is everything that tells a version apart. See the package comment.
// It must not change after Register.
type Dialect struct {
	encoders map[p.State]map[reflect.Type]Encoder
	decoders map[p.State]map[string]Decoder

	// After, if set, may append to what a play packet was written as.
	After func(c *Codec, pk p.Packet, out [][]byte) [][]byte

	// ConfigPhase is Codec.HasConfigPhase (1.20.2+).
	ConfigPhase bool

	// KeyExchange, if set, is the login of 26.4, which replaced Encryption
	// Request and compresses only after Login Acknowledged.
	KeyExchange KeyExchange

	// Formats.
	Text func(t p.Text) string // a chat component as JSON
	// WriteComponent writes a component inside a packet (1.12+).
	WriteComponent func(c *Codec, w *p.Writer, t p.Text)
	WritePosition  func(w *p.Writer, v p.BlockPos)
	ReadPosition   func(r *p.Reader) p.BlockPos
	WriteSlot      func(c *Codec, w *p.Writer, s p.ItemStack)
	ReadSlot       func(c *Codec, r *p.Reader) p.ItemStack
	ItemTag        func(c *Codec, s p.ItemStack) p.Compound // NBT of a stack
	ReadCursor     func(r *p.Reader) p.Vec3                 // of Block Place
	WritePitch     func(w *p.Writer, pitch float32)         // of sounds
	WriteMobType   func(w *p.Writer, id int32)              // of Spawn Mob
	BlockData      func(state int32) int32                  // block in events, particles and falling blocks
	SoundName      func(name string) string                 // from the guilan's name

	// Content: wire numbers of guilan content, after the chain of mcdata.
	State func(c *Codec, state uint16) int32      // block state
	Item  func(c *Codec, id int32) (int32, int16) // item and damage, 0 if none

	// Chunks.
	Section func(c *Codec, w *p.Writer, s *p.ChunkSection) // one non-empty section
	// SectionLight writes the light after a section; nil from 1.14, where it
	// has a packet or a place of its own.
	SectionLight func(w *p.Writer, l *p.ChunkLight, i int)
	Biomes       func(c *Codec, w *p.Writer) // of a full chunk
	// BlockEntity is what a state needs to look right and the action of Update
	// Block Entity; nil if nothing. state is the guilan's.
	BlockEntity    func(c *Codec, state uint16, pos p.BlockPos) (p.Compound, byte)
	BlockEntityIDs map[string]string // wire ID of "banner" and "skull"

	// Entity metadata. MetaExtra writes the fields a version added, before the
	// end mark.
	Meta          MetaLayout
	MetaTypes     MetaTypes
	WriteMetaName func(c *Codec, w *p.Writer, name *p.Text) // nil if unnamed
	MetaExtra     func(c *Codec, w *p.Writer, kind p.EntityKind, m *p.Metadata)

	// Tables. Variants are mobs that are metadata of another type.
	Tables     *Tables
	Variants   map[string]Variant
	Objects    map[string]int32 // Spawn Object numbers
	Particles  map[string]int32
	Enchants   map[string]int16
	Titles     TitleActions
	LastEffect int8 // newer potion effects are not sent

	states sync.Map // protocol -> []uint16, legacy codes by guilan state
}

// KeyFinish consumes the client's Key frame. digest is the server ID for
// hasJoined; enable is the frame to send if that succeeds.
type KeyFinish = func(response []byte) (digest string, keys SessionKeys, enable []byte, err error)

// SessionKeys are the AES/CFB8 keys and IVs of an encrypted connection, from
// the server's point of view.
type SessionKeys = struct {
	DecryptKey, DecryptIV, EncryptKey, EncryptIV []byte
}

// KeyExchange is the login key exchange of 26.4.
type KeyExchange interface {
	Start(protocol int32, name string, authenticate bool) (request []byte, finish KeyFinish, err error)
	OptionsApplied(frame []byte) bool
}

// StartKeyExchange begins the key exchange with a client that claims name. The
// request is nil for the releases that use Encryption Request.
func (c *Codec) StartKeyExchange(name string, authenticate bool) ([]byte, KeyFinish, error) {
	if x := c.rel.d.KeyExchange; x != nil {
		return x.Start(c.rel.Protocol, name, authenticate)
	}
	return nil, nil, nil
}

// OptionsApplied reports whether a login frame confirms the keys of the
// exchange.
func (c *Codec) OptionsApplied(frame []byte) bool {
	x := c.rel.d.KeyExchange
	return x != nil && x.OptionsApplied(frame)
}

// CompressionAfterLoginAck reports the 26.4 rule: Set Compression only
// announces the threshold.
func (c *Codec) CompressionAfterLoginAck() bool { return c.rel.d.KeyExchange != nil }

// TitleActions are the numbers of the Title packet after title and subtitle.
type TitleActions struct{ Times, Hide, Reset int32 }

func (d *Dialect) setEncoder(state p.State, t reflect.Type, f Encoder) {
	if d.encoders[state] == nil {
		d.encoders[state] = map[reflect.Type]Encoder{}
	}
	d.encoders[state][t] = f
}

// On sets how packets of type *T are written in a state.
func On[T any](d *Dialect, state p.State, f func(c *Codec, v *T) ([][]byte, error)) {
	d.setEncoder(state, reflect.TypeFor[*T](), func(c *Codec, pk p.Packet) ([][]byte, error) { return f(c, pk.(*T)) })
}

// Drop sends nothing for packets of type *T.
func Drop[T any](d *Dialect, state p.State) {
	On(d, state, func(*Codec, *T) ([][]byte, error) { return nil, nil })
}

// EncoderOf is the current handler of *T, nil if none, for overrides that
// build on the parent's.
func EncoderOf[T any](d *Dialect, state p.State) Encoder {
	return d.encoders[state][reflect.TypeFor[*T]()]
}

// Read sets how the serverbound packet with a wire name is read; nil ignores
// it.
func (d *Dialect) Read(state p.State, name string, f Decoder) {
	if d.decoders[state] == nil {
		d.decoders[state] = map[string]Decoder{}
	}
	d.decoders[state][name] = f
}

// Decoder is the current reader of a serverbound packet, nil if none.
func (d *Dialect) Decoder(state p.State, name string) Decoder { return d.decoders[state][name] }

// Register registers a codec of d for each release.
func (d *Dialect) Register(releases ...Release) {
	for _, r := range releases {
		r.d, r.in = d, map[p.State]map[int32]string{}
		r.IDs = maps.Clone(r.IDs)
		for state, ids := range r.IDs {
			r.in[state] = map[int32]string{}
			for name, id := range ids.Serverbound {
				r.in[state][id] = name
			}
		}
		factory := func() p.Codec {
			return &Codec{rel: &r, pings: map[int16]int32{}, alive: map[int32]int64{}}
		}
		if r.Snapshot != 0 {
			p.RegisterSnapshot(r.Snapshot, factory)
		} else {
			p.Register(r.Protocol, factory)
		}
	}
}

// Codec serves one connection of one release.
type Codec struct {
	rel *Release

	mu    sync.Mutex
	pings map[int16]int32 // transaction number -> Ping ID
	next  int16
	alive map[int32]int64 // keep alive IDs are a VarInt
	seq   int32
	typed string // text of the last tab completion request
	local map[any]any
}

// Dialect of the connection.
func (c *Codec) Dialect() *Dialect { return c.rel.d }

// Release of the connection.
func (c *Codec) Release() *Release { return c.rel }

// Protocol implements protocol.Codec.
func (c *Codec) Protocol() int32 { return c.rel.Protocol }

// VersionName implements protocol.Codec.
func (c *Codec) VersionName() string { return c.rel.Name }

// HasConfigPhase implements protocol.Codec.
func (c *Codec) HasConfigPhase() bool { return c.rel.d.ConfigPhase }

// Local returns the per connection value of key, made by create on first use.
// The value must guard itself if both goroutines use it.
func (c *Codec) Local(key any, create func() any) any {
	c.mu.Lock()
	defer c.mu.Unlock()
	v, ok := c.local[key]
	if !ok {
		if c.local == nil {
			c.local = map[any]any{}
		}
		v = create()
		c.local[key] = v
	}
	return v
}

// PacketIn starts a clientbound packet of a state.
func (c *Codec) PacketIn(state p.State, name string) *p.Writer {
	id, ok := c.rel.IDs[state].Clientbound[name]
	if !ok {
		panic("v110: " + c.rel.Name + ": unknown packet " + name)
	}
	w := &p.Writer{B: make([]byte, 0, 32)}
	w.VarInt(id)
	return w
}

// Packet starts a clientbound play packet.
func (c *Codec) Packet(name string) *p.Writer { return c.PacketIn(p.StatePlay, name) }

// One is the result of an Encoder that wrote a single packet.
func One(w *p.Writer) ([][]byte, error) { return [][]byte{w.B}, nil }

// Encode implements protocol.Codec.
func (c *Codec) Encode(state p.State, pk p.Packet) ([][]byte, error) {
	if f := c.rel.d.encoders[state][reflect.TypeOf(pk)]; f != nil {
		out, err := f(c, pk)
		if after := c.rel.d.After; after != nil && state == p.StatePlay && err == nil {
			out = after(c, pk, out)
		}
		return out, err
	}
	return nil, p.ErrUnsupported(state, pk)
}

// Decode implements protocol.Codec.
func (c *Codec) Decode(state p.State, raw []byte) (p.Packet, error) {
	r := &p.Reader{B: raw}
	id := r.VarInt()
	var pk p.Packet
	if r.Err == nil {
		name, known := c.rel.in[state][id]
		if f := c.rel.d.decoders[state][name]; f != nil {
			pk = f(c, r)
		} else if !known && state != p.StatePlay {
			r.Err = p.ErrBad
		}
	}
	if r.Err != nil {
		return nil, fmt.Errorf("v110: %s: packet %#x: %w", c.rel.Name, id, r.Err)
	}
	return pk, nil
}
